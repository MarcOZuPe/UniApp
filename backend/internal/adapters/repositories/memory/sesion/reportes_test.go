package sesion

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRepositorioReportesMemoria(t *testing.T) {
	ctx := context.Background()
	sesiones := NuevoRepositorioMemoria()
	base := time.Date(2026, 11, 10, 15, 0, 0, 0, time.UTC)
	for _, datos := range []struct {
		id     string
		inicio time.Time
	}{
		{"sesion-b", base},
		{"sesion-a", base},
		{"sesion-c", base.Add(-time.Hour)},
		{"sesion-fuera", base.AddDate(0, 1, 0)},
	} {
		s, err := NuevaSesion(datos.id, "reserva-"+datos.id, "tutor-a", "escolar-a", datos.inicio, datos.inicio.Add(DuracionSesion))
		if err != nil {
			t.Fatal(err)
		}
		if err := sesiones.CrearSesion(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	reportes := NuevoRepositorioReportesMemoria(sesiones)

	filtro, err := NuevoFiltroReporte(base.AddDate(0, 0, -1), base.AddDate(0, 0, 1), "")
	if err != nil {
		t.Fatal(err)
	}
	encontradas, err := reportes.SesionesEntre(ctx, filtro)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, s := range encontradas {
		ids = append(ids, s.ID())
	}
	// Por inicio y, a igual inicio, por ID; la sesion fuera del periodo no sale.
	if got, want := len(ids), 3; got != want || ids[0] != "sesion-c" || ids[1] != "sesion-a" || ids[2] != "sesion-b" {
		t.Fatalf("orden o filtro incorrecto: %v", ids)
	}

	for i, id := range []string{"rep-1", "rep-2", "rep-3"} {
		registro := RegistroReporte{ID: id, GeneradoEn: base.Add(time.Duration(i) * time.Minute)}
		if err := reportes.RegistrarReporte(ctx, registro); err != nil {
			t.Fatal(err)
		}
	}
	if err := reportes.RegistrarReporte(ctx, RegistroReporte{ID: "rep-1"}); !errors.Is(err, ErrReporteInvalido) {
		t.Fatalf("una constancia repetida debe rechazarse: %v", err)
	}

	recientes, err := reportes.ReportesRecientes(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(recientes) != 2 || recientes[0].ID != "rep-3" || recientes[1].ID != "rep-2" {
		t.Fatalf("deben salir las 2 mas nuevas primero: %+v", recientes)
	}
	todos, _ := reportes.ReportesRecientes(ctx, 0)
	if len(todos) != 3 {
		t.Fatalf("sin limite deben salir todas: %d", len(todos))
	}
}

func TestCancelacionesFijasEnLote(t *testing.T) {
	cancelaciones := NuevasCancelacionesFijas("reserva-x")
	estados, err := cancelaciones.Canceladas(context.Background(), []string{"reserva-x", "reserva-y"})
	if err != nil || !estados["reserva-x"] || estados["reserva-y"] || len(estados) != 2 {
		t.Fatalf("estado de cancelacion incorrecto: %v %v", estados, err)
	}
}
