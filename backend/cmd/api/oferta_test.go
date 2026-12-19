package main

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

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
	sinBase := ofertaConTutorReal(nil, config.Config{SembrarSintetico: true})
	slots, err = sinBase.Slots(context.Background())
	if err != nil || len(slots) != 0 {
		t.Fatalf("sin base de datos no deben exponerse horarios: %v %v", slots, err)
	}
}

func TestExpandirFranjasGeneraOcurrenciasSemanalesEnLima(t *testing.T) {
	// Miércoles 10:00 en Lima (15:00 UTC).
	ahora := time.Date(2026, 12, 16, 15, 0, 0, 0, time.UTC)
	franjas := []franjaOferta{{
		ID: 7, TutorID: "tutor-1", TutorNombre: "Tutor Uno", Curso: "Matemática básica",
		DiaSemana: time.Monday, Inicio: 9 * time.Hour, Fin: 10 * time.Hour,
	}}
	slots := expandirFranjas(franjas, ahora)
	if len(slots) != 4 {
		t.Fatalf("se esperaban 4 lunes en el horizonte, se obtuvieron %d: %+v", len(slots), slots)
	}
	if slots[0].ID != "7@2026-12-21T14:00:00Z" || slots[0].TutorID != "tutor-1" ||
		slots[0].TutorNombre != "Tutor Uno" || slots[0].Curso != "Matemática básica" {
		t.Fatalf("primera ocurrencia inesperada: %+v", slots[0])
	}
	if !slots[0].Inicio.Before(slots[1].Inicio) {
		t.Fatalf("las ocurrencias deben quedar ordenadas: %+v", slots)
	}

	// Lunes 10:30 en Lima: la ocurrencia de las 09:00 ya terminó y se omite.
	ahoraTarde := time.Date(2026, 12, 21, 15, 30, 0, 0, time.UTC)
	tarde := expandirFranjas(franjas, ahoraTarde)
	if len(tarde) == 0 || tarde[0].Inicio.Before(ahoraTarde) {
		t.Fatalf("no deben incluirse ocurrencias terminadas: %+v", tarde)
	}
}

func TestOfertaPublicadaPostgresFiltraCursoAprobadoVigente(t *testing.T) {
	conexion := os.Getenv("TEST_DATABASE_URL")
	if conexion == "" {
		t.Skip("TEST_DATABASE_URL no definida")
	}
	db := prepararBaseDatosPrueba(t, conexion)
	ctx := context.Background()
	var tutorID string
	if err := db.QueryRowContext(ctx, `INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
		VALUES ('tutor.oferta@example.test', 'Tutor Oferta', 'hash', 3) RETURNING id`).Scan(&tutorID); err != nil {
		t.Fatal(err)
	}
	var importacionID, aprobadoID, pendienteID int64
	if err := db.QueryRowContext(ctx,
		`INSERT INTO catalogo_importaciones (fuente) VALUES ('prueba oferta') RETURNING id`).Scan(&importacionID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `INSERT INTO catalogo_cursos
		(importacion_id, nombre, grado, estado, revisado_por, revisado_en)
		VALUES ($1, 'Matemática básica', '1ro', 'aprobado', $2, now()) RETURNING id`,
		importacionID, tutorID).Scan(&aprobadoID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `INSERT INTO catalogo_cursos
		(importacion_id, nombre, grado) VALUES ($1, 'Curso pendiente', '2do') RETURNING id`,
		importacionID).Scan(&pendienteID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO slots
		(tutor_id, curso_id, dia_semana, inicio_minuto, fin_minuto)
		VALUES ($1, $2, 1, 540, 600), ($1, $3, 2, 540, 600)`,
		tutorID, aprobadoID, pendienteID); err != nil {
		t.Fatal(err)
	}

	oferta := nuevaOfertaPublicada(db)
	oferta.ahora = func() time.Time { return time.Date(2026, 12, 16, 15, 0, 0, 0, time.UTC) }
	slots, err := oferta.Slots(ctx)
	if err != nil {
		t.Fatalf("slots oferta: %v", err)
	}
	if len(slots) == 0 {
		t.Fatal("la oferta publicada debe tener ocurrencias")
	}
	for _, slot := range slots {
		if slot.Curso != "Matemática básica" || slot.TutorID != tutorID || slot.TutorNombre != "Tutor Oferta" {
			t.Fatalf("ocurrencia con datos inesperados: %+v", slot)
		}
	}
	encontrado, err := oferta.SlotPorID(ctx, slots[0].ID)
	if err != nil || encontrado.ID != slots[0].ID || encontrado.Curso != slots[0].Curso {
		t.Fatalf("SlotPorID inesperado: %+v %v", encontrado, err)
	}
	if _, err := oferta.SlotPorID(ctx, "inexistente"); !errors.Is(err, modeloReserva.ErrSlotInexistente) {
		t.Fatalf("se esperaba ErrSlotInexistente, se obtuvo %v", err)
	}
}
