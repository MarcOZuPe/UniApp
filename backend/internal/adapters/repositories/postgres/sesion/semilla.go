package sesion

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const sesionDemoID = "00000000-0000-0000-0000-000000000105"

type DependenciasSiembraSesion struct {
	BaseDatos    *sql.DB
	Repositorio  Repositorio
	DominioTutor string
}

func SembrarSintetico(ctx context.Context, dependencias DependenciasSiembraSesion) error {
	tutorID, err := buscarUsuarioID(ctx, dependencias.BaseDatos, "tutor.prueba@"+dependencias.DominioTutor)
	if err != nil {
		return err
	}
	escolarID, err := buscarUsuarioID(ctx, dependencias.BaseDatos, "escolar.prueba@example.test")
	if err != nil {
		return err
	}

	reservaID, err := buscarReservaDemoID(ctx, dependencias.BaseDatos)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("buscar reserva sintetica: %w", err)
	}

	inicio := inicioSesionDemo()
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

	if _, err := dependencias.Repositorio.SesionPorID(ctx, sesionDemoID); err == nil {
		return nil
	} else if !errors.Is(err, ErrSesionNoEncontrada) {
		return err
	}

	err = dependencias.Repositorio.CrearSesion(ctx, sesion)
	if errors.Is(err, ErrSesionDuplicada) {
		return nil
	}
	return err
}

func buscarReservaDemoID(ctx context.Context, baseDatos *sql.DB) (string, error) {
	var reservaID string
	// Las reservas de las tutorías sintéticas I13 pertenecen a sus propias sesiones.
	err := baseDatos.QueryRowContext(
		ctx,
		`SELECT id FROM reservas
		 WHERE slot_id NOT IN ('slot-i13-demo', 'slot-i13-demo-2')
		 ORDER BY creada_en, id
		 LIMIT 1`,
	).Scan(&reservaID)
	if err != nil {
		return "", err
	}
	return reservaID, nil
}

func buscarUsuarioID(ctx context.Context, baseDatos *sql.DB, email string) (string, error) {
	var usuarioID string
	err := baseDatos.QueryRowContext(
		ctx,
		`SELECT id FROM usuarios WHERE email = $1`,
		email,
	).Scan(&usuarioID)
	if err != nil {
		return "", fmt.Errorf("buscar usuario sintetico %s: %w", email, err)
	}
	return usuarioID, nil
}

func inicioSesionDemo() time.Time {
	return time.Now().UTC().
		Truncate(24 * time.Hour).
		Add(24*time.Hour + 15*time.Hour)
}
