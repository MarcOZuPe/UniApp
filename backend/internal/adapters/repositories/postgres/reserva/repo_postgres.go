package reserva

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/lib/pq"
)

const prefijoSelect = "SELECT "

const columnasReserva = "id, escolar_id, tutor_id, tutor_nombre, slot_id, curso, grado, inicio, fin, tema, objetivo, estado, clave_idempotencia, creada_en, cancelada_en, motivo_cancelacion"

const columnasAdjunto = "id, nombre, tipo, tamano_bytes, estado, motivo, huella, clave_almacenamiento, creado_en"

// RepositorioPostgres usa solo las tablas reservas y reserva_adjuntos (migraciones 004 y
// 007). La unicidad por slot, el solapamiento del escolar y la idempotencia los garantiza
// la base de datos; la cuota de D07 se cuenta dentro de la misma transacción.
type RepositorioPostgres struct {
	DB                       *sql.DB
	AnticipacionRecordatorio time.Duration
}

func (r RepositorioPostgres) ReservarTransaccional(ctx context.Context, reserva *Reserva, limites Limites) (*Reserva, bool, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = tx.Rollback() }()

	// Serializa las reservas de un mismo escolar: evita que dos peticiones simultáneas
	// pasen la cuota y el solapamiento a la vez.
	if err := bloquearReservasEscolar(ctx, tx, reserva.EscolarID); err != nil {
		return nil, false, err
	}
	if existente, encontrada, err := buscarIdempotente(ctx, tx, reserva); err != nil {
		return nil, false, err
	} else if encontrada {
		return existente, false, nil
	}
	if err := validarCupoYSlot(ctx, tx, reserva, limites); err != nil {
		return nil, false, err
	}
	id, existente, err := insertarReservaNueva(ctx, tx, reserva)
	if err != nil {
		return nil, false, err
	}
	if existente != nil {
		return existente, false, nil
	}
	if err := crearDependenciasReserva(ctx, tx, id, reserva, r.AnticipacionRecordatorio); err != nil {
		return nil, false, err
	}
	if err := tx.Commit(); err != nil {
		return nil, false, err
	}
	guardada := *reserva
	guardada.ID = id
	return &guardada, true, nil
}

func bloquearReservasEscolar(ctx context.Context, tx *sql.Tx, escolarID string) error {
	_, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtext($1)::bigint)", escolarID)
	return err
}

func buscarIdempotente(ctx context.Context, tx *sql.Tx, reserva *Reserva) (*Reserva, bool, error) {
	if reserva.ClaveIdempotencia == "" {
		return nil, false, nil
	}
	existente, err := reservaPorClave(ctx, tx, reserva.EscolarID, reserva.ClaveIdempotencia)
	switch {
	case err == nil:
		return existente, true, nil
	case !errors.Is(err, ErrReservaNoEncontrada):
		return nil, false, err
	default:
		return nil, false, nil
	}
}

func validarCupoYSlot(ctx context.Context, tx *sql.Tx, reserva *Reserva, limites Limites) error {
	// El slot se revisa antes que la cuota para dar el mensaje correcto; la carrera real
	// la resuelve el índice único al insertar.
	var tomado bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM reservas WHERE slot_id = $1)", reserva.SlotID).Scan(&tomado); err != nil {
		return err
	}
	if tomado {
		return ErrSlotOcupado
	}
	var futuras int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM reservas WHERE escolar_id = $1 AND estado = 'confirmada' AND inicio > $2", reserva.EscolarID, reserva.CreadaEn).Scan(&futuras); err != nil {
		return err
	}
	if futuras >= limites.MaxFuturas {
		return ErrCuotaEscolar
	}
	inicioSemana, finSemana := SemanaLima(reserva.Inicio)
	var delCurso int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM reservas WHERE escolar_id = $1 AND curso = $2 AND estado = 'confirmada' AND inicio >= $3 AND inicio < $4", reserva.EscolarID, reserva.Curso, inicioSemana, finSemana).Scan(&delCurso); err != nil {
		return err
	}
	if delCurso >= limites.MaxPorCursoSemana {
		return ErrCuotaCursoSemana
	}
	return nil
}

