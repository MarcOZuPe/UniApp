package retencion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/lib/pq"

	dominio "uniapp/internal/domain/retencion"
)

type RepositorioPostgres struct{ DB *sql.DB }

func (repositorio RepositorioPostgres) ListarPoliticas(ctx context.Context) ([]dominio.Politica, error) {
	filas, err := repositorio.DB.QueryContext(ctx, `SELECT tipo, plazo_dias, aprobada_por, aprobada_en, actualizada_en
		FROM retencion_politicas ORDER BY tipo`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = filas.Close() }()
	politicas := make([]dominio.Politica, 0)
	for filas.Next() {
		var politica dominio.Politica
		if err := filas.Scan(&politica.Tipo, &politica.PlazoDias, &politica.AprobadaPor, &politica.AprobadaEn, &politica.ActualizadaEn); err != nil {
			return nil, err
		}
		politicas = append(politicas, politica)
	}
	return politicas, filas.Err()
}

func (repositorio RepositorioPostgres) Politica(ctx context.Context, tipo dominio.Tipo) (*dominio.Politica, error) {
	var politica dominio.Politica
	err := repositorio.DB.QueryRowContext(ctx, `SELECT tipo, plazo_dias, aprobada_por, aprobada_en, actualizada_en
		FROM retencion_politicas WHERE tipo=$1`, string(tipo)).
		Scan(&politica.Tipo, &politica.PlazoDias, &politica.AprobadaPor, &politica.AprobadaEn, &politica.ActualizadaEn)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, dominio.ErrPoliticaNoExiste
	}
	if err != nil {
		return nil, err
	}
	return &politica, nil
}

func (repositorio RepositorioPostgres) GuardarPolitica(ctx context.Context, politica dominio.Politica) error {
	_, err := repositorio.DB.ExecContext(ctx, `INSERT INTO retencion_politicas
		(tipo, plazo_dias, aprobada_por, aprobada_en, actualizada_en)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (tipo) DO UPDATE SET plazo_dias=EXCLUDED.plazo_dias,
			aprobada_por=EXCLUDED.aprobada_por, aprobada_en=EXCLUDED.aprobada_en,
			actualizada_en=EXCLUDED.actualizada_en`,
		string(politica.Tipo), politica.PlazoDias, politica.AprobadaPor, politica.AprobadaEn, politica.ActualizadaEn)
	return err
}

func (repositorio RepositorioPostgres) ListarExcepciones(ctx context.Context, tipo dominio.Tipo) ([]dominio.Excepcion, error) {
	consulta := `SELECT id, tipo, referencia_id, motivo, aprobada_por, creada_en, expira_en,
		revocada_en, COALESCE(revocada_por,'') FROM retencion_excepciones`
	argumentos := []any{}
	if tipo != "" {
		consulta += " WHERE tipo=$1"
		argumentos = append(argumentos, string(tipo))
	}
	consulta += " ORDER BY creada_en DESC, id DESC"
	filas, err := repositorio.DB.QueryContext(ctx, consulta, argumentos...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = filas.Close() }()
	excepciones := make([]dominio.Excepcion, 0)
	for filas.Next() {
		var excepcion dominio.Excepcion
		var revocadaEn sql.NullTime
		if err := filas.Scan(&excepcion.ID, &excepcion.Tipo, &excepcion.ReferenciaID, &excepcion.Motivo,
			&excepcion.AprobadaPor, &excepcion.CreadaEn, &excepcion.ExpiraEn,
			&revocadaEn, &excepcion.RevocadaPor); err != nil {
			return nil, err
		}
		if revocadaEn.Valid {
			momento := revocadaEn.Time
			excepcion.RevocadaEn = &momento
		}
		excepciones = append(excepciones, excepcion)
	}
	return excepciones, filas.Err()
}

