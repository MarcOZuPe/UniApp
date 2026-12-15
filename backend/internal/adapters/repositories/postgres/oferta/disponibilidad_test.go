package oferta_test

import (
	"context"
	"errors"
	"testing"
	"time"

	repo "uniapp/internal/adapters/repositories/postgres/oferta"
)

func TestAgregarSlotsYConsultarDisponibilidad(t *testing.T) {
	baseDatos := baseParaErrores(t)
	tutor := usuarioParaErrores(t, baseDatos, "tutor.disponibilidad@example.test", 3)
	repositorio := repo.RepositorioPostgres{DB: baseDatos}
	ctx := context.Background()

	slot := func(dia time.Weekday, inicio time.Duration) repo.SlotSemanal {
		return repo.SlotSemanal{TutorID: tutor, DiaSemana: dia, Inicio: inicio, Fin: inicio + time.Hour}
	}
	cupo, creados, err := repositorio.AgregarSlots(ctx, tutor, []repo.SlotSemanal{slot(time.Monday, 9*time.Hour)})
	if err != nil {
		t.Fatalf("agregar slots: %v", err)
	}
	if cupo.Minutos != repo.CupoSemanalMinimo || len(creados) != 1 || creados[0].ID == 0 {
		t.Fatalf("cupo o slots creados inesperados: %+v %+v", cupo, creados)
	}
	cupo, existentes, err := repositorio.ObtenerDisponibilidad(ctx, tutor)
	if err != nil {
		t.Fatalf("obtener disponibilidad: %v", err)
	}
	if cupo.Minutos != repo.CupoSemanalMinimo || len(existentes) != 1 || existentes[0].DiaSemana != time.Monday {
		t.Fatalf("disponibilidad inesperada: %+v %+v", cupo, existentes)
	}
	if _, _, err := repositorio.AgregarSlots(ctx, tutor, []repo.SlotSemanal{slot(time.Monday, 9*time.Hour)}); !errors.Is(err, repo.ErrSolapamiento) {
		t.Fatalf("se esperaba ErrSolapamiento, se obtuvo %v", err)
	}
	if _, _, err := repositorio.AgregarSlots(ctx, tutor, []repo.SlotSemanal{
		slot(time.Monday, 10*time.Hour), slot(time.Monday, 11*time.Hour),
	}); err != nil {
		t.Fatalf("completar cupo: %v", err)
	}
	if _, _, err := repositorio.AgregarSlots(ctx, tutor, []repo.SlotSemanal{slot(time.Monday, 12*time.Hour)}); !errors.Is(err, repo.ErrCapacidadSemanal) {
		t.Fatalf("se esperaba ErrCapacidadSemanal, se obtuvo %v", err)
	}
}
