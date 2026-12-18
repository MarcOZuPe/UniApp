package reserva

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"uniapp/migrations"
)

func baseReservaIntegracion(t *testing.T) *sql.DB {
	t.Helper()
	conexion := os.Getenv("TEST_DATABASE_URL")
	if conexion == "" {
		t.Skip("TEST_DATABASE_URL no definida")
	}
	administrador, err := sql.Open("postgres", conexion)
	if err != nil {
		t.Fatal(err)
	}
	nombre := fmt.Sprintf("uniapp_reserva_integracion_%d", time.Now().UnixNano())
	if _, err := administrador.Exec("CREATE DATABASE " + nombre); err != nil {
		t.Fatalf("crear base de prueba: %v", err)
	}
	t.Cleanup(func() {
		_, _ = administrador.Exec("DROP DATABASE IF EXISTS " + nombre)
		_ = administrador.Close()
	})
	destino, err := url.Parse(conexion)
	if err != nil {
		t.Fatal(err)
	}
	destino.Path = "/" + nombre
	baseDatos, err := migrations.Abrir(destino.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = baseDatos.Close() })
	if err := migrations.Migrar(context.Background(), baseDatos, migrations.FS); err != nil {
		t.Fatalf("migraciones: %v", err)
	}
	return baseDatos
}

// proximoMartesALasDiez devuelve un martes a las 10:00 de Lima dentro del horizonte.
// Evita que la prueba caiga en domingo y que inicio+2h cambie de semana, que es
// justo lo que mide la cuota por curso.
func proximoMartesALasDiez(ahora time.Time) time.Time {
	lima := time.FixedZone("America/Lima", -5*60*60)
	dia := ahora.Add(72 * time.Hour).In(lima)
	for dia.Weekday() != time.Tuesday {
		dia = dia.Add(24 * time.Hour)
	}
	return time.Date(dia.Year(), dia.Month(), dia.Day(), 10, 0, 0, 0, lima).UTC()
}

func TestReservarTransaccionalIntegracion(t *testing.T) {
	baseDatos := baseReservaIntegracion(t)
	ctx := context.Background()
	var escolarID string
	if err := baseDatos.QueryRowContext(ctx,
		`INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
		 VALUES ('escolar.reserva@example.test', 'Escolar Reserva', 'hash', 1)
		 RETURNING id`).Scan(&escolarID); err != nil {
		t.Fatalf("crear escolar: %v", err)
	}
	ahora := time.Now().UTC()
	inicio := proximoMartesALasDiez(ahora)
	nueva := func(slot, clave, curso string, hora time.Time) *Reserva {
		return &Reserva{
			EscolarID: escolarID, TutorID: "tutor-1", TutorNombre: "Tutor Prueba",
			SlotID: slot, Curso: curso, Grado: "5to de secundaria",
			Inicio: hora, Fin: hora.Add(time.Hour),
			Tema: "Ecuaciones lineales", Objetivo: "Resolver ejercicios de ecuaciones lineales",
			Estado: EstadoConfirmada, ClaveIdempotencia: clave, CreadaEn: ahora,
		}
	}
	repositorio := RepositorioPostgres{DB: baseDatos, AnticipacionRecordatorio: time.Hour}
	limites := Limites{MaxFuturas: 2, MaxPorCursoSemana: 1}

	guardada, creada, err := repositorio.ReservarTransaccional(ctx, nueva("slot-1", "clave-1", "Álgebra", inicio), limites)
	if err != nil || !creada || guardada.ID == "" {
		t.Fatalf("reserva nueva inesperada: %+v creada=%v err=%v", guardada, creada, err)
	}
	var notificaciones int
	if err := baseDatos.QueryRowContext(ctx, `SELECT count(*) FROM sesion_outbox WHERE reserva_id = $1`, guardada.ID).Scan(&notificaciones); err != nil || notificaciones != 8 {
		t.Fatalf("notificaciones esperadas 8: %d %v", notificaciones, err)
	}
	idempotente, creada, err := repositorio.ReservarTransaccional(ctx, nueva("slot-1", "clave-1", "Álgebra", inicio), limites)
	if err != nil || creada || idempotente.ID != guardada.ID {
		t.Fatalf("idempotencia inesperada: %+v creada=%v err=%v", idempotente, creada, err)
	}
	if _, _, err := repositorio.ReservarTransaccional(ctx, nueva("slot-1", "clave-2", "Álgebra", inicio), limites); !errors.Is(err, ErrSlotOcupado) {
		t.Fatalf("se esperaba ErrSlotOcupado, se obtuvo %v", err)
	}
	if _, _, err := repositorio.ReservarTransaccional(ctx, nueva("slot-2", "clave-3", "Álgebra", inicio.Add(2*time.Hour)), limites); !errors.Is(err, ErrCuotaCursoSemana) {
		t.Fatalf("se esperaba ErrCuotaCursoSemana, se obtuvo %v", err)
	}
	if _, _, err := repositorio.ReservarTransaccional(ctx, nueva("slot-3", "clave-4", "Física", inicio.Add(4*time.Hour)), Limites{MaxFuturas: 1, MaxPorCursoSemana: 2}); !errors.Is(err, ErrCuotaEscolar) {
		t.Fatalf("se esperaba ErrCuotaEscolar, se obtuvo %v", err)
	}
}

