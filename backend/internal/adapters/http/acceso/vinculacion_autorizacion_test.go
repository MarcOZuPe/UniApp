package acceso

import (
	"context"
	"net/http"
	"strings"
	"testing"

	modelo "uniapp/internal/application/acceso"
	infra "uniapp/internal/infrastructure"
)

func TestVinculacionYAceptacionPorHTTP(t *testing.T) {
	entorno := nuevoEntornoHTTP(t)
	apoderado := entorno.ingresar(t, "apoderado.prueba@example.test")
	escolar := entorno.ingresar(t, "escolar.prueba@example.test")
	var token string
	entorno.bus.Registrar(modelo.VinculacionSolicitada, infra.NuevoObservadorFunc("captura-vinculo", func(evento modelo.Event) {
		token, _ = evento.Payload["token"].(string)
	}))

	solicitud := entorno.solicitar(http.MethodPost, "/api/apoderado/vinculaciones",
		`{"email_escolar":"escolar.prueba@example.test"}`, apoderado)
	if solicitud.Code != http.StatusAccepted || token == "" {
		t.Fatalf("solicitar vinculación: %d %s token=%q", solicitud.Code, solicitud.Body, token)
	}
	listado := entorno.solicitar(http.MethodGet, "/api/apoderado/vinculaciones", "", apoderado)
	if listado.Code != http.StatusOK || !strings.Contains(listado.Body.String(), `"pendiente"`) {
		t.Fatalf("listar vinculaciones: %d %s", listado.Code, listado.Body)
	}
	consulta := entorno.solicitar(http.MethodPost, "/api/escolar/vinculaciones/consultar",
		`{"token":"`+token+`"}`, escolar)
	if consulta.Code != http.StatusOK {
		t.Fatalf("consultar vinculación: %d %s", consulta.Code, consulta.Body)
	}
	aceptada := entorno.solicitar(http.MethodPost, "/api/escolar/vinculaciones/aceptar",
		`{"token":"`+token+`"}`, escolar)
	if aceptada.Code != http.StatusOK || !strings.Contains(aceptada.Body.String(), `"aceptada"`) {
		t.Fatalf("aceptar vinculación: %d %s", aceptada.Code, aceptada.Body)
	}
	miApoderado := entorno.solicitar(http.MethodGet, "/api/escolar/apoderado", "", escolar)
	if miApoderado.Code != http.StatusOK || !strings.Contains(miApoderado.Body.String(), "Apoderado Prueba") {
		t.Fatalf("mi apoderado: %d %s", miApoderado.Code, miApoderado.Body)
	}
	if respuesta := entorno.solicitar(http.MethodPost, "/api/apoderado/vinculaciones",
		`{"email_escolar":"escolar.prueba@example.test"}`, apoderado); respuesta.Code != http.StatusConflict {
		t.Fatalf("vincular dos veces: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := entorno.solicitar(http.MethodPost, "/api/apoderado/vinculaciones",
		`{"email_escolar":"escolar.prueba@example.test"}`, escolar); respuesta.Code != http.StatusForbidden {
		t.Fatalf("solicitar como escolar: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := entorno.solicitar(http.MethodPost, "/api/escolar/vinculaciones/aceptar", `{}`, escolar); respuesta.Code != http.StatusBadRequest {
		t.Fatalf("aceptar sin token: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := entorno.solicitar(http.MethodPost, "/api/escolar/vinculaciones/consultar", `{"token":"invalido"}`, escolar); respuesta.Code != http.StatusBadRequest {
		t.Fatalf("consultar token inválido: %d %s", respuesta.Code, respuesta.Body)
	}
}

func TestAutorizacionPorHTTP(t *testing.T) {
	entorno := nuevoEntornoHTTP(t)
	apoderado := entorno.ingresar(t, "apoderado.prueba@example.test")
	escolar := entorno.ingresar(t, "escolar.prueba@example.test")
	escolarID := idDeEmail(t, entorno.servicio, "escolar.prueba@example.test")
	if err := modelo.SembrarVinculacion(context.Background(), entorno.servicio, modelo.DatosSiembraVinculacion{
		EmailApoderado: "apoderado.prueba@example.test", EmailEscolar: "escolar.prueba@example.test",
	}); err != nil {
		t.Fatal(err)
	}
	base := "/api/apoderado/escolares/" + escolarID + "/autorizacion"
	if respuesta := entorno.solicitar(http.MethodPost, base, `{"autorizado":false}`, apoderado); respuesta.Code != http.StatusOK {
		t.Fatalf("cambiar autorización: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := entorno.solicitar(http.MethodPost, base, `{"autorizado":true}`, apoderado); respuesta.Code != http.StatusOK {
		t.Fatalf("otorgar autorización: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := entorno.solicitar(http.MethodPost, base, `{}`, apoderado); respuesta.Code != http.StatusUnprocessableEntity {
		t.Fatalf("autorización sin campo: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := entorno.solicitar(http.MethodGet,
		"/api/apoderado/escolares/"+escolarID+"/autorizaciones", "", apoderado); respuesta.Code != http.StatusOK {
		t.Fatalf("historial autorizaciones: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := entorno.solicitar(http.MethodPost, base, `{"autorizado":false}`, escolar); respuesta.Code != http.StatusForbidden {
		t.Fatalf("escolar no puede autorizar: %d %s", respuesta.Code, respuesta.Body)
	}
}
