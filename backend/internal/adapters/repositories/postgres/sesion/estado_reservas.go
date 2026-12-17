package sesion

import (
	"context"
	"database/sql"
	"regexp"
	"strings"

	"github.com/lib/pq"
)

// EstadoReservasPostgres implementa el puerto EstadoReservas leyendo
// reservas.estado, que el flujo D actualiza al cancelar (I16, migración 021).
// Solo lee: el flujo E no escribe en tablas del flujo D.
type EstadoReservasPostgres struct {
	DB *sql.DB
}

var patronUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func (r EstadoReservasPostgres) Cancelada(ctx context.Context, reservaID string) (bool, error) {
	estados, err := r.Canceladas(ctx, []string{reservaID})
	if err != nil {
		return false, err
	}
	return estados[reservaID], nil
}

// Canceladas responde por lote para que el reporte haga una sola consulta.
// Un identificador que no es UUID no puede existir en reservas.id y se
// responde como no cancelado, sin enviarlo a la base.
func (r EstadoReservasPostgres) Canceladas(ctx context.Context, reservaIDs []string) (map[string]bool, error) {
	estados := make(map[string]bool, len(reservaIDs))
	validos := make([]string, 0, len(reservaIDs))
	for _, id := range reservaIDs {
		estados[id] = false
		if patronUUID.MatchString(id) {
			validos = append(validos, id)
		}
	}
	if len(validos) == 0 {
		return estados, nil
	}

	filas, err := r.DB.QueryContext(ctx,
		`SELECT id::text FROM reservas WHERE id = ANY($1::uuid[]) AND estado = 'cancelada'`,
		pq.Array(validos),
	)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	// id::text sale en minúsculas; se marca la forma en que se preguntó.
	porMinusculas := make(map[string][]string, len(validos))
	for _, id := range validos {
		clave := strings.ToLower(id)
		porMinusculas[clave] = append(porMinusculas[clave], id)
	}
	for filas.Next() {
		var id string
		if err := filas.Scan(&id); err != nil {
			return nil, err
		}
		for _, original := range porMinusculas[id] {
			estados[original] = true
		}
	}
	return estados, filas.Err()
}
