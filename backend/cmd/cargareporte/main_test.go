package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	memoriaSesion "uniapp/internal/adapters/repositories/memory/sesion"
	modelo "uniapp/internal/application/sesion"
	dominio "uniapp/internal/domain/sesion"
	"uniapp/migrations"
)

type nombresCargaPrueba struct{}

func (nombresCargaPrueba) NombreDe(_ context.Context, _ string) (string, error) {
	return "Tutor de prueba", nil
}

func servicioReportePrueba(t *testing.T) modelo.ServicioReporte {
	t.Helper()
	ctx := context.Background()
	sesiones := memoriaSesion.NuevoRepositorioMemoria()
	inicio := desdeCarga.Add(24 * time.Hour)
	sesion, err := dominio.NuevaSesion("sesion-carga", "reserva-carga", "tutor-1", "escolar-1", inicio, inicio.Add(dominio.DuracionSesion))
	if err != nil {
		t.Fatal(err)
	}
	if err := sesiones.CrearSesion(ctx, sesion); err != nil {
		t.Fatal(err)
	}
	seudonimos, err := modelo.NuevoSeudonimizador([]byte("clave-de-prueba-cargareporte"))
	if err != nil {
		t.Fatal(err)
	}
	return modelo.ServicioReporte{
		Reportes: memoriaSesion.NuevoRepositorioReportesMemoria(sesiones),
		Minutos: modelo.ServicioMinutos{
			Sesiones: sesiones,
			Minutos:  memoriaSesion.NuevoRepositorioMinutosMemoria(),
			Reservas: memoriaSesion.NuevasCancelacionesFijas(),
		},
		Nombres:    nombresCargaPrueba{},
		Seudonimos: seudonimos,
	}
}

func TestMedirFormatoConRepositorioEnMemoria(t *testing.T) {
	servicio := servicioReportePrueba(t)
	filtro, err := modelo.NuevoFiltroReporte(desdeCarga, hastaCarga, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, formato := range []modelo.FormatoReporte{modelo.FormatoCSV, modelo.FormatoPDF} {
		opciones := opcionesMedicion{repeticiones: 1, calentamiento: 1, niveles: []int{1}, registrar: true}
		if err := medirFormato(context.Background(), io.Discard, servicio, filtro, formato, opciones); err != nil {
			t.Fatalf("medirFormato(%s): %v", formato, err)
		}
	}
}

func TestUtilidadesDeMedicion(t *testing.T) {
	var salida bytes.Buffer
	escribirCabeceraMedicion(&salida, 2, 1, true)
	if !strings.Contains(salida.String(), "Periodo") {
		t.Fatalf("cabecera inesperada: %q", salida.String())
	}
	resultados, _, err := enParalelo(2, 1, func() (medicion, error) {
		return medicion{filas: 1, bytes: 10, total: time.Millisecond}, nil
	})
	if err != nil || len(resultados) != 2 {
		t.Fatalf("enParalelo inesperado: %v %v", resultados, err)
	}
	if _, _, err := enParalelo(1, 0, func() (medicion, error) { return medicion{}, nil }); err == nil {
		t.Fatal("nivel 0 debe fallar")
	}
	if _, _, err := enParalelo(1, 1, func() (medicion, error) { return medicion{}, errors.New("fallo") }); err == nil {
		t.Fatal("el error de la tarea debe propagarse")
	}
	muestra := []medicion{{total: time.Second}, {total: 2 * time.Second}, {total: 3 * time.Second}}
	if percentil(muestra, 50, func(m medicion) time.Duration { return m.total }) != 2*time.Second {
		t.Fatal("percentil 50 inesperado")
	}
	if ms(1500*time.Microsecond) != "1.5 ms" || tamano(10) != "10 B" || tamano(2048) != "2.0 KiB" {
		t.Fatal("formateo de métricas inesperado")
	}
	if uuidSintetico(1, 2) != "00000000-0000-4000-8001-000000000002" {
		t.Fatalf("uuid sintético inesperado: %s", uuidSintetico(1, 2))
	}
	if valores, err := enteros("1, 2,4"); err != nil || len(valores) != 3 {
		t.Fatalf("enteros válidos: %v %v", valores, err)
	}
	for _, invalido := range []string{"0", "x", "1,"} {
		if _, err := enteros(invalido); err == nil {
			t.Fatalf("concurrencia %q debe fallar", invalido)
		}
	}
	if err := sembrar(context.Background(), nil, 0); err == nil {
		t.Fatal("sembrar con 0 sesiones debe fallar")
	}
	if err := medir(context.Background(), nil, io.Discard, 0, 0, nil, false); err == nil {
		t.Fatal("medir sin repeticiones debe fallar")
	}
	if servicio, err := servicioReporte(nil, nil); err != nil || servicio.Reportes == nil {
		t.Fatalf("servicioReporte inesperado: %v", err)
	}
}

func TestAmbienteYHuellaConPostgres(t *testing.T) {
	conexion := os.Getenv("TEST_DATABASE_URL")
	if conexion == "" {
		t.Skip("TEST_DATABASE_URL no definida")
	}
	administrador, err := sql.Open("postgres", conexion)
	if err != nil {
		t.Fatal(err)
	}
	nombre := fmt.Sprintf("uniapp_cargareporte_%d", time.Now().UnixNano())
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
	ctx := context.Background()
	if err := migrations.Migrar(ctx, db, migrations.FS); err != nil {
		t.Fatalf("migraciones: %v", err)
	}
	var salida bytes.Buffer
	if err := ambiente(ctx, db, &salida); err != nil {
		t.Fatalf("ambiente: %v", err)
	}
	if !strings.Contains(salida.String(), "PostgreSQL") {
		t.Fatalf("salida de ambiente inesperada: %q", salida.String())
	}
	salida.Reset()
	if err := huella(ctx, db, &salida); err != nil {
		t.Fatalf("huella: %v", err)
	}
	if !strings.Contains(salida.String(), "reporte_csv") || !strings.Contains(salida.String(), "reporte_pdf") {
		t.Fatalf("salida de huella inesperada: %q", salida.String())
	}
}

func TestErroresDeMedicion(t *testing.T) {
	servicio := servicioReportePrueba(t)
	filtro, err := modelo.NuevoFiltroReporte(desdeCarga, hastaCarga, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := medirFormato(context.Background(), io.Discard, servicio, filtro, modelo.FormatoReporte("xml"), opcionesMedicion{}); err == nil {
		t.Fatal("un formato desconocido debe fallar")
	}
	if valor := percentil([]medicion{{total: time.Second}}, 0, func(m medicion) time.Duration { return m.total }); valor != time.Second {
		t.Fatalf("percentil mínimo inesperado: %v", valor)
	}
}
