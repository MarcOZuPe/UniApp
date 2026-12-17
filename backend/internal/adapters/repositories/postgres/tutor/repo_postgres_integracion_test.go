package tutor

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

func baseTutorPrueba(t *testing.T) *sql.DB {
	t.Helper()
	conexion := os.Getenv("TEST_DATABASE_URL")
	if conexion == "" {
		t.Skip("TEST_DATABASE_URL no definida")
	}
	administrador, err := sql.Open("postgres", conexion)
	if err != nil {
		t.Fatal(err)
	}
	nombre := fmt.Sprintf("uniapp_tutor_%d", time.Now().UnixNano())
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

func TestRepositorioTutorPostgres(t *testing.T) {
	db := baseTutorPrueba(t)
	ctx := context.Background()
	var tutorID, revisorID string
	if err := db.QueryRowContext(ctx, `INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
		VALUES ('tutor.expediente@example.test', 'Tutor Uno', 'hash', 3) RETURNING id`).Scan(&tutorID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
		VALUES ('coordinador.expediente@example.test', 'Coordinador', 'hash', 4) RETURNING id`).Scan(&revisorID); err != nil {
		t.Fatal(err)
	}
	repositorio := RepositorioPostgres{DB: db}
	ahora := time.Now().UTC()
	expediente := &Expediente{
		TutorID: tutorID, Presentacion: "Presentación", Cursos: "Álgebra",
		Experiencia: "Experiencia docente", Estado: EstadoPendiente, PresentadoEn: ahora,
		Documentos: []Documento{{
			ID: "11111111-1111-4111-8111-111111111111", Nombre: "carta.pdf",
			Tipo: "application/pdf", Tamano: 10,
		}},
	}
	if _, err := repositorio.GuardarYReemplazar(ctx, expediente); err != nil {
		t.Fatalf("guardar expediente: %v", err)
	}
	cargado, err := repositorio.PorTutor(ctx, tutorID)
	if err != nil || len(cargado.Documentos) != 1 || cargado.FacultadID != "1" {
		t.Fatalf("expediente cargado inesperado: %+v err=%v", cargado, err)
	}
	documento, dueno, err := repositorio.Documento(ctx, expediente.Documentos[0].ID)
	if err != nil || dueno != tutorID || documento.Nombre != "carta.pdf" {
		t.Fatalf("documento inesperado: %+v %q err=%v", documento, dueno, err)
	}
	if _, _, err := repositorio.Documento(ctx, "22222222-2222-4222-8222-222222222222"); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("documento inexistente: %v", err)
	}
	pendientes, err := repositorio.Pendientes(ctx, "1")
	if err != nil || len(pendientes) != 1 {
		t.Fatalf("pendientes inesperados: %+v err=%v", pendientes, err)
	}
	if otros, err := repositorio.Pendientes(ctx, "2"); err != nil || len(otros) != 0 {
		t.Fatalf("pendientes de otra facultad: %+v err=%v", otros, err)
	}
	vence := ahora.AddDate(0, 1, 0)
	if err := cargado.Revisar(EstadoAprobado, revisorID, "", vence, ahora.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := repositorio.Revisar(ctx, cargado); err != nil {
		t.Fatalf("revisar: %v", err)
	}
	if err := repositorio.Revisar(ctx, cargado); !errors.Is(err, ErrEstadoInvalido) {
		t.Fatalf("revisar dos veces: %v", err)
	}
	aprobados, err := repositorio.Aprobados(ctx, "1")
	if err != nil || len(aprobados) != 1 {
		t.Fatalf("aprobados inesperados: %+v err=%v", aprobados, err)
	}
	perfiles, err := repositorio.PerfilesPublicos(ctx, ahora.Add(2*time.Hour))
	if err != nil || len(perfiles) != 1 || perfiles[0].TutorID != tutorID {
		t.Fatalf("perfiles inesperados: %+v err=%v", perfiles, err)
	}
	segundo := &Expediente{
		TutorID: tutorID, Presentacion: "Otra", Cursos: "Física",
		Experiencia: "Experiencia", Estado: EstadoPendiente, PresentadoEn: ahora.Add(2 * time.Hour),
		Documentos: []Documento{{
			ID: "33333333-3333-4333-8333-333333333333", Nombre: "nuevo.pdf",
			Tipo: "application/pdf", Tamano: 10,
		}},
	}
	if reemplazados, err := repositorio.GuardarYReemplazar(ctx, segundo); err != nil || len(reemplazados) != 1 {
		t.Fatalf("reemplazar expediente: %v %v", reemplazados, err)
	}
	if err := repositorio.Guardar(ctx, segundo); err != nil {
		t.Fatalf("guardar: %v", err)
	}
	if _, err := repositorio.PorTutor(ctx, "not-a-uuid"); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("id inválido: %v", err)
	}
}

// Con una sola conexión en el pool, la lista de pendientes debe terminar aunque cada
// expediente tenga documentos (antes se pedían con el cursor abierto).
func TestPendientesNoRetieneDosConexiones(t *testing.T) {
	db := baseTutorPrueba(t)
	ctx := context.Background()
	var tutorID string
	if err := db.QueryRowContext(ctx, `INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
		VALUES ('tutor.pool@example.test', 'Tutor Pool', 'hash', 3) RETURNING id`).Scan(&tutorID); err != nil {
		t.Fatal(err)
	}
	repositorio := RepositorioPostgres{DB: db}
	expediente := &Expediente{
		TutorID: tutorID, Presentacion: "Presentación", Cursos: "Álgebra",
		Experiencia: "Experiencia docente", Estado: EstadoPendiente, PresentadoEn: time.Now().UTC(),
		Documentos: []Documento{{
			ID: "33333333-3333-4333-8333-333333333333", Nombre: "carta.pdf",
			Tipo: "application/pdf", Tamano: 10,
		}},
	}
	if _, err := repositorio.GuardarYReemplazar(ctx, expediente); err != nil {
		t.Fatalf("guardar expediente: %v", err)
	}

	db.SetMaxOpenConns(1)
	conLimite, cancelar := context.WithTimeout(ctx, 5*time.Second)
	defer cancelar()
	pendientes, err := repositorio.Pendientes(conLimite, "")
	if err != nil {
		t.Fatalf("Pendientes con una conexión: %v", err)
	}
	if len(pendientes) != 1 || len(pendientes[0].Documentos) != 1 {
		t.Fatalf("pendientes inesperados: %+v", pendientes)
	}
}
