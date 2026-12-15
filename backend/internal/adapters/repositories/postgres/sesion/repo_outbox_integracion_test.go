package sesion

import (
	"context"
	"testing"
	"time"
)

func TestRepositorioOutboxPostgres(t *testing.T) {
	db := baseAisladaMinutos(t)
	ctx := context.Background()
	ahora := time.Now().UTC()
	var escolarID string
	if err := db.QueryRowContext(ctx, `INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
		VALUES ('escolar.outbox@example.test', 'Escolar Outbox', 'hash', 1) RETURNING id`).Scan(&escolarID); err != nil {
		t.Fatal(err)
	}
	escolarID = escolarID
	// crear reserva con UUID y usuario de prueba
	if _, err := db.ExecContext(ctx, `INSERT INTO reservas
		(escolar_id, tutor_id, tutor_nombre, slot_id, curso, grado, inicio, fin, tema, objetivo, creada_en)
		VALUES ($1, 'tutor-1', 'Tutor', 'slot-outbox', 'Álgebra', '5to', $2, $3,
		        'Ecuaciones lineales', 'Resolver ejercicios de ecuaciones lineales', $4)`,
		escolarID, ahora.Add(time.Hour), ahora.Add(2*time.Hour), ahora); err != nil {
		t.Fatal(err)
	}
	var reservaID string
	if err := db.QueryRowContext(ctx, `SELECT id FROM reservas WHERE slot_id='slot-outbox'`).Scan(&reservaID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO sesion_outbox
		(reserva_id, destinatario_id, tipo, canal, asunto, cuerpo, disponible_en)
		VALUES ($1, $2, 'confirmacion', 'interno', 'Asunto', 'Cuerpo', $3)`, reservaID, escolarID, ahora.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO sesion_outbox
		(reserva_id, destinatario_id, tipo, canal, asunto, cuerpo, disponible_en)
		VALUES ($1, $2, 'recordatorio', 'correo', 'Recordatorio', 'Cuerpo', $3)`, reservaID, escolarID, ahora.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	repositorio := RepositorioOutboxPostgres{DB: db}
	entrega, err := repositorio.Reclamar(ctx, ahora)
	if err != nil || entrega == nil || entrega.ReservaID != reservaID || entrega.Canal != "interno" {
		t.Fatalf("Reclamar: %+v %v", entrega, err)
	}
	if err := repositorio.Resolver(ctx, *entrega, ahora, ""); err != nil {
		t.Fatalf("Resolver entregado: %v", err)
	}
	if err := repositorio.Resolver(ctx, *entrega, ahora.Add(time.Minute), ""); err != ErrReclamoVencido {
		t.Fatalf("Resolver reclamo vencido: %v", err)
	}
	notificaciones, err := repositorio.NotificacionesDe(ctx, escolarID)
	if err != nil || len(notificaciones) != 1 || notificaciones[0].Asunto != "Asunto" {
		t.Fatalf("NotificacionesDe: %+v %v", notificaciones, err)
	}
	if correo, err := repositorio.CorreoDe(ctx, escolarID); err != nil || correo != "escolar.outbox@example.test" {
		t.Fatalf("CorreoDe: %q %v", correo, err)
	}
	segunda, err := repositorio.Reclamar(ctx, ahora)
	if err != nil || segunda == nil || segunda.Canal != "correo" {
		t.Fatalf("segundo Reclamar: %+v %v", segunda, err)
	}
	if err := repositorio.Resolver(ctx, *segunda, ahora, "smtp caido"); err != nil {
		t.Fatalf("Resolver pendiente: %v", err)
	}
	if vacia, err := repositorio.Reclamar(ctx, ahora); err != nil || vacia != nil {
		t.Fatalf("Reclamar sin pendientes: %+v %v", vacia, err)
	}
}
