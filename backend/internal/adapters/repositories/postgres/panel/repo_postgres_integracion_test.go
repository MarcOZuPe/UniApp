package panel

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	modelo "uniapp/internal/domain/panel"
	"uniapp/migrations"
)

func basePanelPrueba(t *testing.T) *sql.DB {
	t.Helper()
	conexion := os.Getenv("TEST_DATABASE_URL")
	if conexion == "" {
		t.Skip("TEST_DATABASE_URL no definida")
	}
	administrador, err := sql.Open("postgres", conexion)
	if err != nil {
		t.Fatal(err)
	}
	nombre := fmt.Sprintf("uniapp_panel_%d", time.Now().UnixNano())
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

func TestRepositorioPanelPostgres(t *testing.T) {
	db := basePanelPrueba(t)
	ctx := context.Background()
	var tutorID, escolarID string
	if err := db.QueryRowContext(ctx, `INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
		VALUES ('tutor.panel@example.test', 'Tutor Panel', 'hash', 3) RETURNING id`).Scan(&tutorID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
		VALUES ('escolar.panel@example.test', 'Escolar Panel', 'hash', 1) RETURNING id`).Scan(&escolarID); err != nil {
		t.Fatal(err)
	}
	ahora := time.Now().UTC()
	futuro := ahora.Add(72 * time.Hour)
	if _, err := db.ExecContext(ctx, `INSERT INTO reservas
		(escolar_id, tutor_id, tutor_nombre, slot_id, curso, grado, inicio, fin, tema, objetivo, creada_en)
		VALUES ($1, $2, 'Tutor Panel', 'slot-panel', 'Álgebra', '5to', $3, $4,
		        'Ecuaciones lineales', 'Resolver ejercicios de ecuaciones lineales', $5)`,
		escolarID, tutorID, futuro, futuro.Add(time.Hour), ahora); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO auditoria_eventos
		(actor_id, actor_rol, accion, entidad, entidad_id, detalle)
		VALUES ($1, 'tutor', 'prueba.panel', 'entidad', '1', '{"clave":"valor"}')`, tutorID); err != nil {
		t.Fatal(err)
	}
	repositorio := RepositorioPostgres{DB: db}
	metricas, err := repositorio.Metricas(ctx, ahora, "1")
	if err != nil || metricas.Reservas.Totales != 1 || metricas.Reservas.Futuras != 1 || metricas.Gestion.CursosPendientes != 3 {
		t.Fatalf("métricas inesperadas: %+v err=%v", metricas, err)
	}
	if _, err := repositorio.Metricas(ctx, ahora, "2"); err != nil {
		t.Fatalf("métricas de facultad sin datos: %v", err)
	}
	eventos, err := repositorio.Auditoria(ctx, modelo.FiltroAuditoria{Limite: 10, FacultadID: "1"})
	if err != nil || len(eventos) != 1 || eventos[0].Detalle["clave"] != "valor" {
		t.Fatalf("auditoría inesperada: %+v err=%v", eventos, err)
	}
	if eventos, err := repositorio.Auditoria(ctx, modelo.FiltroAuditoria{Limite: 10, FacultadID: "2"}); err != nil || len(eventos) != 0 {
		t.Fatalf("auditoría de otra facultad: %+v err=%v", eventos, err)
	}
}
