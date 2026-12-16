package retencion

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	dominio "uniapp/internal/domain/retencion"
	"uniapp/migrations"
)

func baseRetencionPrueba(t *testing.T) *sql.DB {
	t.Helper()
	conexion := os.Getenv("TEST_DATABASE_URL")
	if conexion == "" {
		t.Skip("TEST_DATABASE_URL no definida")
	}
	administrador, err := sql.Open("postgres", conexion)
	if err != nil {
		t.Fatal(err)
	}
	nombre := fmt.Sprintf("uniapp_retencion_%d", time.Now().UnixNano())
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

func TestRepositorioRetencionPostgres(t *testing.T) {
	db := baseRetencionPrueba(t)
	ctx := context.Background()
	repositorio := RepositorioPostgres{DB: db}
	ahora := time.Now().UTC()

	politicas, err := repositorio.ListarPoliticas(ctx)
	if err != nil || len(politicas) != 4 {
		t.Fatalf("políticas inesperadas: %+v err=%v", politicas, err)
	}
	politica, err := repositorio.Politica(ctx, dominio.EvidenciasIncidente)
	if err != nil || politica.PlazoDias != 365 {
		t.Fatalf("política inesperada: %+v err=%v", politica, err)
	}
	if _, err := repositorio.Politica(ctx, dominio.Tipo("otro")); !errors.Is(err, dominio.ErrPoliticaNoExiste) {
		t.Fatalf("política inexistente: %v", err)
	}
	politica.PlazoDias = 400
	politica.ActualizadaEn = ahora
	if err := repositorio.GuardarPolitica(ctx, *politica); err != nil {
		t.Fatalf("guardar política: %v", err)
	}

	excepcion, err := repositorio.CrearExcepcion(ctx, dominio.Excepcion{
		Tipo: dominio.EvidenciasIncidente, ReferenciaID: "ref-1", Motivo: "Investigación en curso",
		AprobadaPor: "admin", CreadaEn: ahora, ExpiraEn: ahora.Add(24 * time.Hour),
	})
	if err != nil || excepcion.ID == 0 {
		t.Fatalf("crear excepción: %+v err=%v", excepcion, err)
	}
	excepciones, err := repositorio.ListarExcepciones(ctx, dominio.EvidenciasIncidente)
	if err != nil || len(excepciones) != 1 || excepciones[0].ReferenciaID != "ref-1" {
		t.Fatalf("listar excepciones: %+v err=%v", excepciones, err)
	}
	todas, err := repositorio.ListarExcepciones(ctx, "")
	if err != nil || len(todas) != 1 {
		t.Fatalf("listar todas las excepciones: %+v err=%v", todas, err)
	}
	if err := repositorio.RevocarExcepcion(ctx, excepcion.ID, "admin", ahora); err != nil {
		t.Fatalf("revocar excepción: %v", err)
	}
	if err := repositorio.RevocarExcepcion(ctx, excepcion.ID, "admin", ahora); !errors.Is(err, dominio.ErrExcepcionNoExiste) {
		t.Fatalf("revocar dos veces: %v", err)
	}
	if err := repositorio.Registrar(ctx, dominio.EventoAuditoria{
		Evento: "retencion.ejecutada", ActorID: "", ActorRol: "", IP: "127.0.0.1",
		Detalle: map[string]any{"eliminados": 1},
	}); err != nil {
		t.Fatalf("registrar auditoría: %v", err)
	}

	var escolarID, tutorID string
	if err := db.QueryRowContext(ctx, `INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
		VALUES ('escolar.retencion@example.test', 'Escolar', 'hash', 1) RETURNING id`).Scan(&escolarID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
		VALUES ('tutor.retencion@example.test', 'Tutor', 'hash', 3) RETURNING id`).Scan(&tutorID); err != nil {
		t.Fatal(err)
	}
	antiguo := ahora.AddDate(0, 0, -500)
	finAntiguo := antiguo.Add(time.Hour)
	var reservaID string
	if err := db.QueryRowContext(ctx, `INSERT INTO reservas
		(escolar_id, tutor_id, tutor_nombre, slot_id, curso, grado, inicio, fin, tema, objetivo, creada_en)
		VALUES ($1, $2, 'Tutor', 'slot-retencion', 'Álgebra', '5to', $3, $4,
		        'Ecuaciones lineales', 'Resolver ejercicios de ecuaciones lineales', $3)
		RETURNING id`, escolarID, tutorID, antiguo, finAntiguo).Scan(&reservaID); err != nil {
		t.Fatal(err)
	}
	var incidenteID string
	if err := db.QueryRowContext(ctx, `INSERT INTO incidentes
		(escolar_id, reportado_por, tutor_id, tutor_nombre, reserva_id, curso, inicio_sesion,
		 tipo, descripcion, creado_en)
		VALUES ($1, $1, $2, 'Tutor', $3, 'Álgebra', $4, 'otro',
		        'Descripción válida del incidente', $4) RETURNING id`,
		escolarID, tutorID, reservaID, antiguo).Scan(&incidenteID); err != nil {
		t.Fatal(err)
	}
	claveEvidencia := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	if _, err := db.ExecContext(ctx, `INSERT INTO incidente_evidencias
		(incidente_id, nombre, tipo, tamano_bytes, clave_almacenamiento, creado_en)
		VALUES ($1, 'a.pdf', 'application/pdf', 10, $2, $3)`, incidenteID, claveEvidencia, antiguo); err != nil {
		t.Fatal(err)
	}
	claveAdjunto := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	if _, err := db.ExecContext(ctx, `INSERT INTO reserva_adjuntos
		(reserva_id, nombre, tipo, tamano_bytes, huella, clave_almacenamiento, creado_en)
		VALUES ($1, 'b.pdf', 'application/pdf', 10, 'huella', $2, $3)`, reservaID, claveAdjunto, antiguo); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO tutor_expedientes
		(tutor_id, presentacion, cursos, experiencia, estado, presentado_en)
		VALUES ($1, 'Presentación', 'Álgebra', 'Experiencia', 'pendiente', $2)`, tutorID, antiguo); err != nil {
		t.Fatal(err)
	}
	documentoID := "11111111-1111-4111-8111-111111111111"
	if _, err := db.ExecContext(ctx, `INSERT INTO tutor_documentos
		(id, tutor_id, nombre, tipo, tamano_bytes, creado_en)
		VALUES ($1, $2, 'carta.pdf', 'application/pdf', 10, $3)`, documentoID, tutorID, antiguo); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO sesiones (token_hash, usuario_id, creada_en, expira_en)
		VALUES ($1, $2, $3, $4)`, []byte("hash-retencion"), escolarID, antiguo, ahora.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}

	casos := []struct {
		tipo       dominio.Tipo
		eliminados int64
		claves     []string
	}{
		{dominio.EvidenciasIncidente, 1, []string{claveEvidencia}},
		{dominio.AdjuntosReserva, 1, []string{claveAdjunto}},
		{dominio.DocumentosTutor, 1, []string{documentoID}},
		{dominio.SesionesExpiradas, 1, nil},
	}
	for _, caso := range casos {
		resultado, err := repositorio.Ejecutar(ctx, caso.tipo, ahora, []string{})
		if err != nil || resultado.Eliminados != caso.eliminados || len(resultado.Claves) != len(caso.claves) {
			t.Fatalf("ejecutar %s: %+v err=%v", caso.tipo, resultado, err)
		}
	}
	if _, err := repositorio.Ejecutar(ctx, dominio.Tipo("otro"), ahora, []string{}); !errors.Is(err, dominio.ErrTipoNoSoportado) {
		t.Fatalf("tipo no soportado: %v", err)
	}
}
