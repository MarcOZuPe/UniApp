package acceso

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOrigenPermitidoExigeOrigenEnPeticionesQueCambianEstado(t *testing.T) {
	servido := false
	manejador := OrigenPermitido(origenPruebaHTTP)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		servido = true
		w.WriteHeader(http.StatusNoContent)
	}))

	casos := []struct {
		nombre   string
		metodo   string
		origen   string
		referer  string
		host     string
		esperado int
	}{
		{"GET sin origen", http.MethodGet, "", "", "api.example.test", http.StatusNoContent},
		{"POST sin origen ni referer", http.MethodPost, "", "", "api.example.test", http.StatusForbidden},
		{"POST con origen permitido", http.MethodPost, origenPruebaHTTP, "", "api.example.test", http.StatusNoContent},
		{"POST con referer permitido", http.MethodPost, "", origenPruebaHTTP + "/reservar", "api.example.test", http.StatusNoContent},
		{"POST con origen ajeno", http.MethodPost, "https://malicioso.example", "", "api.example.test", http.StatusForbidden},
		{"POST mismo host", http.MethodPost, "https://api.example.test", "", "api.example.test", http.StatusNoContent},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servido = false
			peticion := httptest.NewRequest(caso.metodo, "http://"+caso.host+"/api/recurso", nil)
			if caso.origen != "" {
				peticion.Header.Set("Origin", caso.origen)
			}
			if caso.referer != "" {
				peticion.Header.Set("Referer", caso.referer)
			}
			respuesta := httptest.NewRecorder()
			manejador.ServeHTTP(respuesta, peticion)
			if respuesta.Code != caso.esperado {
				t.Fatalf("estado=%d, esperado %d: %s", respuesta.Code, caso.esperado, respuesta.Body)
			}
			if caso.esperado == http.StatusNoContent && !servido {
				t.Fatal("la petición válida no llegó al siguiente manejador")
			}
		})
	}
}
