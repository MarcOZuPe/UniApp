package tutor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ctrlAcceso "uniapp/internal/adapters/http/acceso"
	memoriaAcceso "uniapp/internal/adapters/repositories/memory/acceso"
	memoriaTutor "uniapp/internal/adapters/repositories/memory/tutor"
	modeloAcceso "uniapp/internal/application/acceso"
	modelo "uniapp/internal/application/tutor"
	infra "uniapp/internal/infrastructure"
)

const claveI20 = "Clave-Segura-2026!"

type almacenPrivado struct{ datos map[string][]byte }

func (a *almacenPrivado) Guardar(_ context.Context, clave string, contenido []byte) error {
	if a.datos == nil {
		a.datos = map[string][]byte{}
	}
	a.datos[clave] = append([]byte(nil), contenido...)
	return nil
}
func (a *almacenPrivado) Leer(_ context.Context, clave string) ([]byte, error) {
	return a.datos[clave], nil
}
func (a *almacenPrivado) Eliminar(_ context.Context, clave string) error {
	delete(a.datos, clave)
	return nil
}

type entornoPrivacidad struct {
	manejador   http.Handler
	acceso      *modeloAcceso.Servicio
	documentoID string
	tutorID     string
	cookies     map[string]*http.Cookie
}

func nuevoEntornoPrivacidad(t *testing.T) *entornoPrivacidad {
	t.Helper()
	ctx := context.Background()
	hasher := infra.PBKDF2Hasher{Iteraciones: 1000}
	acceso := modeloAcceso.NuevoServicio(modeloAcceso.Dependencias{
		Repositorio: memoriaAcceso.NuevoRepositorioMemoria(),
		Fabrica:     modeloAcceso.NuevaFabrica(hasher, "uni.edu.pe"),
		Hasher:      hasher,
		Bus:         infra.NuevoBus(),
	})
	if err := modeloAcceso.Sembrar(ctx, acceso, modeloAcceso.DatosSiembra{
		DominioTutor: "uni.edu.pe", Clave: claveI20,
	}); err != nil {
		t.Fatal(err)
	}
	propietario, err := acceso.RepositorioUsuarios.UsuarioPorEmail(ctx, "tutor.ciencias@uni.edu.pe")
	if err != nil {
		t.Fatal(err)
	}
	// La semilla asigna facultad por defecto; este usuario simula un dato
	// inconsistente para comprobar que la privacidad no depende del cliente.
	hashCoordinador, err := hasher.Hash(claveI20)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := acceso.RepositorioUsuarios.CrearUsuario(ctx, &modeloAcceso.Usuario{
		Email: "coord.sin.facultad@example.test", NombreUso: "Coordinación sin facultad",
		ClaveHash: hashCoordinador, Rol: modeloAcceso.RolCoordinador,
		Activo: true, EmailConfirmado: true,
	}); err != nil {
		t.Fatal(err)
	}
	servicio := modelo.NuevoServicio(memoriaTutor.NuevoRepositorioMemoria(), &almacenPrivado{})
	expediente, err := servicio.Presentar(ctx, propietario.ID, modelo.DatosExpediente{
		Presentacion: "Presentación privada de prueba",
		Cursos:       "Álgebra",
		Experiencia:  "Experiencia privada de prueba",
		Documentos: []modelo.Archivo{{
			Nombre: "titulo.pdf", Contenido: []byte("%PDF-1.4 privado"),
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	controladorAcceso := ctrlAcceso.Nuevo(acceso, false)
	manejador := controladorAcceso.Rutas()
	// El controlador de tutor se monta aparte para aislar las rutas del flujo B.
	mux := http.NewServeMux()
	mux.Handle("/api/tutor/", Nuevo(servicio, controladorAcceso.Autenticar()).Rutas())
	mux.Handle("/", manejador)

	cookies := map[string]*http.Cookie{}
	for _, email := range []string{
		"tutor.ciencias@uni.edu.pe", "tutor.sistemas@uni.edu.pe",
		"escolar.prueba@example.test", "apoderado.prueba@example.test",
		"coord.ciencias@example.test", "coord.sistemas@example.test",
		"coord.prueba@example.test", "coord.sin.facultad@example.test", "admin@uni.edu.pe",
	} {
		token, _, err := acceso.Sesion.Ingresar(ctx, modeloAcceso.CredencialesIngreso{
			Email: email, Clave: claveI20,
		})
		if err != nil {
			t.Fatalf("ingreso %s: %v", email, err)
		}
		cookies[email] = &http.Cookie{Name: "uniapp_sesion", Value: token}
	}
	return &entornoPrivacidad{
		manejador:   mux,
		acceso:      acceso,
		documentoID: expediente.Documentos[0].ID,
		tutorID:     propietario.ID,
		cookies:     cookies,
	}
}

func (entorno *entornoPrivacidad) descargar(t *testing.T, email string) *httptest.ResponseRecorder {
	t.Helper()
	peticion := httptest.NewRequest(http.MethodGet, "/api/tutor/documentos/"+entorno.documentoID, nil)
	if cookie, existe := entorno.cookies[email]; existe {
		peticion.AddCookie(cookie)
	}
	respuesta := httptest.NewRecorder()
	entorno.manejador.ServeHTTP(respuesta, peticion)
	return respuesta
}

func TestI20PermisosYPrivacidadDeDocumentosDelTutor(t *testing.T) {
	entorno := nuevoEntornoPrivacidad(t)

	publico := httptest.NewRecorder()
	entorno.manejador.ServeHTTP(publico, httptest.NewRequest(http.MethodGet, "/api/tutor/perfiles/"+entorno.tutorID, nil))
	if publico.Code != http.StatusNotFound && publico.Code != http.StatusOK {
		t.Fatalf("perfil público inesperado: %d %s", publico.Code, publico.Body)
	}
	if strings.Contains(publico.Body.String(), "titulo.pdf") || strings.Contains(publico.Body.String(), "documentos") {
		t.Fatalf("el perfil público no debe exponer documentos: %s", publico.Body)
	}

	if respuesta := entorno.descargar(t, ""); respuesta.Code != http.StatusUnauthorized {
		t.Fatalf("sin sesión debe ser 401: %d", respuesta.Code)
	}
	if respuesta := entorno.descargar(t, "escolar.prueba@example.test"); respuesta.Code != http.StatusForbidden {
		t.Fatalf("un escolar no debe descargar documentos del tutor: %d", respuesta.Code)
	}
	if respuesta := entorno.descargar(t, "apoderado.prueba@example.test"); respuesta.Code != http.StatusForbidden {
		t.Fatalf("un apoderado no debe descargar documentos del tutor: %d", respuesta.Code)
	}
	if respuesta := entorno.descargar(t, "tutor.sistemas@uni.edu.pe"); respuesta.Code != http.StatusForbidden {
		t.Fatalf("otro tutor no debe descargar el documento: %d", respuesta.Code)
	}
	propietario := entorno.descargar(t, "tutor.ciencias@uni.edu.pe")
	if propietario.Code != http.StatusOK {
		t.Fatalf("el tutor propietario debe descargar: %d %s", propietario.Code, propietario.Body)
	}
	if propietario.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("el documento privado no debe cachearse: %q", propietario.Header().Get("Cache-Control"))
	}
	if respuesta := entorno.descargar(t, "admin@uni.edu.pe"); respuesta.Code != http.StatusForbidden {
		t.Fatalf("el administrador no debe ver documentos de tutor: %d", respuesta.Code)
	}
	if respuesta := entorno.descargar(t, "coord.ciencias@example.test"); respuesta.Code != http.StatusOK {
		t.Fatalf("coordinación de la misma facultad debe descargar: %d", respuesta.Code)
	}
	if respuesta := entorno.descargar(t, "coord.sistemas@example.test"); respuesta.Code != http.StatusForbidden {
		t.Fatalf("coordinación de otra facultad no debe descargar: %d", respuesta.Code)
	}
	if respuesta := entorno.descargar(t, "coord.prueba@example.test"); respuesta.Code != http.StatusOK {
		t.Fatalf("coordinación de la misma facultad debe descargar: %d", respuesta.Code)
	}
	if respuesta := entorno.descargar(t, "coord.sin.facultad@example.test"); respuesta.Code != http.StatusForbidden {
		t.Fatalf("coordinación sin facultad no debe descargar: %d", respuesta.Code)
	}
}

func TestI20RevisionDeTutoresExigeFacultadYPermiso(t *testing.T) {
	entorno := nuevoEntornoPrivacidad(t)
	casos := []struct {
		email  string
		estado int
	}{
		{"tutor.ciencias@uni.edu.pe", http.StatusForbidden},
		{"escolar.prueba@example.test", http.StatusForbidden},
		{"coord.ciencias@example.test", http.StatusOK},
		{"coord.sistemas@example.test", http.StatusOK},
		{"coord.prueba@example.test", http.StatusOK},
		{"coord.sin.facultad@example.test", http.StatusForbidden},
		{"admin@uni.edu.pe", http.StatusForbidden},
	}
	for _, caso := range casos {
		peticion := httptest.NewRequest(http.MethodGet, "/api/tutor/revision", nil)
		if cookie := entorno.cookies[caso.email]; cookie != nil {
			peticion.AddCookie(cookie)
		}
		respuesta := httptest.NewRecorder()
		entorno.manejador.ServeHTTP(respuesta, peticion)
		if respuesta.Code != caso.estado {
			t.Fatalf("%s en revisión: %d, esperado %d: %s",
				caso.email, respuesta.Code, caso.estado, respuesta.Body)
		}
	}
}
