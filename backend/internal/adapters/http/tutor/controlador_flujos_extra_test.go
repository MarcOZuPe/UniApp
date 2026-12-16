package tutor

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func peticionMultipartExpediente(t *testing.T) *http.Request {
	t.Helper()
	var cuerpo bytes.Buffer
	escritor := multipart.NewWriter(&cuerpo)
	_ = escritor.WriteField("presentacion", "Presentación actualizada")
	_ = escritor.WriteField("cursos", "Álgebra y Física")
	_ = escritor.WriteField("experiencia", "Experiencia actualizada")
	parte, err := escritor.CreateFormFile("documentos", "constancia.pdf")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = parte.Write([]byte("%PDF-1.4 constancia de prueba"))
	if err := escritor.Close(); err != nil {
		t.Fatal(err)
	}
	peticion := httptest.NewRequest(http.MethodPost, "/api/tutor/expediente", &cuerpo)
	peticion.Header.Set("Content-Type", escritor.FormDataContentType())
	return peticion
}

func TestControladorTutorPresentarYRevisar(t *testing.T) {
	entorno := nuevoEntornoPrivacidad(t)
	tutor := entorno.cookies["tutor.ciencias@uni.edu.pe"]
	coord := entorno.cookies["coord.ciencias@example.test"]

	peticion := httptest.NewRequest(http.MethodGet, "/api/tutor/salud", nil)
	respuesta := httptest.NewRecorder()
	entorno.manejador.ServeHTTP(respuesta, peticion)
	if respuesta.Code != http.StatusOK {
		t.Fatalf("salud: %d", respuesta.Code)
	}
	peticion = httptest.NewRequest(http.MethodGet, "/api/tutor/mi-expediente", nil)
	peticion.AddCookie(tutor)
	respuesta = httptest.NewRecorder()
	entorno.manejador.ServeHTTP(respuesta, peticion)
	if respuesta.Code != http.StatusOK || !strings.Contains(respuesta.Body.String(), "Presentación") {
		t.Fatalf("mi expediente: %d %s", respuesta.Code, respuesta.Body)
	}
	peticion = httptest.NewRequest(http.MethodGet, "/api/tutor/mi-expediente", nil)
	peticion.AddCookie(entorno.cookies["escolar.prueba@example.test"])
	respuesta = httptest.NewRecorder()
	entorno.manejador.ServeHTTP(respuesta, peticion)
	if respuesta.Code != http.StatusForbidden {
		t.Fatalf("escolar en mi expediente: %d", respuesta.Code)
	}
	peticion = peticionMultipartExpediente(t)
	peticion.AddCookie(tutor)
	respuesta = httptest.NewRecorder()
	entorno.manejador.ServeHTTP(respuesta, peticion)
	if respuesta.Code != http.StatusCreated {
		t.Fatalf("presentar expediente: %d %s", respuesta.Code, respuesta.Body)
	}
	peticion = httptest.NewRequest(http.MethodPost, "/api/tutor/expediente", strings.NewReader("no multipart"))
	peticion.Header.Set("Content-Type", "multipart/form-data")
	peticion.AddCookie(tutor)
	respuesta = httptest.NewRecorder()
	entorno.manejador.ServeHTTP(respuesta, peticion)
	if respuesta.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expediente inválido: %d %s", respuesta.Code, respuesta.Body)
	}

	peticion = httptest.NewRequest(http.MethodGet, "/api/tutor/revision", nil)
	peticion.AddCookie(coord)
	respuesta = httptest.NewRecorder()
	entorno.manejador.ServeHTTP(respuesta, peticion)
	if respuesta.Code != http.StatusOK || !strings.Contains(respuesta.Body.String(), "expedientes") {
		t.Fatalf("pendientes: %d %s", respuesta.Code, respuesta.Body)
	}
	peticion = httptest.NewRequest(http.MethodGet, "/api/tutor/revision/aprobados", nil)
	peticion.AddCookie(coord)
	respuesta = httptest.NewRecorder()
	entorno.manejador.ServeHTTP(respuesta, peticion)
	if respuesta.Code != http.StatusOK {
		t.Fatalf("aprobados: %d %s", respuesta.Code, respuesta.Body)
	}
	vence := time.Now().UTC().AddDate(0, 1, 0).Format(time.RFC3339)
	peticion = httptest.NewRequest(http.MethodPost, "/api/tutor/"+entorno.tutorID+"/revision",
		strings.NewReader(`{"estado":"aprobado","vence_en":"`+vence+`"}`))
	peticion.Header.Set("Content-Type", "application/json")
	peticion.AddCookie(coord)
	respuesta = httptest.NewRecorder()
	entorno.manejador.ServeHTTP(respuesta, peticion)
	if respuesta.Code != http.StatusOK || !strings.Contains(respuesta.Body.String(), "aprobado") {
		t.Fatalf("revisar: %d %s", respuesta.Code, respuesta.Body)
	}
	peticion = httptest.NewRequest(http.MethodPost, "/api/tutor/"+entorno.tutorID+"/revision", strings.NewReader(`{`))
	peticion.Header.Set("Content-Type", "application/json")
	peticion.AddCookie(coord)
	respuesta = httptest.NewRecorder()
	entorno.manejador.ServeHTTP(respuesta, peticion)
	if respuesta.Code != http.StatusBadRequest {
		t.Fatalf("revisión inválida: %d", respuesta.Code)
	}
	peticion = httptest.NewRequest(http.MethodGet, "/api/tutor/perfiles/"+entorno.tutorID, nil)
	respuesta = httptest.NewRecorder()
	entorno.manejador.ServeHTTP(respuesta, peticion)
	if respuesta.Code != http.StatusOK {
		t.Fatalf("perfil público aprobado: %d %s", respuesta.Code, respuesta.Body)
	}
}

func TestNombreDescarga(t *testing.T) {
	if got := nombreDescarga(`C:\docs\carta.pdf`); got != "carta.pdf" {
		t.Fatalf("nombre de descarga inesperado: %q", got)
	}
}
