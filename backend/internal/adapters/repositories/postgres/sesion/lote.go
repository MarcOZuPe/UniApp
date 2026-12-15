package sesion

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/lib/pq"
)

// Lecturas por lotes para el reporte de I18 (optimizacion de I23). Aplican las
// mismas reglas de restauracion que las lecturas de una sola sesion
// (cargarSesion, cargarMinutos), pero con una consulta por tabla.

func cargarSesionesEntre(ctx context.Context, tx *sql.Tx, filtro FiltroReporte) ([]*Sesion, error) {
	filas, err := tx.QueryContext(ctx, `
		SELECT id, reserva_id, tutor_id, escolar_id, inicio, fin
		FROM sesion_sesiones
		WHERE inicio >= $1 AND inicio < $2 AND ($3 = '' OR tutor_id = $3)
		ORDER BY inicio, id
	`, filtro.Desde(), filtro.Hasta(), filtro.TutorID())
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	var sesiones []*Sesion
	for filas.Next() {
		var id, reservaID, tutorID, escolarID string
		var inicio, fin time.Time
		if err := filas.Scan(&id, &reservaID, &tutorID, &escolarID, &inicio, &fin); err != nil {
			return nil, err
		}
		sesion, err := NuevaSesion(id, reservaID, tutorID, escolarID, inicio, fin)
		if err != nil {
			return nil, fmt.Errorf("sesion almacenada invalida: %w", err)
		}
		sesiones = append(sesiones, sesion)
	}
	return sesiones, filas.Err()
}

// completarSesiones agrega asistencias, ausencias y resultados a las sesiones.
// El orden dentro de cada sesion es el mismo que en cargarSesion.
func completarSesiones(ctx context.Context, tx *sql.Tx, sesiones []*Sesion) error {
	if len(sesiones) == 0 {
		return nil
	}
	porID := make(map[string]*Sesion, len(sesiones))
	ids := make([]string, len(sesiones))
	for i, s := range sesiones {
		porID[s.ID()] = s
		ids[i] = s.ID()
	}
	if err := completarAsistencias(ctx, tx, ids, porID); err != nil {
		return err
	}
	if err := completarAusencias(ctx, tx, ids, porID); err != nil {
		return err
	}
	return completarResultados(ctx, tx, ids, porID)
}

func completarAsistencias(ctx context.Context, tx *sql.Tx, ids []string, porID map[string]*Sesion) error {
	return recorrer(ctx, tx, `SELECT sesion_id, usuario_id, rol, declarada_en
		FROM sesion_asistencias WHERE sesion_id = ANY($1)
		ORDER BY sesion_id, declarada_en, usuario_id`, ids,
		func(filas *sql.Rows) error {
			var sesionID, usuarioID, rol string
			var declaradaEn time.Time
			if err := filas.Scan(&sesionID, &usuarioID, &rol, &declaradaEn); err != nil {
				return err
			}
			s := porID[sesionID]
			if err := s.RestaurarAsistencia(usuarioID, declaradaEn); err != nil {
				return fmt.Errorf("asistencia almacenada invalida: %w", err)
			}
			asistencias := s.Asistencias()
			if string(asistencias[len(asistencias)-1].Rol()) != rol {
				return fmt.Errorf("rol de asistencia inconsistente")
			}
			return nil
		})
}

func completarAusencias(ctx context.Context, tx *sql.Tx, ids []string, porID map[string]*Sesion) error {
	return recorrer(ctx, tx, `SELECT sesion_id, usuario_id, rol, reportada_en
		FROM sesion_ausencias WHERE sesion_id = ANY($1)
		ORDER BY sesion_id, reportada_en, usuario_id`, ids,
		func(filas *sql.Rows) error {
			var sesionID, usuarioID, rol string
			var reportadaEn time.Time
			if err := filas.Scan(&sesionID, &usuarioID, &rol, &reportadaEn); err != nil {
				return err
			}
			s := porID[sesionID]
			if err := s.RestaurarAusencia(usuarioID, reportadaEn); err != nil {
				return fmt.Errorf("ausencia almacenada invalida: %w", err)
			}
			ausencias := s.Ausencias()
			if string(ausencias[len(ausencias)-1].Rol()) != rol {
				return fmt.Errorf("rol de ausencia inconsistente")
			}
			return nil
		})
}

