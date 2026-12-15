package retencion

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	ctrlAcceso "uniapp/internal/adapters/http/acceso"
	memoriaAcceso "uniapp/internal/adapters/repositories/memory/acceso"
	memoriaRetencion "uniapp/internal/adapters/repositories/memory/retencion"
	modeloAcceso "uniapp/internal/application/acceso"
	app "uniapp/internal/application/retencion"
	infra "uniapp/internal/infrastructure"
)

const (
	origenPrueba = "http://localhost:5173"
	clavePrueba  = "Clave-Segura-2026!"
)

type entornoI19 struct {
	manejador   http.Handler
	retencion   *memoriaRetencion.RepositorioMemoria
	administrar *http.Cookie
	escolar     *http.Cookie
}

func nuevoEntornoI19(t *testing.T) *entornoI19 {
	t.Helper()
	hasher := infra.PBKDF2Hasher{Iteraciones: 1000}
	acceso := modeloAcceso.NuevoServicio(modeloAcceso.Dependencias{
		Repositorio: memoriaAcceso.NuevoRepositorioMemoria(),
		Fabrica:     modeloAcceso.NuevaFabrica(hasher, "uni.edu.pe"),
		Hasher:      hasher,
		Bus:         infra.NuevoBus(),
	})
	if err := modeloAcceso.Sembrar(context.Background(), acceso, modeloAcceso.DatosSiembra{
		DominioTutor: "uni.edu.pe", Clave: clavePrueba,
	}); err != nil {
		t.Fatal(err)
	}
	repositorio := memoriaRetencion.NuevoRepositorioMemoria()
	ahora := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	servicio := &app.Servicio{
		Repositorio: repositorio,
		Auditoria:   repositorio,
		Ahora:       func() time.Time { return ahora },
	}
	controladorAcceso := ctrlAcceso.Nuevo(acceso, false)
	mux := http.NewServeMux()
	mux.Handle("/api/administracion/retencion/", Nuevo(servicio, controladorAcceso.Autenticar()).Rutas())
	mux.Handle("/", controladorAcceso.Rutas())
	manejador := ctrlAcceso.Encadenar(
		mux,
		ctrlAcceso.OrigenPermitido(origenPrueba),
	)
	return &entornoI19{
		manejador:   manejador,
		retencion:   repositorio,
		administrar: ingresarI19(t, manejador, modeloAcceso.EmailAdministradorSintetico),
		escolar:     ingresarI19(t, manejador, modeloAcceso.EmailEscolarSintetico),
	}
}

func ingresarI19(t *testing.T, manejador http.Handler, email string) *http.Cookie {
	t.Helper()
	peticion := httptest.NewRequest(http.MethodPost, "/api/auth/ingreso",
		strings.NewReader(`{"email":"`+email+`","clave":"`+clavePrueba+`"}`))
	peticion.Header.Set("Content-Type", "application/json")
	peticion.Header.Set("Origin", origenPrueba)
	respuesta := httptest.NewRecorder()
	manejador.ServeHTTP(respuesta, peticion)
	if respuesta.Code != http.StatusOK {
		t.Fatalf("ingreso %s: %d %s", email, respuesta.Code, respuesta.Body)
	}
	for _, cookie := range respuesta.Result().Cookies() {
		if cookie.Name == "uniapp_sesion" {
			return cookie
		}
	}
	t.Fatal("ingreso sin cookie de sesión")
	return nil
}

func solicitarI19(
	t *testing.T,
	manejador http.Handler,
	metodo, ruta, cuerpo string,
	cookie *http.Cookie,
	origen bool,
	csrf string,
) *httptest.ResponseRecorder {
	t.Helper()
	peticion := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	peticion.Header.Set("Content-Type", "application/json")
	if origen {
		peticion.Header.Set("Origin", origenPrueba)
	}
	if cookie != nil {
		peticion.AddCookie(cookie)
	}
	if csrf != "" {
		peticion.Header.Set("X-CSRF-Token", csrf)
	}
	respuesta := httptest.NewRecorder()
	manejador.ServeHTTP(respuesta, peticion)
	return respuesta
}

