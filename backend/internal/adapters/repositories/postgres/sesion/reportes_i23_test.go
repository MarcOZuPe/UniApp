package sesion

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

// Las lecturas por lotes de I23 deben devolver exactamente lo mismo que las
// lecturas de una sola sesion: asistencias, ausencias, resultado, minutos y
// auditoria en el mismo orden.
func TestI23PostgresLecturaEnLoteIgualALaIndividual(t *testing.T) {
	db := baseAisladaMinutos(t)
	ctx := context.Background()
	sesiones := RepositorioPostgres{DB: db}
	minutos := RepositorioMinutosPostgres{DB: db}
	reportes := RepositorioReportesPostgres{DB: db}
	desde := time.Date(2026, 11, 1, 5, 0, 0, 0, time.UTC)

	crear := func(id string, inicio time.Time) *Sesion {
		reservaID := uuidPrueba("reserva-" + id)
		reservaParaSesion(t, db, ctx, reservaID, inicio)
		s, err := NuevaSesion(id, reservaID, "tutor-lote", "escolar-"+id, inicio, inicio.Add(DuracionSesion))
		if err != nil {
			t.Fatal(err)
		}
		if err := sesiones.CrearSesion(ctx, s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	paso := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	// completa: asistencia de ambos, resultado y minutos con 3 acciones auditadas.
	completa := crear("lote-completa", desde.Add(24*time.Hour))
	fin := completa.Fin()
	_, err := sesiones.DeclararAsistencia(ctx, completa.ID(), "tutor-lote", completa.Inicio())
	paso(err)
	_, err = sesiones.DeclararAsistencia(ctx, completa.ID(), completa.EscolarID(), completa.Inicio().Add(time.Minute))
	paso(err)
	_, err = sesiones.RegistrarResultado(ctx, completa.ID(), "tutor-lote", "Repasamos fracciones", fin)
	paso(err)
	cargada, err := sesiones.SesionPorID(ctx, completa.ID())
	paso(err)
	registro, err := ProponerMinutos(cargada, "tutor-lote", 50, fin.Add(time.Minute))
	paso(err)
	paso(minutos.CrearMinutos(ctx, registro))
	_, err = minutos.ActualizarMinutos(ctx, completa.ID(), func(r *RegistroMinutos) error {
		return r.Aprobar("coord-lote", fin.Add(time.Hour))
	})
	paso(err)
	_, err = minutos.ActualizarMinutos(ctx, completa.ID(), func(r *RegistroMinutos) error {
		return r.Ajustar("coord-lote", 45, "Inicio tardio", fin.Add(2*time.Hour))
	})
	paso(err)

	// ausente: el tutor asiste y el escolar reporta que no asistira; sin minutos.
	ausente := crear("lote-ausente", desde.Add(48*time.Hour))
	_, err = sesiones.DeclararAsistencia(ctx, ausente.ID(), "tutor-lote", ausente.Inicio())
	paso(err)
	_, err = sesiones.ReportarAusencia(ctx, ausente.ID(), ausente.EscolarID(), ausente.Inicio())
	paso(err)

	// vacia: sin nada registrado.
	crear("lote-vacia", desde.Add(72*time.Hour))

	filtro, err := NuevoFiltroReporte(desde, desde.AddDate(0, 0, 30), "")
	paso(err)
	enLote, err := reportes.SesionesEntre(ctx, filtro)
	paso(err)
	if len(enLote) != 3 {
		t.Fatalf("esperaba 3 sesiones: %d", len(enLote))
	}
	ids := make([]string, len(enLote))
	for i, s := range enLote {
		ids[i] = s.ID()
		individual, err := sesiones.SesionPorID(ctx, s.ID())
		paso(err)
		if !reflect.DeepEqual(individual, s) {
			t.Fatalf("%s difiere\nindividual: %+v\nen lote:    %+v", s.ID(), individual, s)
		}
	}
	if len(enLote[0].Asistencias()) != 2 || enLote[0].Resultado() == nil || len(enLote[1].Ausencias()) != 1 {
		t.Fatal("el lote debe traer asistencias, resultado y ausencias")
	}

	registros, err := minutos.MinutosDeSesiones(ctx, append(ids, "no-existe"))
	paso(err)
	if len(registros) != 1 {
		t.Fatalf("solo lote-completa tiene minutos: %v", registros)
	}
	individual, err := minutos.MinutosPorSesion(ctx, completa.ID())
	paso(err)
	if !reflect.DeepEqual(individual, registros[completa.ID()]) {
		t.Fatalf("minutos difieren\nindividual: %+v\nen lote:    %+v", individual, registros[completa.ID()])
	}
	if len(registros[completa.ID()].Auditoria()) != 3 {
		t.Fatalf("esperaba 3 entradas de auditoria: %d", len(registros[completa.ID()].Auditoria()))
	}

	vacios, err := minutos.MinutosDeSesiones(ctx, nil)
	if err != nil || len(vacios) != 0 {
		t.Fatalf("sin IDs no debe consultar ni fallar: %v %v", vacios, err)
	}
	sinFiltro, err := NuevoFiltroReporte(desde.AddDate(1, 0, 0), desde.AddDate(1, 0, 10), "")
	paso(err)
	if nada, err := reportes.SesionesEntre(ctx, sinFiltro); err != nil || len(nada) != 0 {
		t.Fatalf("periodo sin sesiones: %v %v", nada, err)
	}
	if _, err := minutos.MinutosPorSesion(ctx, "no-existe"); !errors.Is(err, ErrMinutosNoEncontrados) {
		t.Fatal(err)
	}
}
