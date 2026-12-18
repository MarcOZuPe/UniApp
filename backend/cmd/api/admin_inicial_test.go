package main

import (
	"context"
	"io"
	"log"
	"testing"

	memoria "uniapp/internal/adapters/repositories/memory/acceso"
	modelo "uniapp/internal/application/acceso"
	infra "uniapp/internal/infrastructure"
	"uniapp/internal/infrastructure/config"
)

func servicioAdminPrueba() *modelo.Servicio {
	hasher := infra.PBKDF2Hasher{Iteraciones: 1000}
	return modelo.NuevoServicio(modelo.Dependencias{
		Repositorio: memoria.NuevoRepositorioMemoria(),
		Fabrica:     modelo.NuevaFabrica(hasher, "uni.edu.pe"),
		Hasher:      hasher,
		Bus:         infra.NuevoBus(),
	})
}

func TestAsegurarAdministradorInicialPorEntorno(t *testing.T) {
	ctx := context.Background()
	registro := log.New(io.Discard, "", 0)

	// En producción, sin administrador y sin credenciales, el arranque falla.
	servicio := servicioAdminPrueba()
	if err := asegurarAdministradorInicial(ctx, registro, servicio, config.Config{Entorno: "prod"}); err == nil {
		t.Fatal("producción sin administrador ni credenciales debe fallar")
	}

	// En desarrollo solo avisa.
	if err := asegurarAdministradorInicial(ctx, registro, servicio, config.Config{Entorno: "dev"}); err != nil {
		t.Fatalf("en desarrollo no debe ser fatal: %v", err)
	}

	// Con credenciales inválidas se reporta el error de creación.
	if err := asegurarAdministradorInicial(ctx, registro, servicio, config.Config{
		Entorno:                   "prod",
		EmailAdministrador:        "admin@example.test",
		ClaveAdministradorInicial: "corta",
	}); err == nil {
		t.Fatal("una contraseña inválida debe hacer fallar el bootstrap")
	}

	// Con variables válidas se crea una sola vez.
	cfg := config.Config{
		Entorno:                   "prod",
		EmailAdministrador:        "admin@example.test",
		ClaveAdministradorInicial: "Clave-Segura-2026!",
	}
	if err := asegurarAdministradorInicial(ctx, registro, servicio, cfg); err != nil {
		t.Fatalf("primer arranque: %v", err)
	}
	if err := asegurarAdministradorInicial(ctx, registro, servicio, config.Config{
		Entorno:                   "prod",
		EmailAdministrador:        "otro@example.test",
		ClaveAdministradorInicial: "Otra-Clave-2026!",
	}); err != nil {
		t.Fatalf("segundo arranque: %v", err)
	}
	admins, err := servicio.RepositorioUsuarios.UsuariosActivosPorRol(ctx, modelo.RolAdministrador, "")
	if err != nil || len(admins) != 1 || admins[0].Email != "admin@example.test" {
		t.Fatalf("administradores inesperados: %+v %v", admins, err)
	}
}
