package reserva

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func solicitarReserva(t *testing.T, manejador http.Handler, cookie *http.Cookie, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	t.Helper()
	peticion := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	if cuerpo != "" {
		peticion.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		peticion.AddCookie(cookie)
	}
	respuesta := httptest.NewRecorder()
	manejador.ServeHTTP(respuesta, peticion)
	return respuesta
}

func TestControladorReservaCancelacionReprogramacionYAdjuntos(t *testing.T) {
	manejador, cookie := entornoReserva(t)
	if respuesta := solicitarReserva(t, manejador, nil, http.MethodGet, "/api/reserva/salud", ""); respuesta.Code != http.StatusOK {
		t.Fatalf("salud: %d %s", respuesta.Code, respuesta.Body)
	}
	respuesta := solicitarReserva(t, manejador, cookie, http.MethodGet, "/api/reserva/slots", "")
	var slots struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	if err := json.Unmarshal(respuesta.Body.Bytes(), &slots); err != nil || len(slots.Slots) < 3 {
		t.Fatalf("slots insuficientes: %s", respuesta.Body)
	}
	crear := func(slotID string) string {
		cuerpo := `{"slot_id":"` + slotID + `","tema":"Ecuaciones lineales","objetivo":"Resolver ejercicios de ecuaciones lineales","grado":"5to de secundaria"}`
		respuesta := solicitarReserva(t, manejador, cookie, http.MethodPost, "/api/reserva", cuerpo)
		if respuesta.Code != http.StatusCreated {
			t.Fatalf("crear reserva %s: %d %s", slotID, respuesta.Code, respuesta.Body)
		}
		var creada struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(respuesta.Body.Bytes(), &creada); err != nil || creada.ID == "" {
			t.Fatalf("respuesta de creación inesperada: %s", respuesta.Body)
		}
		return creada.ID
	}
	primera := crear(slots.Slots[0].ID)
	segunda := crear(slots.Slots[1].ID)

	if respuesta := solicitarReserva(t, manejador, cookie, http.MethodGet, "/api/reserva/"+primera+"/historial", ""); respuesta.Code != http.StatusOK {
		t.Fatalf("historial: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := solicitarReserva(t, manejador, cookie, http.MethodPost, "/api/reserva/"+primera+"/reprogramar", "{malo"); respuesta.Code != http.StatusBadRequest {
		t.Fatalf("reprogramar inválido: %d %s", respuesta.Code, respuesta.Body)
	}
	cuerpoReprogramacion := `{"slot_id":"` + slots.Slots[2].ID + `","motivo":"Cambio de horario"}`
	if respuesta := solicitarReserva(t, manejador, cookie, http.MethodPost, "/api/reserva/"+segunda+"/reprogramar", cuerpoReprogramacion); respuesta.Code != http.StatusOK {
		t.Fatalf("reprogramar: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := solicitarReserva(t, manejador, cookie, http.MethodPost, "/api/reserva/"+primera+"/cancelar", "{malo"); respuesta.Code != http.StatusBadRequest {
		t.Fatalf("cancelar inválido: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := solicitarReserva(t, manejador, nil, http.MethodPost, "/api/reserva/"+primera+"/cancelar", `{}`); respuesta.Code != http.StatusUnauthorized {
		t.Fatalf("cancelar sin sesión: %d %s", respuesta.Code, respuesta.Body)
	}
	if respuesta := solicitarReserva(t, manejador, cookie, http.MethodPost, "/api/reserva/"+primera+"/cancelar", `{"motivo":"No puedo asistir"}`); respuesta.Code != http.StatusOK {
		t.Fatalf("cancelar: %d %s", respuesta.Code, respuesta.Body)
	}

	var cuerpo bytes.Buffer
	escritor := multipart.NewWriter(&cuerpo)
	parte, err := escritor.CreateFormFile("archivo", "guia.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parte.Write([]byte("%PDF-1.4 contenido de prueba")); err != nil {
		t.Fatal(err)
	}
	if err := escritor.Close(); err != nil {
		t.Fatal(err)
	}
	peticion := httptest.NewRequest(http.MethodPost, "/api/reserva/"+segunda+"/adjuntos", &cuerpo)
	peticion.Header.Set("Content-Type", escritor.FormDataContentType())
	peticion.AddCookie(cookie)
	respuesta = httptest.NewRecorder()
	manejador.ServeHTTP(respuesta, peticion)
	if respuesta.Code != http.StatusCreated {
		t.Fatalf("subir adjunto: %d %s", respuesta.Code, respuesta.Body)
	}
	var adjunto struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(respuesta.Body.Bytes(), &adjunto); err != nil || adjunto.ID == "" {
		t.Fatalf("adjunto inesperado: %s", respuesta.Body)
	}
	respuesta = solicitarReserva(t, manejador, cookie, http.MethodGet, "/api/reserva/"+segunda+"/adjuntos/"+adjunto.ID, "")
	if respuesta.Code != http.StatusOK || respuesta.Body.Len() == 0 || respuesta.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("descargar adjunto: %d %q", respuesta.Code, respuesta.Header())
	}
	respuesta = solicitarReserva(t, manejador, nil, http.MethodPost, "/api/reserva/"+segunda+"/adjuntos", "")
	if respuesta.Code != http.StatusUnauthorized {
		t.Fatalf("subir adjunto sin sesión: %d", respuesta.Code)
	}
}
