package acceso

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIPClientePriorizaXRealIPYNoConfiaEnXForwardedForDelCliente(t *testing.T) {
	peticion := httptest.NewRequest(http.MethodPost, "/api/auth/ingreso", nil)
	peticion.RemoteAddr = "198.51.100.20:1234"
	peticion.Header.Set("X-Real-IP", "203.0.113.7")
	peticion.Header.Set("X-Forwarded-For", "1.2.3.4")

	if obtenida := ipCliente(peticion); obtenida != "203.0.113.7" {
		t.Fatalf("se esperaba X-Real-IP, se obtuvo %q", obtenida)
	}
	peticion.Header.Del("X-Real-IP")
	if obtenida := ipCliente(peticion); obtenida != "1.2.3.4" {
		t.Fatalf("sin X-Real-IP se esperaba el primer X-Forwarded-For, se obtuvo %q", obtenida)
	}
}

func TestDecodificarCuerpoRechazaCamposDesconocidosYJSONInvalido(t *testing.T) {
	base := &controladorBase{errores: NuevoMapeadorDeErrores()}

	for _, cuerpo := range []string{`{"email":"a","campo_extra":true}`, `{`, ``, `{"email":"a"} {"email":"b"}`} {
		respuesta := httptest.NewRecorder()
		peticion := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(cuerpo))
		var destino struct {
			Email string `json:"email"`
		}
		if base.decodificarCuerpo(respuesta, peticion, &destino) {
			t.Fatalf("cuerpo %q debía rechazarse", cuerpo)
		}
		if respuesta.Code != http.StatusBadRequest ||
			!strings.Contains(respuesta.Body.String(), `"codigo":"solicitud_invalida"`) {
			t.Fatalf("cuerpo %q: %d %s", cuerpo, respuesta.Code, respuesta.Body)
		}
	}
}
