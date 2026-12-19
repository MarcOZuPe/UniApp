package oferta

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/lib/pq"
)

type RepositorioPostgres struct {
	DB *sql.DB
}

func (r RepositorioPostgres) ObtenerDisponibilidad(ctx context.Context, tutorID string) (CupoSemanal, []SlotSemanal, error) {
	cupo := CupoSemanal{TutorID: tutorID, Minutos: CupoSemanalMinimo}
	err := r.DB.QueryRowContext(ctx,
		`SELECT minutos FROM cupos_semanales WHERE tutor_id = $1`, tutorID,
	).Scan(&cupo.Minutos)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return CupoSemanal{}, nil, err
	}

	filas, err := r.DB.QueryContext(ctx, `
		SELECT s.id, COALESCE(s.curso_id, 0), COALESCE(c.nombre, ''),
		       s.dia_semana, s.inicio_minuto, s.fin_minuto
		FROM slots s
		LEFT JOIN catalogo_cursos c ON c.id = s.curso_id
		WHERE s.tutor_id = $1
		ORDER BY s.dia_semana, s.inicio_minuto`, tutorID)
	if err != nil {
		return CupoSemanal{}, nil, err
	}
	defer filas.Close()

	slots := make([]SlotSemanal, 0)
	for filas.Next() {
		var slot SlotSemanal
		var dia, inicio, fin int
		if err := filas.Scan(&slot.ID, &slot.CursoID, &slot.Curso, &dia, &inicio, &fin); err != nil {
			return CupoSemanal{}, nil, err
		}
		slot.TutorID = tutorID
		slot.DiaSemana = time.Weekday(dia)
		slot.Inicio = HorarioDesdeMinutos(inicio)
		slot.Fin = HorarioDesdeMinutos(fin)
		slots = append(slots, slot)
	}
	if err := filas.Err(); err != nil {
		return CupoSemanal{}, nil, err
	}
	return cupo, slots, nil
}

func (r RepositorioPostgres) AgregarSlots(ctx context.Context, tutorID string, slots []SlotSemanal) (CupoSemanal, []SlotSemanal, error) {
	transaccion, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return CupoSemanal{}, nil, err
	}
	defer transaccion.Rollback()

	if _, err := transaccion.ExecContext(ctx, `
		INSERT INTO cupos_semanales (tutor_id, minutos)
		VALUES ($1, $2)
		ON CONFLICT (tutor_id) DO NOTHING`, tutorID, CupoSemanalMinimo); err != nil {
		return CupoSemanal{}, nil, err
	}

	cupo, err := bloquearCupo(ctx, transaccion, tutorID)
	if err != nil {
		return CupoSemanal{}, nil, err
	}
	existentes, err := leerSlotsExistentes(ctx, transaccion, tutorID)
	if err != nil {
		return CupoSemanal{}, nil, err
	}

	for i := range slots {
		slots[i].TutorID = tutorID
	}
	cursos, err := cursosAprobadosDe(ctx, transaccion, slots)
	if err != nil {
		return CupoSemanal{}, nil, err
	}
	for i := range slots {
		slots[i].Curso = cursos[slots[i].CursoID]
	}
	todos := append(existentes, slots...)
	if err := ValidarSlots(todos); err != nil {
		return CupoSemanal{}, nil, err
	}
	if len(todos)*MinutosEnUnaHora > cupo {
		return CupoSemanal{}, nil, ErrCapacidadSemanal
	}

	creados, err := insertarSlots(ctx, transaccion, slots)
	if err != nil {
		return CupoSemanal{}, nil, err
	}
	if err := transaccion.Commit(); err != nil {
		return CupoSemanal{}, nil, fmt.Errorf("guardar disponibilidad: %w", err)
	}
	return CupoSemanal{TutorID: tutorID, Minutos: cupo}, creados, nil
}

func bloquearCupo(ctx context.Context, tx *sql.Tx, tutorID string) (int, error) {
	var cupo int
	err := tx.QueryRowContext(ctx,
		`SELECT minutos FROM cupos_semanales WHERE tutor_id = $1 FOR UPDATE`, tutorID,
	).Scan(&cupo)
	return cupo, err
}

func leerSlotsExistentes(ctx context.Context, tx *sql.Tx, tutorID string) ([]SlotSemanal, error) {
	filas, err := tx.QueryContext(ctx, `
		SELECT COALESCE(curso_id, 1), dia_semana, inicio_minuto, fin_minuto
		FROM slots
		WHERE tutor_id = $1`, tutorID)
	if err != nil {
		return nil, err
	}
	existentes := make([]SlotSemanal, 0)
	for filas.Next() {
		var cursoID int64
		var dia, inicio, fin int
		if err := filas.Scan(&cursoID, &dia, &inicio, &fin); err != nil {
			filas.Close()
			return nil, err
		}
		existentes = append(existentes, SlotSemanal{
			TutorID: tutorID, CursoID: cursoID, DiaSemana: time.Weekday(dia),
			Inicio: HorarioDesdeMinutos(inicio), Fin: HorarioDesdeMinutos(fin),
		})
	}
	if err := filas.Err(); err != nil {
		filas.Close()
		return nil, err
	}
	if err := filas.Close(); err != nil {
		return nil, err
	}
	return existentes, nil
}