func TestReservaSinIdempotenciaYConsultasDeAdjuntos(t *testing.T) {
	baseDatos := baseReservaIntegracion(t)
	ctx := context.Background()
	var escolarID string
	if err := baseDatos.QueryRowContext(ctx,
		`INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
		 VALUES ('escolar.adjuntos@example.test', 'Escolar Adjuntos', 'hash', 1)
		 RETURNING id`).Scan(&escolarID); err != nil {
		t.Fatalf("crear escolar: %v", err)
	}
	ahora := time.Now().UTC()
	inicio := ahora.Add(72 * time.Hour)
	reserva := &Reserva{
		EscolarID: escolarID, TutorID: "tutor-1", TutorNombre: "Tutor Prueba",
		SlotID: "slot-sin-clave", Curso: "Álgebra", Grado: "5to de secundaria",
		Inicio: inicio, Fin: inicio.Add(time.Hour),
		Tema: "Ecuaciones lineales", Objetivo: "Resolver ejercicios de ecuaciones lineales",
		Estado: EstadoConfirmada, CreadaEn: ahora,
	}
	repositorio := RepositorioPostgres{DB: baseDatos}
	guardada, creada, err := repositorio.ReservarTransaccional(ctx, reserva, Limites{MaxFuturas: 2, MaxPorCursoSemana: 1})
	if err != nil || !creada || guardada.ID == "" {
		t.Fatalf("reserva sin idempotencia inesperada: %+v creada=%v err=%v", guardada, creada, err)
	}
	if porEscolar, err := repositorio.PorEscolar(ctx, escolarID); err != nil || len(porEscolar) != 1 {
		t.Fatalf("PorEscolar inesperado: %v %v", porEscolar, err)
	}
	if porTutor, err := repositorio.PorTutor(ctx, "tutor-1"); err != nil || len(porTutor) != 1 {
		t.Fatalf("PorTutor inesperado: %v %v", porTutor, err)
	}
	adjunto := &Adjunto{
		Nombre: "a.pdf", Tipo: "application/pdf", TamanoBytes: 3,
		Estado: "en_cuarentena", Huella: "huella-1", ClaveAlmacenamiento: "clave-1", CreadoEn: ahora,
	}
	guardado, err := repositorio.AgregarAdjuntoConLimite(ctx, guardada.ID, adjunto, 5)
	if err != nil || guardado.ID == "" {
		t.Fatalf("AgregarAdjuntoConLimite: %+v %v", guardado, err)
	}
	if _, err := repositorio.AdjuntoPorID(ctx, guardada.ID, guardado.ID); err != nil {
		t.Fatalf("AdjuntoPorID: %v", err)
	}
	if adjuntos, err := repositorio.AdjuntosDe(ctx, guardada.ID); err != nil || len(adjuntos) != 1 {
		t.Fatalf("AdjuntosDe: %v %v", adjuntos, err)
	}
}

