package sesion

import (
	"context"
	"testing"
	"time"
)

// En una base nueva la semilla I05 debe crear su propia reserva (la FK de
// sesion_sesiones.reserva_id lo exige) y no fallar al volver a arrancar.
func TestSemillaI05CreaSuReservaEnBaseNueva(t *testing.T) {
	db := baseAisladaMinutos(t)
	ctx := context.Background()
	for _, usuario := range []struct {
		id, email string
		rol       int
	}{
		{"00000000-0000-4000-8000-0000000000e1", "escolar.prueba@example.test", 1},
		{"00000000-0000-4000-8000-0000000000e3", "tutor.prueba@uni.edu.pe", 3},
	} {
		if _, err := db.ExecContext(ctx, `INSERT INTO usuarios (id, email, nombre_uso, clave_hash, rol_id)
			VALUES ($1, $2, 'Usuario de prueba', 'hash', $3)`, usuario.id, usuario.email, usuario.rol); err != nil {
			t.Fatalf("crear usuario %s: %v", usuario.email, err)
		}
	}
	dependencias := DependenciasSiembraSesion{
		BaseDatos:    db,
		Repositorio:  RepositorioPostgres{DB: db},
		DominioTutor: "uni.edu.pe",
	}

	for intento := 1; intento <= 2; intento++ {
		if err := SembrarSintetico(ctx, dependencias); err != nil {
			t.Fatalf("arranque %d: %v", intento, err)
		}
	}

	sesion, err := dependencias.Repositorio.SesionPorID(ctx, sesionDemoID)
	if err != nil {
		t.Fatalf("la sesión de demostración no existe: %v", err)
	}
	var reservaID, escolarID, tutorID string
	var inicioReserva time.Time
	if err := db.QueryRowContext(ctx, `SELECT id::text, escolar_id::text, tutor_id, inicio
		FROM reservas WHERE slot_id = $1`, slotDemo).Scan(&reservaID, &escolarID, &tutorID, &inicioReserva); err != nil {
		t.Fatalf("la reserva de demostración no existe: %v", err)
	}
	if sesion.ReservaID() != reservaID {
		t.Fatalf("la sesión apunta a %s y la reserva propia es %s", sesion.ReservaID(), reservaID)
	}
	if escolarID != "00000000-0000-4000-8000-0000000000e1" || tutorID != "00000000-0000-4000-8000-0000000000e3" {
		t.Fatalf("la reserva no es de los participantes sintéticos: escolar %s, tutor %s", escolarID, tutorID)
	}
	if !sesion.Inicio().Equal(inicioReserva) {
		t.Fatalf("la sesión empieza %v y la reserva %v", sesion.Inicio(), inicioReserva)
	}
	var reservas int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM reservas WHERE slot_id = $1`, slotDemo).Scan(&reservas); err != nil || reservas != 1 {
		t.Fatalf("se esperaba una sola reserva de demostración, hay %d (%v)", reservas, err)
	}
}