func insertarSlots(ctx context.Context, tx *sql.Tx, slots []SlotSemanal) ([]SlotSemanal, error) {
	creados := make([]SlotSemanal, 0, len(slots))
	for _, slot := range slots {
		var id int64
		err := tx.QueryRowContext(ctx, `
			INSERT INTO slots (tutor_id, curso_id, dia_semana, inicio_minuto, fin_minuto)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id`, slot.TutorID, slot.CursoID, int(slot.DiaSemana),
			int(slot.Inicio/time.Minute), int(slot.Fin/time.Minute),
		).Scan(&id)
		if err != nil {
			var errorPostgres *pq.Error
			if errors.As(err, &errorPostgres) && errorPostgres.Code == "23P01" {
				return nil, ErrSolapamiento
			}
			return nil, err
		}
		slot.ID = id
		creados = append(creados, slot)
	}
	return creados, nil
}

func cursosAprobadosDe(ctx context.Context, tx *sql.Tx, slots []SlotSemanal) (map[int64]string, error) {
	nombres := make(map[int64]string)
	for _, slot := range slots {
		if slot.CursoID <= 0 {
			return nil, ErrCursoObligatorio
		}
		if _, existe := nombres[slot.CursoID]; existe {
			continue
		}
		var nombre string
		err := tx.QueryRowContext(ctx, `
			SELECT c.nombre
			FROM catalogo_cursos c
			WHERE c.id = $1 AND c.estado = 'aprobado'
			  AND c.importacion_id = (
				SELECT id FROM catalogo_importaciones ORDER BY importado_en DESC, id DESC LIMIT 1
			  )`, slot.CursoID).Scan(&nombre)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCursoNoAprobado
		}
		if err != nil {
			return nil, err
		}
		nombres[slot.CursoID] = nombre
	}
	return nombres, nil
}

func (r RepositorioPostgres) EliminarSlot(ctx context.Context, tutorID string, slotID int64) error {
	// Un horario con reserva confirmada no se borra: la reserva quedaría apuntando a un
	// slot inexistente y el mismo horario podría publicarse y reservarse otra vez.
	var reservas int
	idTexto := strconv.FormatInt(slotID, 10)
	if err := r.DB.QueryRowContext(ctx,
		`SELECT count(*) FROM reservas
		 WHERE (slot_id = $1 OR slot_id LIKE $1 || '@%')
		   AND estado = 'confirmada'`, idTexto).Scan(&reservas); err != nil {
		return err
	}
	if reservas > 0 {
		return ErrSlotConReserva
	}

	resultado, err := r.DB.ExecContext(ctx,
		`DELETE FROM slots WHERE id = $1 AND tutor_id = $2`, slotID, tutorID)
	if err != nil {
		return err
	}
	afectados, err := resultado.RowsAffected()
	if err != nil {
		return err
	}
	if afectados == 0 {
		return ErrSlotNoEncontrado
	}
	return nil
}

func (r RepositorioPostgres) CambiarCupo(ctx context.Context, tutorID string, minutos int) error {
	nuevo := CupoSemanal{TutorID: tutorID, Minutos: minutos}
	if err := nuevo.Validar(); err != nil {
		return err
	}

	transaccion, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer transaccion.Rollback()

	if _, err := transaccion.ExecContext(ctx, `
		INSERT INTO cupos_semanales (tutor_id, minutos)
		VALUES ($1, $2)
		ON CONFLICT (tutor_id) DO NOTHING`, tutorID, CupoSemanalMinimo); err != nil {
		return err
	}

	var actual int
	if err := transaccion.QueryRowContext(ctx,
		`SELECT minutos FROM cupos_semanales WHERE tutor_id = $1 FOR UPDATE`, tutorID,
	).Scan(&actual); err != nil {
		return err
	}

	// Compromisos activos: reservas confirmadas que todavía no ocurrieron. Reducir el
	// cupo con compromisos pendientes dejaría sesiones sin capacidad, así que se rechaza.
	var compromisos int
	if err := transaccion.QueryRowContext(ctx,
		`SELECT count(*) FROM reservas
		 WHERE tutor_id = $1 AND estado = 'confirmada' AND inicio > now()`, tutorID,
	).Scan(&compromisos); err != nil {
		return ErrReduccionNoVerificable
	}
	if err := ValidarCambioCupoSemanal(CupoSemanal{TutorID: tutorID, Minutos: actual}, nuevo, compromisos); err != nil {
		return err
	}

	// La disponibilidad publicada tampoco puede exceder el cupo nuevo.
	var cantidadSlots int
	if err := transaccion.QueryRowContext(ctx,
		`SELECT count(*) FROM slots WHERE tutor_id = $1`, tutorID,
	).Scan(&cantidadSlots); err != nil {
		return err
	}
	if cantidadSlots*MinutosEnUnaHora > minutos {
		return ErrCapacidadSemanal
	}
	_, err = transaccion.ExecContext(ctx, `
		UPDATE cupos_semanales
		SET minutos = $2, actualizado_en = now()
		WHERE tutor_id = $1`, tutorID, minutos)
	if err != nil {
		return err
	}
	return transaccion.Commit()
}