func TestReservaCancelacionReprogramacionYAdjuntosPostgres(t *testing.T) {
	baseDatos := baseReservaIntegracion(t)
	ctx := context.Background()
	var escolarID string
	if err := baseDatos.QueryRowContext(ctx, `INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
		VALUES ('escolar.operaciones@example.test', 'Escolar Operaciones', 'hash', 1) RETURNING id`).Scan(&escolarID); err != nil {
		t.Fatal(err)
	}
	ahora := time.Now().UTC()
	repositorio := RepositorioPostgres{DB: baseDatos}
	nueva := func(slot, clave, curso string, hora time.Time) *Reserva {
		return &Reserva{
			EscolarID: escolarID, TutorID: "tutor-1", TutorNombre: "Tutor",
			SlotID: slot, Curso: curso, Grado: "5to",
			Inicio: hora, Fin: hora.Add(time.Hour),
			Tema: "Ecuaciones lineales", Objetivo: "Resolver ejercicios de ecuaciones lineales",
			Estado: EstadoConfirmada, ClaveIdempotencia: clave, CreadaEn: ahora,
		}
	}
	primera, _, err := repositorio.ReservarTransaccional(ctx, nueva("slot-op-1", "clave-op-1", "Álgebra", ahora.Add(96*time.Hour)), Limites{MaxFuturas: 3, MaxPorCursoSemana: 3})
	if err != nil {
		t.Fatal(err)
	}
	if tomado, err := repositorio.SlotTomado(ctx, "slot-op-1"); err != nil || !tomado {
		t.Fatalf("SlotTomado: %v %v", tomado, err)
	}
	if ocupados, err := repositorio.SlotsTomados(ctx, nil); err != nil || len(ocupados) != 0 {
		t.Fatalf("SlotsTomados vacío: %v %v", ocupados, err)
	}
	if ocupados, err := repositorio.SlotsTomados(ctx, []string{"slot-op-1", "slot-otro"}); err != nil || !ocupados["slot-op-1"] || ocupados["slot-otro"] {
		t.Fatalf("SlotsTomados: %v %v", ocupados, err)
	}
	if total, err := repositorio.ContarAdjuntos(ctx, primera.ID); err != nil || total != 0 {
		t.Fatalf("ContarAdjuntos inicial: %d %v", total, err)
	}
	adjunto := &Adjunto{
		Nombre: "a.pdf", Tipo: "application/pdf", TamanoBytes: 3, Estado: "en_cuarentena",
		Huella: "huella-a", ClaveAlmacenamiento: "clave-adjunto-1", CreadoEn: ahora,
	}
	guardado, err := repositorio.AgregarAdjunto(ctx, primera.ID, adjunto)
	if err != nil || guardado.ID == "" {
		t.Fatalf("AgregarAdjunto: %+v %v", guardado, err)
	}
	if duplicado, err := repositorio.AgregarAdjuntoConLimite(ctx, primera.ID, adjunto, 5); err != nil || duplicado.ID != guardado.ID {
		t.Fatalf("adjunto duplicado: %+v %v", duplicado, err)
	}
	if _, err := repositorio.AgregarAdjuntoConLimite(ctx, primera.ID, &Adjunto{
		Nombre: "b.pdf", Tipo: "application/pdf", TamanoBytes: 3, Estado: "en_cuarentena",
		Huella: "huella-b", ClaveAlmacenamiento: "clave-adjunto-2", CreadoEn: ahora,
	}, 1); !errors.Is(err, ErrAdjuntosLlenos) {
		t.Fatalf("límite de adjuntos: %v", err)
	}
	if _, err := repositorio.AgregarAdjuntoConLimite(ctx, "00000000-0000-4000-8000-000000000000", adjunto, 5); !errors.Is(err, ErrReservaNoEncontrada) {
		t.Fatalf("reserva inexistente para adjunto: %v", err)
	}
	if err := repositorio.ActualizarAdjunto(ctx, guardado.ID, "validado", "ok"); err != nil {
		t.Fatalf("ActualizarAdjunto: %v", err)
	}
	actualizado, err := repositorio.AdjuntoPorID(ctx, primera.ID, guardado.ID)
	if err != nil || actualizado.Estado != "validado" {
		t.Fatalf("AdjuntoPorID: %+v %v", actualizado, err)
	}
	if err := repositorio.ActualizarAdjunto(ctx, "00000000-0000-4000-8000-000000000000", "validado", ""); !errors.Is(err, ErrAdjuntoNoEncontrado) {
		t.Fatalf("ActualizarAdjunto inexistente: %v", err)
	}
	if _, err := repositorio.AdjuntoPorID(ctx, primera.ID, "00000000-0000-4000-8000-000000000000"); !errors.Is(err, ErrAdjuntoNoEncontrado) {
		t.Fatalf("AdjuntoPorID inexistente: %v", err)
	}

	cancelada, err := repositorio.CancelarTransaccional(ctx, primera.ID, escolarID, "Motivo de prueba", ahora)
	if err != nil || cancelada.Estado != EstadoCancelada {
		t.Fatalf("CancelarTransaccional: %+v %v", cancelada, err)
	}
	if _, err := repositorio.CancelarTransaccional(ctx, primera.ID, escolarID, "de nuevo", ahora); !errors.Is(err, ErrReservaNoCancelable) {
		t.Fatalf("cancelar dos veces: %v", err)
	}
	if _, err := repositorio.CancelarTransaccional(ctx, "00000000-0000-4000-8000-000000000000", escolarID, "x", ahora); !errors.Is(err, ErrReservaNoEncontrada) {
		t.Fatalf("cancelar inexistente: %v", err)
	}
	if historial, err := repositorio.HistorialDe(ctx, primera.ID); err != nil || len(historial) != 1 {
		t.Fatalf("historial cancelación: %+v %v", historial, err)
	}

	segunda, _, err := repositorio.ReservarTransaccional(ctx, nueva("slot-op-2", "clave-op-2", "Física", ahora.Add(120*time.Hour)), Limites{MaxFuturas: 3, MaxPorCursoSemana: 3})
	if err != nil {
		t.Fatal(err)
	}
	tercera, _, err := repositorio.ReservarTransaccional(ctx, nueva("slot-op-3", "clave-op-3", "Química", ahora.Add(144*time.Hour)), Limites{MaxFuturas: 3, MaxPorCursoSemana: 3})
	if err != nil {
		t.Fatal(err)
	}
	slotNuevo := Slot{ID: "slot-op-4", TutorID: "tutor-1", TutorNombre: "Tutor", Curso: "Física", Inicio: ahora.Add(168 * time.Hour), Fin: ahora.Add(169 * time.Hour)}
	reprogramada, err := repositorio.ReprogramarTransaccional(ctx, segunda.ID, slotNuevo, escolarID, "Cambio de horario", ahora)
	if err != nil || reprogramada.SlotID != "slot-op-4" {
		t.Fatalf("ReprogramarTransaccional: %+v %v", reprogramada, err)
	}
	if historial, err := repositorio.HistorialDe(ctx, segunda.ID); err != nil || len(historial) != 1 {
		t.Fatalf("historial reprogramación: %+v %v", historial, err)
	}
	if _, err := repositorio.ReprogramarTransaccional(ctx, segunda.ID, Slot{
		ID: tercera.SlotID, TutorID: "tutor-1", TutorNombre: "Tutor", Curso: "Química",
		Inicio: ahora.Add(192 * time.Hour), Fin: ahora.Add(193 * time.Hour),
	}, escolarID, "ocupado", ahora); !errors.Is(err, ErrSlotOcupado) {
		t.Fatalf("reprogramar a slot ocupado: %v", err)
	}
	if _, err := repositorio.ReprogramarTransaccional(ctx, "00000000-0000-4000-8000-000000000000", slotNuevo, escolarID, "x", ahora); !errors.Is(err, ErrReservaNoEncontrada) {
		t.Fatalf("reprogramar inexistente: %v", err)
	}
}

