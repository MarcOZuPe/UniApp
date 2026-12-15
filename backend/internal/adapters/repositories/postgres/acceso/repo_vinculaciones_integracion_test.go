package acceso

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

func baseAccesoPrueba(t *testing.T) *sql.DB {
	t.Helper()
	conexion := os.Getenv("TEST_DATABASE_URL")
	if conexion == "" {
		t.Skip("TEST_DATABASE_URL no definida")
	}
	administrador, err := sql.Open("postgres", conexion)
	if err != nil {
		t.Fatal(err)
	}
	nombre := fmt.Sprintf("uniapp_acceso_%d", time.Now().UnixNano())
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

func TestRepositorioVinculacionesYAutorizacionesPostgres(t *testing.T) {
	db := baseAccesoPrueba(t)
	ctx := context.Background()
	var apoderadoID, escolarID string
	if err := db.QueryRowContext(ctx, `INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
		VALUES ('apoderado.acceso@example.test', 'Apoderado Uno', 'hash', 2) RETURNING id`).Scan(&apoderadoID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `INSERT INTO usuarios (email, nombre_uso, clave_hash, rol_id)
		VALUES ('escolar.acceso@example.test', 'Escolar Uno', 'hash', 1) RETURNING id`).Scan(&escolarID); err != nil {
		t.Fatal(err)
	}
	repositorio := RepositorioPostgres{DB: db}
	ahora := time.Now().UTC()
	creada, err := repositorio.GuardarSolicitudVinculacion(ctx, Vinculacion{
		ApoderadoID: apoderadoID, EscolarID: escolarID, Estado: EstadoVinculacionPendiente,
		TokenHash: []byte("token-vinculacion"), ExpiraEn: ahora.Add(24 * time.Hour),
	})
	if err != nil || creada.ID == "" {
		t.Fatalf("guardar solicitud: %+v err=%v", creada, err)
	}
	pendiente, err := repositorio.SolicitudPendienteDeEscolar(ctx, escolarID, ahora)
	if err != nil || pendiente.ID != creada.ID || pendiente.ApoderadoNombre != "Apoderado Uno" {
		t.Fatalf("solicitud pendiente: %+v err=%v", pendiente, err)
	}
	consulta := ConsultaVinculacionPorToken{
		TokenHash: []byte("token-vinculacion"), EscolarID: escolarID, Ahora: ahora,
	}
	if porToken, err := repositorio.SolicitudVinculacionPorToken(ctx, consulta); err != nil || porToken.ID != creada.ID {
		t.Fatalf("solicitud por token: %+v err=%v", porToken, err)
	}
	aceptada, err := repositorio.ConsumirSolicitudVinculacion(ctx, consulta)
	if err != nil || aceptada.Estado != EstadoVinculacionAceptada || aceptada.Autorizacion == nil {
		t.Fatalf("consumir solicitud: %+v err=%v", aceptada, err)
	}
	if _, err := repositorio.ConsumirSolicitudVinculacion(ctx, consulta); !errors.Is(err, ErrTokenInvalido) {
		t.Fatalf("consumir dos veces: %v", err)
	}
	if deEscolar, err := repositorio.VinculacionAceptadaDeEscolar(ctx, escolarID); err != nil || deEscolar.ID != creada.ID {
		t.Fatalf("vinculación aceptada: %+v err=%v", deEscolar, err)
	}
	if _, err := repositorio.VinculacionAceptadaDeEscolar(ctx, "no-es-uuid"); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("escolar inválido: %v", err)
	}
	vinculaciones, err := repositorio.VinculacionesDeApoderado(ctx, apoderadoID, ahora)
	if err != nil || len(vinculaciones) != 1 || vinculaciones[0].Autorizacion == nil {
		t.Fatalf("vinculaciones del apoderado: %+v err=%v", vinculaciones, err)
	}
	vigente, err := repositorio.AutorizacionVigenteDeEscolar(ctx, escolarID)
	if err != nil || !vigente.Vigente() {
		t.Fatalf("autorización vigente: %+v err=%v", vigente, err)
	}
	historial, err := repositorio.AutorizacionesDeVinculacion(ctx, creada.ID)
	if err != nil || len(historial) != 1 {
		t.Fatalf("historial de autorizaciones: %+v err=%v", historial, err)
	}
	cambio := CambioAutorizacion{
		VinculacionID: creada.ID, EscolarID: escolarID, ApoderadoID: apoderadoID,
		Estado: AutorizacionOtorgada, Momento: ahora.Add(time.Minute),
	}
	// Mismo estado: no crea otra fila.
	if repetida, err := repositorio.CambiarAutorizacion(ctx, cambio); err != nil || repetida.ID != vigente.ID {
		t.Fatalf("cambio idempotente: %+v err=%v", repetida, err)
	}
	cambio.Estado = AutorizacionRevocada
	cambio.Momento = ahora.Add(2 * time.Minute)
	revocada, err := repositorio.CambiarAutorizacion(ctx, cambio)
	if err != nil || revocada.Estado != AutorizacionRevocada {
		t.Fatalf("cambio a revocada: %+v err=%v", revocada, err)
	}
	if deEscolar, err := repositorio.VinculacionAceptadaDeEscolar(ctx, escolarID); err != nil || deEscolar.Autorizacion == nil || deEscolar.Autorizacion.Estado != AutorizacionRevocada {
		t.Fatalf("autorización revocada: %+v err=%v", deEscolar, err)
	}
	cambio.ApoderadoID = "00000000-0000-4000-8000-000000000000"
	if _, err := repositorio.CambiarAutorizacion(ctx, cambio); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("cambio ajeno: %v", err)
	}
}
