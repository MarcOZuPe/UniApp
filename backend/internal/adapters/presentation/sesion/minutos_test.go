package sesion

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	modelo "uniapp/internal/application/sesion"
)

// La vista expone "resuelto" para que el frontend no ofrezca una disputa que
// el servidor rechazaria despues de una resolucion.
func TestPresentarMinutosExponeResuelto(t *testing.T) {
	inicio := time.Date(2026, 11, 10, 15, 0, 0, 0, time.UTC)
	s, err := modelo.NuevaSesion("sesion-1", "reserva-1", "tutor-1", "escolar-1", inicio, inicio.Add(modelo.DuracionSesion))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"tutor-1", "escolar-1"} {
		if err := s.DeclararAsistencia(id, inicio); err != nil {
			t.Fatal(err)
		}
	}
	ahora := s.Fin().Add(time.Minute)
	r, err := modelo.ProponerMinutos(s, "tutor-1", 50, ahora)
	if err != nil {
		t.Fatal(err)
	}
	if PresentarMinutos(r).Resuelto {
		t.Fatal("un registro propuesto no esta resuelto")
	}
	if err := r.Disputar("escolar-1", "No fueron 50", ahora); err != nil {
		t.Fatal(err)
	}
	if err := r.Resolver("coordinador-1", 40, "Grabacion revisada", ahora); err != nil {
		t.Fatal(err)
	}
	vista := PresentarMinutos(r)
	if !vista.Resuelto {
		t.Fatal("tras resolver la disputa, la vista debe marcarlo resuelto")
	}
	cuerpo, err := json.Marshal(vista)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cuerpo), `"resuelto":true`) {
		t.Fatalf("el JSON debe incluir resuelto: %s", cuerpo)
	}
}