func completarResultados(ctx context.Context, tx *sql.Tx, ids []string, porID map[string]*Sesion) error {
	return recorrer(ctx, tx, `SELECT sesion_id, usuario_id, resumen, registrado_en
		FROM sesion_resultados WHERE sesion_id = ANY($1)`, ids,
		func(filas *sql.Rows) error {
			var sesionID, usuarioID, resumen string
			var registradoEn time.Time
			if err := filas.Scan(&sesionID, &usuarioID, &resumen, &registradoEn); err != nil {
				return err
			}
			if err := porID[sesionID].RestaurarResultado(usuarioID, resumen, registradoEn); err != nil {
				return fmt.Errorf("resultado almacenado invalido: %w", err)
			}
			return nil
		})
}

// MinutosDeSesiones lee los minutos (con su auditoria) de varias sesiones en
// una transaccion de lectura y dos consultas. Las sesiones sin registro no
// aparecen en el mapa. Implementa el puerto opcional LectorMinutosEnLote.
func (r RepositorioMinutosPostgres) MinutosDeSesiones(ctx context.Context, sesionIDs []string) (map[string]*RegistroMinutos, error) {
	resultado := make(map[string]*RegistroMinutos, len(sesionIDs))
	if len(sesionIDs) == 0 {
		return resultado, nil
	}
	tx, err := r.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	datos, orden, err := leerDatosMinutos(ctx, tx, sesionIDs)
	if err != nil {
		return nil, err
	}
	if err := leerAuditoriaMinutos(ctx, tx, sesionIDs, datos); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	for _, id := range orden {
		registro, err := RestaurarRegistroMinutos(*datos[id])
		if err != nil {
			return nil, fmt.Errorf("minutos almacenados invalidos: %w", err)
		}
		resultado[id] = registro
	}
	return resultado, nil
}

func leerDatosMinutos(
	ctx context.Context,
	tx *sql.Tx,
	sesionIDs []string,
) (map[string]*DatosRegistroMinutos, []string, error) {
	datos := map[string]*DatosRegistroMinutos{}
	var orden []string
	err := recorrer(ctx, tx, `SELECT `+columnasMinutos+`
		FROM sesion_minutos m JOIN sesion_sesiones s ON s.id = m.sesion_id
		WHERE m.sesion_id = ANY($1)`, sesionIDs,
		func(filas *sql.Rows) error {
			var d DatosRegistroMinutos
			var estado string
			var verificados sql.NullInt64
			if err := filas.Scan(&d.SesionID, &d.ReservaID, &d.TutorID, &d.EscolarID, &d.FinSesion,
				&estado, &d.Propuestos, &verificados, &d.DisputadoPor); err != nil {
				return err
			}
			d.Estado = EstadoMinutos(estado)
			d.Verificados = enteroDe(verificados)
			datos[d.SesionID] = &d
			orden = append(orden, d.SesionID)
			return nil
		})
	return datos, orden, err
}

func leerAuditoriaMinutos(
	ctx context.Context,
	tx *sql.Tx,
	sesionIDs []string,
	datos map[string]*DatosRegistroMinutos,
) error {
	return recorrer(ctx, tx, `SELECT sesion_id, accion, actor_id, valor_anterior, valor_nuevo, motivo, registrada_en
		FROM sesion_minutos_auditoria WHERE sesion_id = ANY($1) ORDER BY sesion_id, id`, sesionIDs,
		func(filas *sql.Rows) error {
			var sesionID, accion string
			var e DatosEntradaAuditoria
			var anterior, nuevo sql.NullInt64
			if err := filas.Scan(&sesionID, &accion, &e.ActorID, &anterior, &nuevo, &e.Motivo, &e.RegistradaEn); err != nil {
				return err
			}
			d, ok := datos[sesionID]
			if !ok {
				return errors.New("auditoria de minutos sin registro")
			}
			e.Accion = AccionMinutos(accion)
			e.ValorAnterior, e.ValorNuevo = enteroDe(anterior), enteroDe(nuevo)
			d.Auditoria = append(d.Auditoria, e)
			return nil
		})
}

// recorrer ejecuta una consulta con la lista de IDs como $1 y llama a leer
// por cada fila.
func recorrer(ctx context.Context, tx *sql.Tx, consulta string, ids []string, leer func(*sql.Rows) error) error {
	filas, err := tx.QueryContext(ctx, consulta, pq.Array(ids))
	if err != nil {
		return err
	}
	defer filas.Close()
	for filas.Next() {
		if err := leer(filas); err != nil {
			return err
		}
	}
	return filas.Err()
}
