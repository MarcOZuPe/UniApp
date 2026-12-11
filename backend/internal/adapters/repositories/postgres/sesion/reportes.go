package sesion

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lib/pq"
)

// RepositorioReportesPostgres implementa el puerto de I18.
type RepositorioReportesPostgres struct {
	DB *sql.DB
}

// SesionesEntre lee las sesiones del periodo en una sola transaccion de
// lectura, para que el reporte sea una foto coherente. Carga las sesiones y
// sus asistencias, ausencias y resultados con una consulta por tabla (no una
// por sesion): con 500 sesiones son 4 consultas en vez de 2000 (I23).
func (r RepositorioReportesPostgres) SesionesEntre(ctx context.Context, filtro FiltroReporte) ([]*Sesion, error) {
	transaccion, err := r.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer transaccion.Rollback()

	sesiones, err := cargarSesionesEntre(ctx, transaccion, filtro)
	if err != nil {
		return nil, err
	}
	if err := completarSesiones(ctx, transaccion, sesiones); err != nil {
		return nil, err
	}
	if err := transaccion.Commit(); err != nil {
		return nil, err
	}
	return sesiones, nil
}

func (r RepositorioReportesPostgres) RegistrarReporte(ctx context.Context, registro RegistroReporte) error {
	_, err := r.DB.ExecContext(ctx, `
		INSERT INTO sesion_reportes (id, generado_por, generado_en, desde, hasta, tutor_id, formato, filas, sha256)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, registro.ID, registro.GeneradoPor, registro.GeneradoEn, registro.Desde, registro.Hasta,
		registro.TutorID, string(registro.Formato), registro.Filas, registro.SHA256)
	var errPostgres *pq.Error
	if errors.As(err, &errPostgres) && (errPostgres.Code == "23505" || errPostgres.Code.Class() == "23") {
		return ErrReporteInvalido
	}
	return err
}

func (r RepositorioReportesPostgres) ReportesRecientes(ctx context.Context, limite int) ([]RegistroReporte, error) {
	if limite <= 0 {
		limite = 50
	}
	filas, err := r.DB.QueryContext(ctx, `
		SELECT id, generado_por, generado_en, desde, hasta, tutor_id, formato, filas, sha256
		FROM sesion_reportes
		ORDER BY generado_en DESC, id
		LIMIT $1
	`, limite)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	registros := []RegistroReporte{}
	for filas.Next() {
		var registro RegistroReporte
		var formato string
		if err := filas.Scan(&registro.ID, &registro.GeneradoPor, &registro.GeneradoEn, &registro.Desde,
			&registro.Hasta, &registro.TutorID, &formato, &registro.Filas, &registro.SHA256); err != nil {
			return nil, err
		}
		registro.Formato = FormatoReporte(formato)
		registro.GeneradoEn, registro.Desde, registro.Hasta = registro.GeneradoEn.UTC(), registro.Desde.UTC(), registro.Hasta.UTC()
		registros = append(registros, registro)
	}
	return registros, filas.Err()
}
