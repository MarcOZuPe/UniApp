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

	ctrl "uniapp/internal/adapters/http/acceso"
	modeloAcceso "uniapp/internal/application/acceso"
	modeloReserva "uniapp/internal/application/reserva"
	"uniapp/internal/infrastructure/config"
)

func dependenciasDePrueba() dependenciasManejador {
	registro := log.New(io.Discard, "", 0)
	return dependenciasManejador{
		controlador: ctrl.Nuevo(&modeloAcceso.Servicio{}, false),
		tutores:     http.NotFoundHandler(),
		catalogo:    http.NotFoundHandler(),
		reservas:    &modeloReserva.Servicio{},
		retencion:   http.NotFoundHandler(),
		registro:    registro,
		configuracion: config.Config{
			OrigenFrontend:   "http://localhost:5173",
			OrigenesFrontend: []string{"http://localhost:5173"},
			Puerto:           "8080",
			PuertoSwagger:    "8081",
		},
		baseDatos: &sql.DB{},
	}
}

func TestConstruccionDeManejadores(t *testing.T) {
	deps := dependenciasDePrueba()
	autenticar := func(siguiente http.Handler) http.Handler { return siguiente }
	if construirManejador(deps) == nil {
		t.Fatal("construirManejador devolvió nil")
	}
	if construirManejadorConSesion(deps) == nil {
		t.Fatal("construirManejadorConSesion devolvió nil")
	}
	if construirManejadorConAgenda(http.NotFoundHandler(), autenticar, deps.registro, deps.configuracion, deps.baseDatos) == nil {
		t.Fatal("construirManejadorConAgenda devolvió nil")
	}
	incidentes := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	manejadorIncidentes := construirManejadorConIncidentes(http.NotFoundHandler(), incidentes, deps.registro, deps.configuracion)
	respuesta := httptest.NewRecorder()
	manejadorIncidentes.ServeHTTP(respuesta, httptest.NewRequest(http.MethodGet, "/api/incidentes", nil))
	if respuesta.Code != http.StatusNoContent {
		t.Fatalf("ruta de incidentes inesperada: %d", respuesta.Code)
	}
	manejadorPaneles := construirManejadorConPanel(http.NotFoundHandler(), http.NotFoundHandler(), deps.registro, deps.configuracion)
	if manejadorPaneles == nil {
		t.Fatal("construirManejadorConPanel devolvió nil")
	}
}

func TestConstruirServidorSwagger(t *testing.T) {
	registro := log.New(io.Discard, "", 0)
	ruta, err := filepath.Abs(filepath.Join("..", "..", "..", "docs", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("OPENAPI_PATH", ruta)
	configuracion := config.Config{
		PuertoSwagger:    "8081",
		OrigenesFrontend: []string{"http://localhost:5173"},
	}
	servidor := construirServidorSwagger(registro, configuracion, http.NotFoundHandler())
	if servidor == nil || servidor.Addr != ":8081" {
		t.Fatalf("servidor swagger inesperado: %+v", servidor)
	}
	inexistente := filepath.Join(t.TempDir(), "no-existe.yaml")
	t.Setenv("OPENAPI_PATH", inexistente)
	if servidor := construirServidorSwagger(registro, configuracion, http.NotFoundHandler()); servidor != nil {
		t.Fatalf("un contrato inexistente no debe crear servidor: %+v", servidor)
	}
	if _, err := os.Stat(ruta); err != nil {
		t.Fatal(err)
	}
}

func TestPrepararBaseDatosConPostgres(t *testing.T) {
	conexion := os.Getenv("TEST_DATABASE_URL")
	if conexion == "" {
		t.Skip("TEST_DATABASE_URL no definida")
	}
	administrador, err := sql.Open("postgres", conexion)
	if err != nil {
		t.Fatal(err)
	}
	nombre := fmt.Sprintf("uniapp_api_pool_%d", time.Now().UnixNano())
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
	t.Setenv("I10_REMINDER_BEFORE", "")
	registro := log.New(io.Discard, "", 0)
	baseDatos := prepararBaseDatos(context.Background(), registro, config.Config{DatabaseURL: destino.String()})
	if baseDatos == nil {
		t.Fatal("prepararBaseDatos devolvió nil")
	}
	_ = baseDatos.Close()
}
