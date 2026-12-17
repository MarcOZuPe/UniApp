package sesion

import (
	"context"
	"strings"
	"testing"
	"time"
)

// La cancelación del flujo D (I16) vive en reservas.estado. El adaptador debe
// leerla para que los minutos de una reserva cancelada sumen cero.
func TestEstadoReservasPostgresLeeCancelaciones(t *testing.T) {
	db := baseAisladaMinutos(t)
	ctx := context.Background()
	inicio := time.Date(2026, 11, 10, 15, 0, 0, 0, time.UTC)
	cancelada := uuidPrueba("reserva-cancelada")
	vigente := uuidPrueba("reserva-vigente")
	reservaParaSesion(t, db, ctx, cancelada, inicio)
	reservaParaSesion(t, db, ctx, vigente, inicio.Add(2*time.Hour))
	if _, err := db.ExecContext(ctx, `UPDATE reservas
		SET estado = 'cancelada', cancelada_en = now(), motivo_cancelacion = 'prueba'
		WHERE id = $1`, cancelada); err != nil {
		t.Fatalf("cancelar reserva: %v", err)
	}

	estado := EstadoReservasPostgres{DB: db}
	mayusculas := strings.ToUpper(cancelada)
	estados, err := estado.Canceladas(ctx, []string{cancelada, vigente, "reserva-i05-demo", mayusculas})
	if err != nil {
		t.Fatalf("Canceladas: %v", err)
	}
	esperado := map[string]bool{cancelada: true, vigente: false, "reserva-i05-demo": false, mayusculas: true}
	for id, valor := range esperado {
		if estados[id] != valor {
			t.Errorf("Canceladas[%s] = %v, se esperaba %v", id, estados[id], valor)
		}
	}

	if ok, err := estado.Cancelada(ctx, cancelada); err != nil || !ok {
		t.Fatalf("Cancelada(cancelada) = %v, %v", ok, err)
	}
	if ok, err := estado.Cancelada(ctx, vigente); err != nil || ok {
		t.Fatalf("Cancelada(vigente) = %v, %v", ok, err)
	}
	if estados, err := estado.Canceladas(ctx, nil); err != nil || len(estados) != 0 {
		t.Fatalf("Canceladas(nil) = %v, %v", estados, err)
	}
}
