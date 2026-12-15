package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	accesoRepo "uniapp/internal/adapters/repositories/postgres/acceso"
	dominioRetencion "uniapp/internal/domain/retencion"
	"uniapp/internal/infrastructure/config"
)

func TestClaveSeudonimoI18(t *testing.T) {
	registro := log.New(io.Discard, "", 0)
	t.Setenv("I18_SEUDONIMO_CLAVE", "corta")
	if _, err := claveSeudonimoI18(config.Config{}, registro); err == nil {
		t.Fatal("una clave corta debe rechazarse")
	}
	t.Setenv("I18_SEUDONIMO_CLAVE", "clave-suficientemente-larga")
	if clave, err := claveSeudonimoI18(config.Config{}, registro); err != nil || len(clave) != len("clave-suficientemente-larga") {
		t.Fatalf("clave válida inesperada: %q %v", clave, err)
	}
	t.Setenv("I18_SEUDONIMO_CLAVE", "")
	if _, err := claveSeudonimoI18(config.Config{Entorno: "prod"}, registro); err == nil {
		t.Fatal("en producción la clave debe ser obligatoria")
	}
	if clave, err := claveSeudonimoI18(config.Config{}, registro); err != nil || len(clave) == 0 {
		t.Fatalf("clave de desarrollo inesperada: %q %v", clave, err)
	}
}

func TestAlmacenRetencionEliminar(t *testing.T) {
	base := t.TempDir()
	dirEvidencias := filepath.Join(base, "evidencias")
	dirAdjuntos := filepath.Join(base, "adjuntos")
	dirDocumentos := filepath.Join(base, "documentos")
	for _, dir := range []string{dirEvidencias, dirAdjuntos, dirDocumentos} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	almacen := almacenRetencion{Evidencias: dirEvidencias, Adjuntos: dirAdjuntos, Documentos: dirDocumentos}
	casos := []struct {
		tipo dominioRetencion.Tipo
		dir  string
	}{
		{dominioRetencion.EvidenciasIncidente, dirEvidencias},
		{dominioRetencion.AdjuntosReserva, dirAdjuntos},
		{dominioRetencion.DocumentosTutor, dirDocumentos},
	}
	for _, caso := range casos {
		archivo := filepath.Join(caso.dir, "archivo.txt")
		if err := os.WriteFile(archivo, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := almacen.Eliminar(context.Background(), caso.tipo, "archivo.txt"); err != nil {
			t.Fatalf("eliminar %s: %v", caso.tipo, err)
		}
		if _, err := os.Stat(archivo); !os.IsNotExist(err) {
			t.Fatalf("el archivo %s no se eliminó", archivo)
		}
	}
	if err := almacen.Eliminar(context.Background(), dominioRetencion.Tipo("otro"), "x"); err != nil {
		t.Fatalf("tipo desconocido: %v", err)
	}
	if err := almacen.Eliminar(context.Background(), dominioRetencion.EvidenciasIncidente, ""); err != nil {
		t.Fatalf("nombre inválido: %v", err)
	}
	if err := almacen.Eliminar(context.Background(), dominioRetencion.EvidenciasIncidente, "no-existe.txt"); err != nil {
		t.Fatalf("archivo inexistente: %v", err)
	}
}

func TestIniciarOutboxConContextoCancelado(t *testing.T) {
	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()
	iniciarOutbox(ctx, &sql.DB{}, config.Config{}, log.New(io.Discard, "", 0))
}

func TestConstruirManejadoresAuxiliares(t *testing.T) {
	registro := log.New(io.Discard, "", 0)
	autenticar := func(siguiente http.Handler) http.Handler { return siguiente }
	t.Setenv("I17_CANCELACIONES_FIXTURE", "")
	t.Setenv("I18_SEUDONIMO_CLAVE", "")
	configuracion := config.Config{OrigenesFrontend: []string{"http://localhost:5173"}, Entorno: "dev"}
	baseDatos := &sql.DB{}
	if manejador := construirManejadorConReporte(http.NotFoundHandler(), autenticar, registro, configuracion, baseDatos); manejador == nil {
		t.Fatal("manejador de reporte nil")
	}
	if manejador := construirManejadorConMinutos(http.NotFoundHandler(), autenticar, registro, configuracion, baseDatos); manejador == nil {
		t.Fatal("manejador de minutos nil")
	}
	manejador := construirManejadorConReporte(http.NotFoundHandler(), autenticar, registro, configuracion, baseDatos)
	respuesta := httptest.NewRecorder()
	manejador.ServeHTTP(respuesta, httptest.NewRequest(http.MethodGet, "/otra", nil))
	if respuesta.Code != http.StatusNotFound {
		t.Fatalf("ruta delegada inesperada: %d", respuesta.Code)
	}
}

func TestNombresDeAccesoConPostgres(t *testing.T) {
	conexion := os.Getenv("TEST_DATABASE_URL")
	if conexion == "" {
		t.Skip("TEST_DATABASE_URL no definida")
	}
	baseDatos := prepararBaseDatosPrueba(t, conexion)
	nombres := nombresDeAcceso{repositorio: accesoRepo.RepositorioPostgres{DB: baseDatos}}
	ctx := context.Background()
	if nombre, err := nombres.NombreDe(ctx, "00000000-0000-4000-8000-000000000000"); err != nil || nombre != "" {
		t.Fatalf("usuario inexistente: %q %v", nombre, err)
	}
	var usuarioID string
	if err := baseDatos.QueryRowContext(ctx, `INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
		VALUES ('nombres.acceso@example.test', 'Nombre Prueba', 'hash', 1) RETURNING id`).Scan(&usuarioID); err != nil {
		t.Fatal(err)
	}
	if nombre, err := nombres.NombreDe(ctx, usuarioID); err != nil || nombre != "Nombre Prueba" {
		t.Fatalf("nombre inesperado: %q %v", nombre, err)
	}
}

func prepararBaseDatosPrueba(t *testing.T, conexion string) *sql.DB {
	t.Helper()
	// Reutiliza el helper de construcción con una base temporal.
	var administrador *sql.DB
	administrador, err := sql.Open("postgres", conexion)
	if err != nil {
		t.Fatal(err)
	}
	nombre := fmt.Sprintf("uniapp_aux_%d", time.Now().UnixNano())
	if _, err := administrador.Exec("CREATE DATABASE " + nombre); err != nil {
		t.Fatalf("crear base: %v", err)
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
	base := prepararBaseDatos(context.Background(), log.New(io.Discard, "", 0), config.Config{DatabaseURL: destino.String()})
	t.Cleanup(func() { _ = base.Close() })
	return base
}
