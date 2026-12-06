package sesion

import (
	"context"
	"errors"
	"reflect"
	"testing"

	dominio "uniapp/internal/domain/sesion"
)

// minutosEnLote envuelve un repositorio de minutos y le agrega el puerto
// opcional LectorMinutosEnLote, contando como se le llama.
type minutosEnLote struct {
	RepositorioMinutos
	lotes, individuales int
	fallar              error
}

func (m *minutosEnLote) MinutosPorSesion(ctx context.Context, id string) (*RegistroMinutos, error) {
	m.individuales++
	return m.RepositorioMinutos.MinutosPorSesion(ctx, id)
}

func (m *minutosEnLote) MinutosDeSesiones(ctx context.Context, ids []string) (map[string]*RegistroMinutos, error) {
	m.lotes++
	if m.fallar != nil {
		return nil, m.fallar
	}
	salida := map[string]*RegistroMinutos{}
	for _, id := range ids {
		r, err := m.RepositorioMinutos.MinutosPorSesion(ctx, id)
		if errors.Is(err, dominio.ErrMinutosNoEncontrados) {
			continue
		}
		if err != nil {
			return nil, err
		}
		salida[id] = r
	}
	return salida, nil
}

func conLote(e escenarioI18) (escenarioI18, *minutosEnLote) {
	lote := &minutosEnLote{RepositorioMinutos: e.servicio.Minutos.Minutos}
	e.servicio.Minutos.Minutos = lote
	return e, lote
}

// La lectura por lotes (I23) debe producir exactamente el mismo reporte que la
// lectura sesion por sesion, tambien con una reserva cancelada.
func TestI23ReporteEnLoteIgualAlIndividual(t *testing.T) {
	for _, cancelar := range []bool{false, true} {
		individual := prepararReporteI18(t)
		enLote, lote := conLote(prepararReporteI18(t))
		if cancelar {
			individual.reservas.canceladas["reserva-sesion-1"] = true
			enLote.reservas.canceladas["reserva-sesion-1"] = true
		}
		esperado, err := individual.servicio.Generar(context.Background(), individual.filtro, "coord", individual.ahora)
		if err != nil {
			t.Fatal(err)
		}
		obtenido, err := enLote.servicio.Generar(context.Background(), enLote.filtro, "coord", enLote.ahora)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(esperado, obtenido) {
			t.Fatalf("cancelar=%v: el reporte en lote difiere\nindividual: %+v\nen lote:    %+v", cancelar, esperado, obtenido)
		}
		if lote.lotes != 1 || lote.individuales != 0 {
			t.Fatalf("esperaba 1 lectura en lote y 0 individuales: %d %d", lote.lotes, lote.individuales)
		}
	}
}

func TestI23VistaDeSesionesOmiteSinRegistroYNoEscribe(t *testing.T) {
	e, _ := conLote(prepararReporteI18(t))
	e.reservas.canceladas["reserva-sesion-1"] = true
	vistas, err := e.servicio.Minutos.VistaDeSesiones(context.Background(), []string{"sesion-1", "sesion-2", "sesion-3"}, e.ahora)
	if err != nil {
		t.Fatal(err)
	}
	if len(vistas) != 2 || vistas["sesion-3"] != nil {
		t.Fatalf("sesion-3 no tiene minutos y no debe aparecer: %v", vistas)
	}
	if vistas["sesion-1"].Estado() != dominio.MinutosAnulados {
		t.Fatal("la reserva cancelada debe verse anulada")
	}
	guardado, err := e.servicio.Minutos.Minutos.MinutosPorSesion(context.Background(), "sesion-1")
	if err != nil || guardado.Estado() != dominio.MinutosVerificados {
		t.Fatalf("la vista no debe persistir la anulacion: %v %v", guardado, err)
	}
}

func TestI23VistaDeSesionesSinLoteLeeUnaPorUna(t *testing.T) {
	e := prepararReporteI18(t)
	vistas, err := e.servicio.Minutos.VistaDeSesiones(context.Background(), []string{"sesion-1", "sesion-3"}, e.ahora)
	if err != nil || len(vistas) != 1 || vistas["sesion-1"] == nil {
		t.Fatalf("sin el puerto opcional debe leer una por una: %v %v", vistas, err)
	}
}

func TestI23ReportePropagaErrorDelLote(t *testing.T) {
	e, lote := conLote(prepararReporteI18(t))
	lote.fallar = errors.New("base caida")
	if _, err := e.servicio.Generar(context.Background(), e.filtro, "coord", e.ahora); !errors.Is(err, lote.fallar) {
		t.Fatalf("el error del lote debe propagarse: %v", err)
	}
}
