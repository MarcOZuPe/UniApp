package incidente

import (
	"context"
	"testing"
)

func TestSembrarTutoriasSinteticasPostgres(t *testing.T) {
	db := baseIncidentePrueba(t)
	ctx := context.Background()
	if err := SembrarTutoriasSinteticas(ctx, db, ""); err == nil {
		t.Fatal("dominio vacío debe fallar")
	}
	for _, usuario := range []struct {
		email string
		rol   int
	}{
		{"escolar.prueba@example.test", 1},
		{"escolar2.prueba@example.test", 1},
		{"tutor.prueba@uni.edu.pe", 3},
		{"tutor2.prueba@uni.edu.pe", 3},
	} {
		if _, err := db.ExecContext(ctx, `INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
			VALUES ($1, 'Sintético', 'hash', $2)`, usuario.email, usuario.rol); err != nil {
			t.Fatalf("crear usuario %s: %v", usuario.email, err)
		}
	}
	if err := SembrarTutoriasSinteticas(ctx, db, "uni.edu.pe"); err != nil {
		t.Fatalf("sembrar tutorías: %v", err)
	}
	if err := SembrarTutoriasSinteticas(ctx, db, "uni.edu.pe"); err != nil {
		t.Fatalf("sembrar idempotente: %v", err)
	}
	var reservas, sesiones int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM reservas WHERE slot_id IN ('slot-i13-demo', 'slot-i13-demo-2')`).Scan(&reservas); err != nil || reservas != 2 {
		t.Fatalf("reservas sintéticas: %d %v", reservas, err)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM sesion_sesiones WHERE id IN ('sesion-i13-demo', 'sesion-i13-demo-2')`).Scan(&sesiones); err != nil || sesiones != 2 {
		t.Fatalf("sesiones sintéticas: %d %v", sesiones, err)
	}
}
