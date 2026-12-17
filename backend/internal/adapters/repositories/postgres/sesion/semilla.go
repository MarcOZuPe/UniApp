package sesion

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const (
	sesionDemoID = "sesion-i05-demo"
	// slotDemo identifica la reserva propia de la sesión de demostración.
	// sesion_sesiones.reserva_id es UUID con FK a reservas, así que la semilla
	// crea su reserva en vez de usar un texto fijo o una reserva ajena.
	slotDemo = "slot-i05-demo"
)

type DependenciasSiembraSesion struct {
	BaseDatos    *sql.DB
	Repositorio  Repositorio
	DominioTutor string
}

func SembrarSintetico(ctx context.Context, dependencias DependenciasSiembraSesion) error {
	// Una base que ya tiene la sesión (por ejemplo, el VPS con el esquema
	// anterior) no se toca.
	if _, err := dependencias.Repositorio.SesionPorID(ctx, sesionDemoID); err == nil {
		return nil
	} else if !errors.Is(err, ErrSesionNoEncontrada) {
		return err
	}

	tutorID, tutorNombre, err := buscarUsuario(ctx, dependencias.BaseDatos, "tutor.prueba@"+dependencias.DominioTutor)
	if err != nil {
		return err
	}
	escolarID, _, err := buscarUsuario(ctx, dependencias.BaseDatos, "escolar.prueba@example.test")
	if err != nil {
		return err
	}

	reservaID, inicio, err := reservaDemo(ctx, dependencias.BaseDatos, escolarID, tutorID, tutorNombre, inicioSesionDemo())
	if err != nil {
		return err
	}

	sesion, err := NuevaSesion(
		sesionDemoID,
		reservaID,
		tutorID,
		escolarID,
		inicio,
		inicio.Add(DuracionSesion),
	)
	if err != nil {
		return fmt.Errorf("crear sesion sintetica: %w", err)
	}

	err = dependencias.Repositorio.CrearSesion(ctx, sesion)
	if errors.Is(err, ErrSesionDuplicada) {
		return nil
	}
	return err
}

// reservaDemo devuelve la reserva de la sesión de demostración y la crea si
// no existe. Si ya existía, la sesión toma su horario para que ambas coincidan.
func reservaDemo(
	ctx context.Context,
	baseDatos *sql.DB,
	escolarID, tutorID, tutorNombre string,
	inicio time.Time,
) (string, time.Time, error) {
	var reservaID string
	var inicioReserva time.Time
	err := baseDatos.QueryRowContext(ctx,
		`SELECT id::text, inicio FROM reservas WHERE slot_id = $1`, slotDemo,
	).Scan(&reservaID, &inicioReserva)
	if err == nil {
		return reservaID, inicioReserva.UTC(), nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", time.Time{}, fmt.Errorf("buscar reserva sintetica I05: %w", err)
	}

	err = baseDatos.QueryRowContext(ctx, `
		INSERT INTO reservas (
			escolar_id, tutor_id, tutor_nombre, slot_id, curso, grado,
			inicio, fin, tema, objetivo
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id::text`,
		escolarID, tutorID, tutorNombre, slotDemo, "Matemática", "5to de secundaria",
		inicio, inicio.Add(DuracionSesion),
		"Sesión de demostración",
		"Recorrer la asistencia, el resultado y los minutos de una tutoría.",
	).Scan(&reservaID)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("crear reserva sintetica I05: %w", err)
	}
	return reservaID, inicio, nil
}

func buscarUsuario(ctx context.Context, baseDatos *sql.DB, email string) (string, string, error) {
	var usuarioID, nombre string
	err := baseDatos.QueryRowContext(
		ctx,
		`SELECT id::text, nombre_uso FROM usuarios WHERE email = $1`,
		email,
	).Scan(&usuarioID, &nombre)
	if err != nil {
		return "", "", fmt.Errorf("buscar usuario sintetico %s: %w", email, err)
	}
	return usuarioID, nombre, nil
}

func inicioSesionDemo() time.Time {
	return time.Now().UTC().
		Truncate(24 * time.Hour).
		Add(24*time.Hour + 15*time.Hour)
}
