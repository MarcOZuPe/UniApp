package main

import (
	"context"
	"errors"
	"testing"

	modeloReserva "uniapp/internal/application/reserva"
	"uniapp/internal/infrastructure/config"
)

func TestOfertaVaciaNoExponeDatosSinteticos(t *testing.T) {
	var oferta modeloReserva.PuertoOferta = ofertaVacia{}
	slots, err := oferta.Slots(context.Background())
	if err != nil || len(slots) != 0 {
		t.Fatalf("la oferta vacía no debe tener horarios: %v %v", slots, err)
	}
	if _, err := oferta.SlotPorID(context.Background(), "slot-i04-01"); !errors.Is(err, modeloReserva.ErrSlotInexistente) {
		t.Fatalf("se esperaba ErrSlotInexistente, se obtuvo %v", err)
	}
	sinSemilla := ofertaConTutorReal(nil, config.Config{SembrarSintetico: false})
	slots, err = sinSemilla.Slots(context.Background())
	if err != nil || len(slots) != 0 {
		t.Fatalf("sin SEED_SYNTHETIC no deben exponerse horarios sintéticos: %v %v", slots, err)
	}
}