func insertarReservaNueva(ctx context.Context, tx *sql.Tx, reserva *Reserva) (string, *Reserva, error) {
	var id string
	err := tx.QueryRowContext(ctx, "INSERT INTO reservas (escolar_id, tutor_id, tutor_nombre, slot_id, curso, grado, inicio, fin, tema, objetivo, estado, clave_idempotencia, creada_en) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13) RETURNING id",
		reserva.EscolarID, reserva.TutorID, reserva.TutorNombre, reserva.SlotID, reserva.Curso, reserva.Grado,
		reserva.Inicio, reserva.Fin, reserva.Tema, reserva.Objetivo, string(reserva.Estado), nullable(reserva.ClaveIdempotencia), reserva.CreadaEn,
	).Scan(&id)
	if err == nil {
		return id, nil, nil
	}
	if esCodigo(err, "23505") && nombreRestriccion(err) == "reservas_idempotencia_uq" && reserva.ClaveIdempotencia != "" {
		existente, errExistente := reservaPorClave(ctx, tx, reserva.EscolarID, reserva.ClaveIdempotencia)
		if errExistente != nil {
			return "", nil, errExistente
		}
		return "", existente, nil
	}
	return "", nil, traducirError(err)
}

func crearDependenciasReserva(
	ctx context.Context,
	tx *sql.Tx,
	id string,
	reserva *Reserva,
	anticipacion time.Duration,
) error {
	// I05: crear la sesion asociada a la reserva confirmada.
	if reserva.Estado == EstadoConfirmada {
		sesionID := "sesion-" + id
		_, err := tx.ExecContext(ctx, `
			INSERT INTO sesion_sesiones (
				id, reserva_id, tutor_id, escolar_id, inicio, fin
			)
			VALUES ($1, $2, $3, $4, $5, $6)
		`,
			sesionID,
			id,
			reserva.TutorID,
			reserva.EscolarID,
			reserva.Inicio,
			reserva.Fin,
		)
		if err != nil {
			return err
		}
	}
	// I10: persistir entregas en la misma transacción; I09 conserva sus validaciones.
	return encolarNotificaciones(ctx, tx, id, reserva, anticipacion)
}

func (r RepositorioPostgres) PorClaveIdempotencia(ctx context.Context, escolarID, clave string) (*Reserva, error) {
	return reservaPorClave(ctx, r.DB, escolarID, clave)
}

type consultaReserva interface {
	QueryRowContext(ctx context.Context, consulta string, argumentos ...any) *sql.Row
}

func reservaPorClave(ctx context.Context, base consultaReserva, escolarID, clave string) (*Reserva, error) {
	reserva, err := escanearReserva(base.QueryRowContext(ctx, prefijoSelect+columnasReserva+" FROM reservas WHERE escolar_id = $1 AND clave_idempotencia = $2", escolarID, clave))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrReservaNoEncontrada
	}
	if err != nil {
		return nil, err
	}
	return reserva, nil
}

func (r RepositorioPostgres) PorID(ctx context.Context, id string) (*Reserva, error) {
	reserva, err := escanearReserva(r.DB.QueryRowContext(ctx, prefijoSelect+columnasReserva+" FROM reservas WHERE id = $1", id))
	if errors.Is(err, sql.ErrNoRows) || esIdentificadorInvalido(err) {
		return nil, ErrReservaNoEncontrada
	}
	if err != nil {
		return nil, err
	}
	adjuntos, err := r.AdjuntosDe(ctx, reserva.ID)
	if err != nil {
		return nil, err
	}
	reserva.Adjuntos = adjuntos
	return reserva, nil
}

func (r RepositorioPostgres) PorEscolar(ctx context.Context, escolarID string) ([]Reserva, error) {
	filas, err := r.DB.QueryContext(ctx, prefijoSelect+columnasReserva+" FROM reservas WHERE escolar_id = $1 ORDER BY inicio", escolarID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = filas.Close() }()

	reservas := []Reserva{}
	for filas.Next() {
		reserva, err := escanearReserva(filas)
		if err != nil {
			return nil, err
		}
		reservas = append(reservas, *reserva)
	}
	if err := filas.Err(); err != nil {
		return nil, err
	}
	// Se cierra el cursor antes de leer los adjuntos: si no, cada agenda retiene una
	// conexión mientras pide otra y, con el pool lleno, las peticiones se bloquean entre sí.
	if err := filas.Close(); err != nil {
		return nil, err
	}
	for i := range reservas {
		adjuntos, err := r.AdjuntosDe(ctx, reservas[i].ID)
		if err != nil {
			return nil, err
		}
		reservas[i].Adjuntos = adjuntos
	}
	return reservas, nil
}

