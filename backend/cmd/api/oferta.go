package main

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"time"

	modelo "uniapp/internal/application/reserva"
)

const (
	formatoIDOferta       = "%d@%s"
	formatoInstanteOferta = "2006-01-02T15:04:05Z"
	diasHorizonteOferta   = int(modelo.HorizonteMaximo / (24 * time.Hour))
)

// ofertaPublicada compone la oferta real a partir de la disponibilidad semanal
// de los tutores y los cursos aprobados del catálogo vigente (I08).
type ofertaPublicada struct {
	DB    *sql.DB
	ahora func() time.Time
}

func nuevaOfertaPublicada(baseDatos *sql.DB) *ofertaPublicada {
	return &ofertaPublicada{
		DB:    baseDatos,
		ahora: func() time.Time { return time.Now().UTC() },
	}
}

type franjaOferta struct {
	ID          int64
	TutorID     string
	TutorNombre string
	Curso       string
	DiaSemana   time.Weekday
	Inicio      time.Duration
	Fin         time.Duration
}

func (o *ofertaPublicada) Slots(ctx context.Context) ([]modelo.Slot, error) {
	franjas, err := o.cargarFranjas(ctx)
	if err != nil {
		return nil, err
	}
	return expandirFranjas(franjas, o.ahora().UTC()), nil
}

func (o *ofertaPublicada) SlotPorID(ctx context.Context, id string) (modelo.Slot, error) {
	slots, err := o.Slots(ctx)
	if err != nil {
		return modelo.Slot{}, err
	}
	for _, slot := range slots {
		if slot.ID == id {
			return slot, nil
		}
	}
	return modelo.Slot{}, modelo.ErrSlotInexistente
}

func (o *ofertaPublicada) cargarFranjas(ctx context.Context) ([]franjaOferta, error) {
	filas, err := o.DB.QueryContext(ctx, `
		SELECT s.id, s.tutor_id::text, u.nombre_uso, c.nombre,
		       s.dia_semana, s.inicio_minuto, s.fin_minuto
		FROM slots s
		JOIN usuarios u ON u.id = s.tutor_id
		JOIN catalogo_cursos c ON c.id = s.curso_id
		WHERE u.activo
		  AND c.estado = 'aprobado'
		  AND c.importacion_id = (
			SELECT id FROM catalogo_importaciones ORDER BY importado_en DESC, id DESC LIMIT 1
		  )
		ORDER BY s.dia_semana, s.inicio_minuto, s.id`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()

	franjas := make([]franjaOferta, 0)
	for filas.Next() {
		var franja franjaOferta
		var dia, inicio, fin int
		if err := filas.Scan(&franja.ID, &franja.TutorID, &franja.TutorNombre,
			&franja.Curso, &dia, &inicio, &fin); err != nil {
			return nil, err
		}
		franja.DiaSemana = time.Weekday(dia)
		franja.Inicio = time.Duration(inicio) * time.Minute
		franja.Fin = time.Duration(fin) * time.Minute
		franjas = append(franjas, franja)
	}
	if err := filas.Err(); err != nil {
		return nil, err
	}
	return franjas, nil
}

func expandirFranjas(franjas []franjaOferta, ahora time.Time) []modelo.Slot {
	local := ahora.In(modelo.ZonaLima)
	inicioDia := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, modelo.ZonaLima)
	slots := make([]modelo.Slot, 0)
	for _, franja := range franjas {
		for dia := 0; dia <= diasHorizonteOferta; dia++ {
			fecha := inicioDia.AddDate(0, 0, dia)
			if fecha.Weekday() != franja.DiaSemana {
				continue
			}
			inicio := fecha.Add(franja.Inicio).UTC()
			fin := fecha.Add(franja.Fin).UTC()
			if !fin.After(ahora) {
				continue
			}
			slots = append(slots, modelo.Slot{
				ID:          fmt.Sprintf(formatoIDOferta, franja.ID, inicio.Format(formatoInstanteOferta)),
				TutorID:     franja.TutorID,
				TutorNombre: franja.TutorNombre,
				Curso:       franja.Curso,
				Inicio:      inicio,
				Fin:         fin,
			})
		}
	}
	sort.Slice(slots, func(i, j int) bool {
		if slots[i].Inicio.Equal(slots[j].Inicio) {
			return slots[i].ID < slots[j].ID
		}
		return slots[i].Inicio.Before(slots[j].Inicio)
	})
	return slots
}

// ofertaVacia se usa como salvaguarda si no hay base de datos disponible.
type ofertaVacia struct{}

func (ofertaVacia) Slots(context.Context) ([]modelo.Slot, error) {
	return []modelo.Slot{}, nil
}

func (ofertaVacia) SlotPorID(context.Context, string) (modelo.Slot, error) {
	return modelo.Slot{}, modelo.ErrSlotInexistente
}
