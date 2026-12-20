package catalogo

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

func baseCatalogoPrueba(t *testing.T) *sql.DB {
	t.Helper()
	conexion := os.Getenv("TEST_DATABASE_URL")
	if conexion == "" {
		t.Skip("TEST_DATABASE_URL no definida")
	}
	administrador, err := sql.Open("postgres", conexion)
	if err != nil {
		t.Fatal(err)
	}
	nombre := fmt.Sprintf("uniapp_catalogo_%d", time.Now().UnixNano())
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

func TestRepositorioCatalogoPostgres(t *testing.T) {
	db := baseCatalogoPrueba(t)
	ctx := context.Background()
	var revisorID string
	if err := db.QueryRowContext(ctx, `INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
		VALUES ('coordinador.catalogo@example.test', 'Coordinador', 'hash', 4) RETURNING id`).Scan(&revisorID); err != nil {
		t.Fatalf("crear usuario: %v", err)
	}
	repositorio := RepositorioPostgres{DB: db}
	if _, err := repositorio.ImportacionActual(ctx); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("una base nueva no debe traer catálogo sintético: %v", err)
	}
	ahora := time.Now().UTC()
	solicitud := SolicitudColegio{
		Nombre: "Colegio Solicitado", Distrito: "Lima", SolicitadoEn: ahora.Add(-time.Hour),
	}
	if err := repositorio.SolicitarColegio(ctx, solicitud, revisorID); err != nil {
		t.Fatalf("solicitar colegio: %v", err)
	}
	if err := repositorio.SolicitarColegio(ctx, solicitud, revisorID); !errors.Is(err, ErrSolicitudDuplicada) {
		t.Fatalf("solicitud duplicada: %v", err)
	}
	pendientes, err := repositorio.SolicitudesPendientes(ctx)
	if err != nil || len(pendientes) != 1 || pendientes[0].Estado != EstadoSolicitudPendiente {
		t.Fatalf("solicitudes pendientes inesperadas: %+v err=%v", pendientes, err)
	}
	importacion := &Importacion{
		Fuente: "datos de prueba", ImportadoEn: ahora,
		Cursos:   []Curso{{Nombre: "Álgebra", Grado: "5to de secundaria"}},
		Colegios: []Colegio{{Nombre: "Colegio Solicitado", Distrito: "Lima"}},
	}
	if err := repositorio.Importar(ctx, importacion); err != nil {
		t.Fatalf("importar: %v", err)
	}
	if importacion.ID == 0 || len(importacion.Cursos) != 1 || importacion.Cursos[0].ID == 0 {
		t.Fatalf("importación sin ids: %+v", importacion)
	}
	actual, err := repositorio.ImportacionActual(ctx)
	if err != nil || actual.ID != importacion.ID || len(actual.Cursos) != 1 || len(actual.Colegios) != 1 {
		t.Fatalf("importación actual inesperada: %+v err=%v", actual, err)
	}
	segunda := &Importacion{
		Fuente: "segunda tanda", ImportadoEn: ahora.Add(time.Minute),
		Cursos: []Curso{
			{Nombre: "Física", Grado: "5to de secundaria"},
			{Nombre: "Química", Grado: "4to de secundaria"},
		},
		Colegios: []Colegio{
			{Nombre: "Colegio Dos", Distrito: "Surco"},
			{Nombre: "Colegio Tres", Distrito: "Miraflores"},
		},
	}
	if err := repositorio.Importar(ctx, segunda); err != nil {
		t.Fatalf("importar segunda tanda: %v", err)
	}
	actual, err = repositorio.ImportacionActual(ctx)
	if err != nil || actual.ID != segunda.ID || len(actual.Cursos) != 3 || len(actual.Colegios) != 3 {
		t.Fatalf("el catálogo debe acumular cursos y colegios: %+v err=%v", actual, err)
	}
	curso, err := repositorio.Curso(ctx, importacion.Cursos[0].ID)
	if err != nil || curso.Nombre != "Álgebra" {
		t.Fatalf("curso inesperado: %+v err=%v", curso, err)
	}
	curso.Estado = EstadoAprobado
	curso.RevisadoEn = &ahora
	if err := repositorio.RevisarCurso(ctx, curso, revisorID); err != nil {
		t.Fatalf("revisar curso: %v", err)
	}
	if err := repositorio.RevisarCurso(ctx, curso, revisorID); !errors.Is(err, ErrEstadoInvalido) {
		t.Fatalf("revisar dos veces debe fallar: %v", err)
	}
	if _, err := repositorio.Curso(ctx, 999999); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("curso inexistente: %v", err)
	}
}