func (repositorio RepositorioPostgres) CrearExcepcion(ctx context.Context, excepcion dominio.Excepcion) (*dominio.Excepcion, error) {
	err := repositorio.DB.QueryRowContext(ctx, `INSERT INTO retencion_excepciones
		(tipo, referencia_id, motivo, aprobada_por, creada_en, expira_en)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		string(excepcion.Tipo), excepcion.ReferenciaID, excepcion.Motivo,
		excepcion.AprobadaPor, excepcion.CreadaEn, excepcion.ExpiraEn).Scan(&excepcion.ID)
	if err != nil {
		return nil, err
	}
	return &excepcion, nil
}

func (repositorio RepositorioPostgres) RevocarExcepcion(
	ctx context.Context,
	id int64,
	actorID string,
	ahora time.Time,
) error {
	resultado, err := repositorio.DB.ExecContext(ctx, `UPDATE retencion_excepciones
		SET revocada_en=$2, revocada_por=$3
		WHERE id=$1 AND revocada_en IS NULL`, id, ahora, actorID)
	if err != nil {
		return err
	}
	filas, err := resultado.RowsAffected()
	if err != nil {
		return err
	}
	if filas == 0 {
		return dominio.ErrExcepcionNoExiste
	}
	return nil
}

func (repositorio RepositorioPostgres) Ejecutar(
	ctx context.Context,
	tipo dominio.Tipo,
	corte time.Time,
	excluir []string,
) (dominio.Resultado, error) {
	resultado := dominio.Resultado{Tipo: tipo}
	exclusiones := pq.Array(excluir)
	tx, err := repositorio.DB.BeginTx(ctx, nil)
	if err != nil {
		return resultado, err
	}
	defer func() { _ = tx.Rollback() }()

	var filas *sql.Rows
	switch tipo {
	case dominio.EvidenciasIncidente:
		filas, err = tx.QueryContext(ctx, `DELETE FROM incidente_evidencias
			WHERE creado_en < $1 AND id::text <> ALL($2)
			RETURNING clave_almacenamiento`, corte, exclusiones)
	case dominio.AdjuntosReserva:
		filas, err = tx.QueryContext(ctx, `DELETE FROM reserva_adjuntos
			WHERE creado_en < $1 AND id::text <> ALL($2)
			RETURNING COALESCE(clave_almacenamiento,'')`, corte, exclusiones)
	case dominio.DocumentosTutor:
		filas, err = tx.QueryContext(ctx, `DELETE FROM tutor_documentos
			WHERE creado_en < $1 AND id::text <> ALL($2)
			RETURNING id::text`, corte, exclusiones)
	case dominio.SesionesExpiradas:
		filas, err = tx.QueryContext(ctx, `DELETE FROM sesiones
			WHERE expira_en < $1 AND usuario_id::text <> ALL($2)
			RETURNING ''`, corte, exclusiones)
	default:
		return resultado, dominio.ErrTipoNoSoportado
	}
	if err != nil {
		return resultado, err
	}
	for filas.Next() {
		var clave string
		if err := filas.Scan(&clave); err != nil {
			_ = filas.Close()
			return resultado, err
		}
		resultado.Eliminados++
		if clave != "" {
			resultado.Claves = append(resultado.Claves, clave)
		}
	}
	if err := filas.Close(); err != nil {
		return resultado, err
	}
	if err := tx.Commit(); err != nil {
		return resultado, err
	}
	return resultado, nil
}

// Registrar escribe en la bitacora inmutable. La categoria retencion y el rol
// sistema se agregan en la migracion 022.
func (repositorio RepositorioPostgres) Registrar(ctx context.Context, evento dominio.EventoAuditoria) error {
	detalle, err := json.Marshal(evento.Detalle)
	if err != nil {
		return err
	}
	rol := evento.ActorRol
	if rol == "" {
		rol = "sistema"
	}
	_, err = repositorio.DB.ExecContext(ctx, `INSERT INTO logs_sistema
		(categoria, evento, actor_id, actor_rol, ip, detalle)
		VALUES ('retencion', $1, NULLIF($2,'')::uuid, $3, $4, $5::jsonb)`,
		evento.Evento, evento.ActorID, rol, evento.IP, string(detalle))
	return err
}

var _ dominio.Auditoria = RepositorioPostgres{}
