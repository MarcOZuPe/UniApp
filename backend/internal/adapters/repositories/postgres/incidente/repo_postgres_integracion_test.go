package incidente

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

func baseIncidentePrueba(t *testing.T) *sql.DB {
	t.Helper()
	conexion := os.Getenv("TEST_DATABASE_URL")
	if conexion == "" {
		t.Skip("TEST_DATABASE_URL no definida")
	}
	administrador, err := sql.Open("postgres", conexion)
	if err != nil {
		t.Fatal(err)
	}
	nombre := fmt.Sprintf("uniapp_incidente_%d", time.Now().UnixNano())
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
	db, err := migrations.Abrir(destino.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := migrations.Migrar(context.Background(), db, migrations.FS); err != nil {
		t.Fatalf("migraciones: %v", err)
	}
	return db
}

func usuarioIncidente(t *testing.T, db *sql.DB, email string, rol int) string {
	t.Helper()
	var id string
	if err := db.QueryRow(`INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
		VALUES ($1, 'Usuario Prueba', 'hash', $2) RETURNING id`, email, rol).Scan(&id); err != nil {
		t.Fatalf("crear usuario %s: %v", email, err)
	}
	return id
}

func TestRepositorioIncidentePostgres(t *testing.T) {
	db := baseIncidentePrueba(t)
	ctx := context.Background()
	escolarID := usuarioIncidente(t, db, "escolar.incidente@example.test", 1)
	apoderadoID := usuarioIncidente(t, db, "apoderado.incidente@example.test", 2)
	tutorID := usuarioIncidente(t, db, "tutor.incidente@example.test", 3)
	revisorID := usuarioIncidente(t, db, "coordinador.incidente@example.test", 4)
	ahora := time.Now().UTC()
	inicio := ahora.Add(-3 * time.Hour)
	fin := inicio.Add(time.Hour)

	var reservaID string
	if err := db.QueryRowContext(ctx, `INSERT INTO reservas
		(escolar_id, tutor_id, tutor_nombre, slot_id, curso, grado, inicio, fin, tema, objetivo, creada_en)
		VALUES ($1, $2, 'Tutor Prueba', 'slot-incidente', 'Álgebra', '5to', $3, $4,
		        'Ecuaciones lineales', 'Resolver ejercicios de ecuaciones lineales', $3)
		RETURNING id`, escolarID, tutorID, inicio, fin).Scan(&reservaID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO vinculaciones_apoderado
		(apoderado_id, escolar_id, estado, expira_en, aceptada_en)
		VALUES ($1, $2, 'aceptada', $3, $4)`, apoderadoID, escolarID, ahora.Add(24*time.Hour), ahora); err != nil {
		t.Fatal(err)
	}
	sesionID := "sesion-incidente-prueba"
	if _, err := db.ExecContext(ctx, `INSERT INTO sesion_sesiones
		(id, reserva_id, tutor_id, escolar_id, inicio, fin)
		VALUES ($1, $2, $3, $4, $5, $6)`, sesionID, reservaID, tutorID, escolarID, inicio, fin); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO sesion_asistencias
		(sesion_id, usuario_id, rol, declarada_en)
		VALUES ($1, $2, 'escolar', $3)`, sesionID, escolarID, inicio); err != nil {
		t.Fatal(err)
	}

	repositorio := RepositorioPostgres{DB: db}
	tutorias, err := repositorio.TutoriasDeEscolares(ctx, []string{escolarID}, ahora)
	if err != nil || len(tutorias) != 1 || !tutorias[0].Asistio || tutorias[0].TutorFacultadID != "1" {
		t.Fatalf("tutorías inesperadas: %+v err=%v", tutorias, err)
	}
	if porEscolar, err := repositorio.TutoriasDeEscolar(ctx, escolarID, ahora); err != nil || len(porEscolar) != 1 {
		t.Fatalf("tutorías por escolar: %+v err=%v", porEscolar, err)
	}
	tutoria, err := repositorio.TutoriaDeEscolar(ctx, escolarID, reservaID, ahora)
	if err != nil || tutoria.ReservaID != reservaID || !tutoria.Asistio {
		t.Fatalf("tutoría inesperada: %+v err=%v", tutoria, err)
	}
	if _, err := repositorio.TutoriaDeEscolar(ctx, escolarID, "00000000-0000-4000-8000-000000000000", ahora); !errors.Is(err, ErrTutoriaNoEncontrada) {
		t.Fatalf("tutoría inexistente: %v", err)
	}
	escolares, err := repositorio.EscolaresDeApoderado(ctx, apoderadoID)
	if err != nil || len(escolares) != 1 || escolares[0].ID != escolarID {
		t.Fatalf("escolares del apoderado: %+v err=%v", escolares, err)
	}
	if vinculado, err := repositorio.EsApoderadoDe(ctx, apoderadoID, escolarID); err != nil || !vinculado {
		t.Fatalf("es apoderado: %v %v", vinculado, err)
	}

	incidente := &Incidente{
		EscolarID: escolarID, ReportadoPor: escolarID, TutorID: tutorID, TutorNombre: "Tutor Prueba",
		FacultadID: "1", ReservaID: reservaID, Curso: "Álgebra", Inicio: inicio,
		Tipo: TipoTratoInadecuado, Descripcion: "Descripción válida del incidente", CreadoEn: ahora,
		Evidencias: []Evidencia{{
			Nombre: "a.pdf", Tipo: "application/pdf", TamanoBytes: 10,
			ClaveAlmacenamiento: "cccccccccccccccccccccccccccccccc", CreadoEn: ahora,
		}},
	}
	if _, err := repositorio.Crear(ctx, nil); !errors.Is(err, ErrIncidenteInvalido) {
		t.Fatalf("crear nil: %v", err)
	}
	creado, err := repositorio.Crear(ctx, incidente)
	if err != nil || creado.ID == "" || len(creado.Evidencias) != 1 || creado.Evidencias[0].ID == "" {
		t.Fatalf("crear incidente: %+v err=%v", creado, err)
	}
	cargado, err := repositorio.PorID(ctx, creado.ID)
	if err != nil || len(cargado.Evidencias) != 1 || cargado.Tipo != TipoTratoInadecuado {
		t.Fatalf("cargar incidente: %+v err=%v", cargado, err)
	}
	evidencia, err := repositorio.EvidenciaDe(ctx, creado.ID, creado.Evidencias[0].ID)
	if err != nil || evidencia.Nombre != "a.pdf" {
		t.Fatalf("evidencia: %+v err=%v", evidencia, err)
	}
	if _, err := repositorio.EvidenciaDe(ctx, creado.ID, "00000000-0000-4000-8000-000000000000"); !errors.Is(err, ErrEvidenciaNoEncontrada) {
		t.Fatalf("evidencia inexistente: %v", err)
	}
	filtros := []Filtro{
		{Todos: true},
		{EscolarID: escolarID},
		{EscolaresID: []string{escolarID}},
		{FacultadID: "1"},
	}
	for _, filtro := range filtros {
		listado, err := repositorio.Listar(ctx, filtro)
		if err != nil || len(listado) != 1 || len(listado[0].Evidencias) != 1 {
			t.Fatalf("listar %+v: %+v err=%v", filtro, listado, err)
		}
	}
	if listado, err := repositorio.Listar(ctx, Filtro{}); err != nil || len(listado) != 0 {
		t.Fatalf("filtro vacío: %+v err=%v", listado, err)
	}
	revisado, err := repositorio.Revisar(ctx, creado.ID, revisorID, ResultadoProcede, "Comentario válido", ahora.Add(time.Hour))
	if err != nil || revisado.Estado != EstadoRevisado || revisado.Resultado != ResultadoProcede {
		t.Fatalf("revisar: %+v err=%v", revisado, err)
	}
	if _, err := repositorio.Revisar(ctx, creado.ID, revisorID, ResultadoProcede, "Comentario válido", ahora.Add(2*time.Hour)); !errors.Is(err, ErrYaRevisado) {
		t.Fatalf("revisar dos veces: %v", err)
	}
	if _, err := repositorio.Revisar(ctx, "00000000-0000-4000-8000-000000000000", revisorID, ResultadoProcede, "Comentario", ahora); !errors.Is(err, ErrIncidenteNoEncontrado) {
		t.Fatalf("revisar inexistente: %v", err)
	}
}