func (r RepositorioPostgres) PorTutor(ctx context.Context, tutorID string) ([]Reserva, error) {
	filas, err := r.DB.QueryContext(
		ctx,
		prefijoSelect+columnasReserva+" FROM reservas WHERE tutor_id = $1 ORDER BY inicio, id",
		tutorID,
	)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	reservas := []Reserva{}

	for filas.Next() {
		reserva, err := escanearReserva(filas)
		if err != nil {
			return nil, err
		}

		reservas = append(reservas, *reserva)
	}

	return reservas, filas.Err()
}

func (r RepositorioPostgres) SlotTomado(ctx context.Context, slotID string) (bool, error) {
	var tomado bool
	err := r.DB.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM reservas WHERE slot_id = $1)", slotID).Scan(&tomado)
	return tomado, err
}

func (r RepositorioPostgres) SlotsTomados(ctx context.Context, slotsID []string) (map[string]bool, error) {
	ocupados := make(map[string]bool, len(slotsID))
	if len(slotsID) == 0 {
		return ocupados, nil
	}
	filas, err := r.DB.QueryContext(ctx,
		"SELECT DISTINCT slot_id FROM reservas WHERE slot_id = ANY($1) AND estado = 'confirmada'", pq.Array(slotsID))
	if err != nil {
		return nil, err
	}
	defer func() { _ = filas.Close() }()
	for filas.Next() {
		var slotID string
		if err := filas.Scan(&slotID); err != nil {
			return nil, err
		}
		ocupados[slotID] = true
	}
	return ocupados, filas.Err()
}

func (r RepositorioPostgres) ContarAdjuntos(ctx context.Context, reservaID string) (int, error) {
	var total int
	err := r.DB.QueryRowContext(ctx, "SELECT count(*) FROM reserva_adjuntos WHERE reserva_id = $1", reservaID).Scan(&total)
	return total, err
}

func (r RepositorioPostgres) AgregarAdjunto(ctx context.Context, reservaID string, adjunto *Adjunto) (*Adjunto, error) {
	guardado := *adjunto
	err := r.DB.QueryRowContext(ctx, "INSERT INTO reserva_adjuntos (reserva_id, nombre, tipo, tamano_bytes, estado, motivo, huella, clave_almacenamiento, creado_en) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id",
		reservaID, adjunto.Nombre, adjunto.Tipo, adjunto.TamanoBytes, string(adjunto.Estado), adjunto.Motivo,
		adjunto.Huella, adjunto.ClaveAlmacenamiento, adjunto.CreadoEn,
	).Scan(&guardado.ID)
	if err != nil {
		return nil, traducirError(err)
	}
	return &guardado, nil
}