// Con una sola conexión en el pool, PorEscolar debe terminar: antes retenía la conexión del
// cursor mientras pedía otra para los adjuntos y se quedaba esperando para siempre.
func TestPorEscolarNoRetieneDosConexiones(t *testing.T) {
	baseDatos := baseReservaIntegracion(t)
	ctx := context.Background()
	var escolarID string
	if err := baseDatos.QueryRowContext(ctx,
		`INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
		 VALUES ('escolar.pool@example.test', 'Escolar Pool', 'hash', 1)
		 RETURNING id`).Scan(&escolarID); err != nil {
		t.Fatalf("crear escolar: %v", err)
	}
	ahora := time.Now().UTC()
	repositorio := RepositorioPostgres{DB: baseDatos, AnticipacionRecordatorio: time.Hour}
	limites := Limites{MaxFuturas: 5, MaxPorCursoSemana: 5}
	for i, curso := range []string{"Álgebra", "Física"} {
		inicio := ahora.Add(time.Duration(72+24*i) * time.Hour)
		reserva := &Reserva{
			EscolarID: escolarID, TutorID: "tutor-1", TutorNombre: "Tutor Prueba",
			SlotID: fmt.Sprintf("slot-pool-%d", i), Curso: curso, Grado: "5to de secundaria",
			Inicio: inicio, Fin: inicio.Add(time.Hour),
			Tema: "Repaso general", Objetivo: "Resolver ejercicios del tema",
			Estado: EstadoConfirmada, ClaveIdempotencia: fmt.Sprintf("clave-pool-%d", i), CreadaEn: ahora,
		}
		if _, _, err := repositorio.ReservarTransaccional(ctx, reserva, limites); err != nil {
			t.Fatalf("reservar %d: %v", i, err)
		}
	}

	baseDatos.SetMaxOpenConns(1)
	conLimite, cancelar := context.WithTimeout(ctx, 5*time.Second)
	defer cancelar()
	reservas, err := repositorio.PorEscolar(conLimite, escolarID)
	if err != nil {
		t.Fatalf("PorEscolar con una conexión: %v", err)
	}
	if len(reservas) != 2 {
		t.Fatalf("reservas esperadas 2: %d", len(reservas))
	}
}