func TestRetencionSoloAdministradorYFlujoAuditado(t *testing.T) {
	entorno := nuevoEntornoI19(t)

	if respuesta := solicitarI19(t, entorno.manejador, http.MethodGet,
		"/api/administracion/retencion/politicas", "", entorno.escolar, true, ""); respuesta.Code != http.StatusForbidden {
		t.Fatalf("un escolar no debe administrar retención: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := solicitarI19(t, entorno.manejador, http.MethodGet,
		"/api/administracion/retencion/politicas", "", entorno.administrar, true, ""); respuesta.Code != http.StatusOK {
		t.Fatalf("listar políticas: %d %s", respuesta.Code, respuesta.Body)
	}

	aprobada := solicitarI19(t, entorno.manejador, http.MethodPut,
		"/api/administracion/retencion/politicas/evidencias_incidente",
		`{"plazo_dias":90}`, entorno.administrar, true, "")
	if aprobada.Code != http.StatusOK {
		t.Fatalf("aprobar política: %d %s", aprobada.Code, aprobada.Body)
	}
	if !strings.Contains(aprobada.Body.String(), `"aprobada_por"`) {
		t.Fatalf("la política debe conservar la aprobación: %s", aprobada.Body)
	}

	creada := solicitarI19(t, entorno.manejador, http.MethodPost,
		"/api/administracion/retencion/excepciones",
		`{"tipo":"evidencias_incidente","referencia_id":"ev-1","motivo":"Investigación interna en curso","expira_en":"2027-01-12T10:00:00Z"}`,
		entorno.administrar, true, "")
	if creada.Code != http.StatusCreated {
		t.Fatalf("crear excepción: %d %s", creada.Code, creada.Body)
	}
	var excepcion struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(creada.Body.Bytes(), &excepcion); err != nil || excepcion.ID == 0 {
		t.Fatalf("excepción sin id: %s err=%v", creada.Body, err)
	}

	ejecutada := solicitarI19(t, entorno.manejador, http.MethodPost,
		"/api/administracion/retencion/ejecutar",
		`{"tipo":"evidencias_incidente"}`, entorno.administrar, true, "")
	if ejecutada.Code != http.StatusOK || !strings.Contains(ejecutada.Body.String(), `"eliminados"`) {
		t.Fatalf("ejecutar retención: %d %s", ejecutada.Code, ejecutada.Body)
	}

	eventos := entorno.retencion.Eventos()
	if len(eventos) != 3 {
		t.Fatalf("se esperaban 3 eventos auditados, hubo %d: %+v", len(eventos), eventos)
	}
	if eventos[0].Evento != "retencion.politica_aprobada" ||
		eventos[1].Evento != "retencion.excepcion_creada" ||
		eventos[2].Evento != "retencion.ejecutada" {
		t.Fatalf("orden de auditoría inesperado: %+v", eventos)
	}

	if respuesta := solicitarI19(t, entorno.manejador, http.MethodDelete,
		"/api/administracion/retencion/excepciones/"+strconv.FormatInt(excepcion.ID, 10), "", entorno.administrar, true, ""); respuesta.Code != http.StatusNoContent {
		t.Fatalf("revocar excepción: %d %s", respuesta.Code, respuesta.Body)
	}
}

func TestRetencionRechazaPeticionSinOrigenYJSONAdicional(t *testing.T) {
	entorno := nuevoEntornoI19(t)

	sinOrigen := solicitarI19(t, entorno.manejador, http.MethodPut,
		"/api/administracion/retencion/politicas/evidencias_incidente",
		`{"plazo_dias":90}`, entorno.administrar, false, "")
	if sinOrigen.Code != http.StatusForbidden {
		t.Fatalf("CSRF: una petición sin Origin/Referer debe rechazarse: %d %s", sinOrigen.Code, sinOrigen.Body)
	}

	extra := solicitarI19(t, entorno.manejador, http.MethodPut,
		"/api/administracion/retencion/politicas/evidencias_incidente",
		`{"plazo_dias":90} {"plazo_dias":1}`, entorno.administrar, true, "")
	if extra.Code != http.StatusBadRequest {
		t.Fatalf("JSON adicional debe rechazarse: %d %s", extra.Code, extra.Body)
	}
}

func TestRetencionRutasAdicionalesYErrores(t *testing.T) {
	entorno := nuevoEntornoI19(t)
	if respuesta := solicitarI19(t, entorno.manejador, http.MethodPut,
		"/api/administracion/retencion/politicas/evidencias_incidente", `{"plazo_dias":90}`, entorno.administrar, true, ""); respuesta.Code != http.StatusOK {
		t.Fatalf("aprobar política inicial: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := solicitarI19(t, entorno.manejador, http.MethodGet,
		"/api/administracion/retencion/excepciones", "", entorno.administrar, true, ""); respuesta.Code != http.StatusOK {
		t.Fatalf("listar excepciones: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := solicitarI19(t, entorno.manejador, http.MethodGet,
		"/api/administracion/retencion/excepciones?tipo=evidencias_incidente", "", entorno.administrar, true, ""); respuesta.Code != http.StatusOK {
		t.Fatalf("listar excepciones por tipo: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := solicitarI19(t, entorno.manejador, http.MethodPut,
		"/api/administracion/retencion/politicas/evidencias_incidente", `{"plazo_dias":0}`, entorno.administrar, true, ""); respuesta.Code != http.StatusUnprocessableEntity {
		t.Fatalf("plazo inválido: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := solicitarI19(t, entorno.manejador, http.MethodPut,
		"/api/administracion/retencion/politicas/otro", `{"plazo_dias":30}`, entorno.administrar, true, ""); respuesta.Code != http.StatusUnprocessableEntity {
		t.Fatalf("tipo inválido: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := solicitarI19(t, entorno.manejador, http.MethodPost,
		"/api/administracion/retencion/excepciones", `{`, entorno.administrar, true, ""); respuesta.Code != http.StatusBadRequest {
		t.Fatalf("excepción JSON inválida: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := solicitarI19(t, entorno.manejador, http.MethodPost,
		"/api/administracion/retencion/excepciones",
		`{"tipo":"evidencias_incidente","referencia_id":"ev-1","motivo":"corto","expira_en":"2027-01-12T10:00:00Z"}`,
		entorno.administrar, true, ""); respuesta.Code != http.StatusUnprocessableEntity {
		t.Fatalf("excepción inválida: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := solicitarI19(t, entorno.manejador, http.MethodDelete,
		"/api/administracion/retencion/excepciones/no-numero", "", entorno.administrar, true, ""); respuesta.Code != http.StatusNotFound {
		t.Fatalf("id inválido: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := solicitarI19(t, entorno.manejador, http.MethodDelete,
		"/api/administracion/retencion/excepciones/9999", "", entorno.administrar, true, ""); respuesta.Code != http.StatusNotFound {
		t.Fatalf("excepción inexistente: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := solicitarI19(t, entorno.manejador, http.MethodPost,
		"/api/administracion/retencion/ejecutar", `{"tipo":"otro"}`, entorno.administrar, true, ""); respuesta.Code != http.StatusUnprocessableEntity {
		t.Fatalf("ejecutar tipo inválido: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := solicitarI19(t, entorno.manejador, http.MethodPost,
		"/api/administracion/retencion/ejecutar", "", entorno.administrar, true, ""); respuesta.Code != http.StatusNotFound {
		t.Fatalf("ejecutar sin políticas completas: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := solicitarI19(t, entorno.manejador, http.MethodGet,
		"/api/administracion/retencion/politicas", "", nil, true, ""); respuesta.Code != http.StatusUnauthorized {
		t.Fatalf("sin sesión: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := solicitarI19(t, entorno.manejador, http.MethodPut,
		"/api/administracion/retencion/politicas/evidencias_incidente", `{"plazo_dias":30}`, entorno.administrar, false, ""); respuesta.Code != http.StatusForbidden {
		t.Fatalf("sin origen: %d %s", respuesta.Code, respuesta.Body)
	}
}