// AgregarAdjuntoConLimite bloquea la reserva, comprueba duplicados y cupo, e
// inserta el adjunto dentro de la misma transaccion.
func (r RepositorioPostgres) AgregarAdjuntoConLimite(ctx context.Context, reservaID string, adjunto *Adjunto, maximo int) (*Adjunto, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var reservaBloqueada string
	if err := tx.QueryRowContext(ctx, "SELECT id FROM reservas WHERE id = $1 FOR UPDATE", reservaID).Scan(&reservaBloqueada); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrReservaNoEncontrada
		}
		return nil, err
	}

	existente, err := escanearAdjunto(tx.QueryRowContext(ctx,
		prefijoSelect+columnasAdjunto+" FROM reserva_adjuntos WHERE reserva_id = $1 AND huella = $2 LIMIT 1",
		reservaID, adjunto.Huella))
	if err == nil {
		return existente, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	var total int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM reserva_adjuntos WHERE reserva_id = $1", reservaID).Scan(&total); err != nil {
		return nil, err
	}
	if total >= maximo {
		return nil, ErrAdjuntosLlenos
	}

	guardado := *adjunto
	if err := tx.QueryRowContext(ctx, "INSERT INTO reserva_adjuntos (reserva_id, nombre, tipo, tamano_bytes, estado, motivo, huella, clave_almacenamiento, creado_en) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id",
		reservaID, adjunto.Nombre, adjunto.Tipo, adjunto.TamanoBytes, string(adjunto.Estado), adjunto.Motivo,
		adjunto.Huella, adjunto.ClaveAlmacenamiento, adjunto.CreadoEn,
	).Scan(&guardado.ID); err != nil {
		return nil, traducirError(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &guardado, nil
}

func (r RepositorioPostgres) AdjuntosDe(ctx context.Context, reservaID string) ([]Adjunto, error) {
	filas, err := r.DB.QueryContext(ctx, prefijoSelect+columnasAdjunto+" FROM reserva_adjuntos WHERE reserva_id = $1 ORDER BY creado_en", reservaID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = filas.Close() }()

	adjuntos := []Adjunto{}
	for filas.Next() {
		adjunto, err := escanearAdjunto(filas)
		if err != nil {
			return nil, err
		}
		adjuntos = append(adjuntos, *adjunto)
	}
	return adjuntos, filas.Err()
}

func (r RepositorioPostgres) AdjuntoPorID(ctx context.Context, reservaID, adjuntoID string) (*Adjunto, error) {
	adjunto, err := escanearAdjunto(r.DB.QueryRowContext(ctx, prefijoSelect+columnasAdjunto+" FROM reserva_adjuntos WHERE id = $1 AND reserva_id = $2", adjuntoID, reservaID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrAdjuntoNoEncontrado
	}
	return adjunto, err
}

func (r RepositorioPostgres) ActualizarAdjunto(ctx context.Context, adjuntoID string, estado EstadoAdjunto, motivo string) error {
	resultado, err := r.DB.ExecContext(ctx, "UPDATE reserva_adjuntos SET estado = $2, motivo = $3, actualizado_en = now() WHERE id = $1", adjuntoID, string(estado), motivo)
	if err != nil {
		return err
	}
	if filas, _ := resultado.RowsAffected(); filas == 0 {
		return ErrAdjuntoNoEncontrado
	}
	return nil
}

type filaEscaner interface{ Scan(destino ...any) error }

func escanearReserva(fila filaEscaner) (*Reserva, error) {
	var reserva Reserva
	var estado string
	var clave sql.NullString
	var cancelada sql.NullTime
	var motivo string
	if err := fila.Scan(
		&reserva.ID, &reserva.EscolarID, &reserva.TutorID, &reserva.TutorNombre, &reserva.SlotID,
		&reserva.Curso, &reserva.Grado, &reserva.Inicio, &reserva.Fin, &reserva.Tema, &reserva.Objetivo,
		&estado, &clave, &reserva.CreadaEn, &cancelada, &motivo,
	); err != nil {
		return nil, err
	}
	reserva.Estado = Estado(estado)
	reserva.ClaveIdempotencia = clave.String
	reserva.MotivoCancelacion = motivo
	if cancelada.Valid {
		instante := cancelada.Time
		reserva.CanceladaEn = &instante
	}
	return &reserva, nil
}

func (r RepositorioPostgres) CancelarTransaccional(ctx context.Context, reservaID, actorID, motivo string, ahora time.Time) (*Reserva, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var estado string
	var inicio time.Time
	if err := tx.QueryRowContext(ctx,
		`SELECT estado, inicio FROM reservas WHERE id = $1 FOR UPDATE`, reservaID).Scan(&estado, &inicio); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrReservaNoEncontrada
		}
		return nil, err
	}
	actual := &Reserva{ID: reservaID, Estado: Estado(estado), Inicio: inicio, MotivoCancelacion: motivo}
	if err := actual.Cancelar(motivo, ahora); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE reservas SET estado = 'cancelada', cancelada_en = $2, motivo_cancelacion = $3 WHERE id = $1`,
		reservaID, ahora.UTC(), actual.MotivoCancelacion); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO reserva_historial (reserva_id, estado_anterior, estado_nuevo, motivo, actor_id)
		 VALUES ($1, $2, 'cancelada', $3, $4)`, reservaID, estado, actual.MotivoCancelacion, actorID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.PorID(ctx, reservaID)
}

