package main

import (
	"context"

	modelo "uniapp/internal/application/reserva"
)

// ofertaVacia evita exponer horarios o tutores sintéticos fuera de la siembra
// de desarrollo. La oferta real se integrará con I08.
type ofertaVacia struct{}

func (ofertaVacia) Slots(context.Context) ([]modelo.Slot, error) {
	return []modelo.Slot{}, nil
}

func (ofertaVacia) SlotPorID(context.Context, string) (modelo.Slot, error) {
	return modelo.Slot{}, modelo.ErrSlotInexistente
}