func (r RepositorioPostgres) ReprogramarTransaccional(ctx context.Context, reservaID string, slot Slot, actorID, motivo string, ahora time.Time) (*Reserva, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var estado string
	var slotActual string
	if err := tx.QueryRowContext(ctx,
		`SELECT estado, slot_id FROM reservas WHERE id = $1 FOR UPDATE`, reservaID).Scan(&estado, &slotActual); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrReservaNoEncontrada
		}
		return nil, err
	}
	var ocupado bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM reservas WHERE slot_id = $1 AND estado = 'confirmada' AND id <> $2)`,
		slot.ID, reservaID).Scan(&ocupado); err != nil {
		return nil, err
	}
	if ocupado {
		return nil, ErrSlotOcupado
	}
	actual := &Reserva{ID: reservaID, Estado: Estado(estado), SlotID: slotActual}
	if err := actual.Reprogramar(slot, ahora); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE reservas SET slot_id = $2, tutor_id = $3, tutor_nombre = $4, curso = $5,
		        inicio = $6, fin = $7 WHERE id = $1`,
		reservaID, actual.SlotID, actual.TutorID, actual.TutorNombre, actual.Curso,
		actual.Inicio, actual.Fin); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO reserva_historial (reserva_id, estado_anterior, estado_nuevo, motivo, actor_id)
		 VALUES ($1, 'confirmada', 'confirmada', $2, $3)`,
		reservaID, fmt.Sprintf("reprogramada de %s a %s: %s", slotActual, slot.ID, motivo), actorID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.PorID(ctx, reservaID)
}

func (r RepositorioPostgres) HistorialDe(ctx context.Context, reservaID string) ([]EventoHistorial, error) {
	filas, err := r.DB.QueryContext(ctx,
		`SELECT id, reserva_id, estado_anterior, estado_nuevo, motivo, actor_id, creado_en
		 FROM reserva_historial WHERE reserva_id = $1 ORDER BY creado_en`, reservaID)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	eventos := make([]EventoHistorial, 0)
	for filas.Next() {
		var evento EventoHistorial
		var anterior, nuevo string
		if err := filas.Scan(&evento.ID, &evento.ReservaID, &anterior, &nuevo, &evento.Motivo, &evento.ActorID, &evento.CreadoEn); err != nil {
			return nil, err
		}
		evento.EstadoAnterior = Estado(anterior)
		evento.EstadoNuevo = Estado(nuevo)
		eventos = append(eventos, evento)
	}
	return eventos, filas.Err()
}

func escanearAdjunto(fila filaEscaner) (*Adjunto, error) {
	var adjunto Adjunto
	var estado string
	var motivo sql.NullString
	var huella sql.NullString
	var clave sql.NullString
	var creadoEn time.Time
	if err := fila.Scan(
		&adjunto.ID, &adjunto.Nombre, &adjunto.Tipo, &adjunto.TamanoBytes, &estado, &motivo,
		&huella, &clave, &creadoEn,
	); err != nil {
		return nil, err
	}
	adjunto.Estado = EstadoAdjunto(estado)
	adjunto.Motivo = motivo.String
	adjunto.Huella = huella.String
	adjunto.ClaveAlmacenamiento = clave.String
	adjunto.CreadoEn = creadoEn
	return &adjunto, nil
}

func nullable(texto string) any {
	if texto == "" {
		return nil
	}
	return texto
}

func esCodigo(err error, codigo string) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && string(pqErr.Code) == codigo
}

func nombreRestriccion(err error) string {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return pqErr.Constraint
	}
	return ""
}

// traducirError convierte las violaciones de integridad en errores del dominio, para que
// el controlador responda 409 o 403 sin filtrar detalles de Postgres.
func traducirError(err error) error {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case "23505":
			if pqErr.Constraint == "reservas_idempotencia_uq" {
				return ErrIdempotenciaConflicto
			}
			return ErrSlotOcupado
		case "23P01":
			return ErrSolapamiento
		case "23503":
			return ErrNoAutorizado
		case "23514":
			return ErrReservaInvalida
		}
	}
	return err
}

// esIdentificadorInvalido reconoce el error de PostgreSQL cuando un UUID mal
// formado llega al driver: el recurso debe tratarse como inexistente.
func esIdentificadorInvalido(err error) bool {
	var errorPostgres *pq.Error
	return errors.As(err, &errorPostgres) && errorPostgres.Code == "22P02"
}
