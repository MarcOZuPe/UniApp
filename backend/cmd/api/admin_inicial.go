package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	modelo "uniapp/internal/application/acceso"
	"uniapp/internal/infrastructure/config"
)

// asegurarAdministradorInicial crea el administrador definido por entorno solo
// cuando la base todavía no tiene ningún administrador. En arranques
// posteriores las variables ADMIN_* se ignoran y nunca se sobrescribe la clave.
func asegurarAdministradorInicial(
	ctx context.Context,
	registro *log.Logger,
	servicio *modelo.Servicio,
	configuracion config.Config,
) error {
	creado, err := servicio.AsegurarAdministradorInicial(
		ctx,
		configuracion.EmailAdministrador,
		configuracion.ClaveAdministradorInicial,
	)
	if errors.Is(err, modelo.ErrAdministradorInicialRequerido) {
		if configuracion.EnProduccion() {
			return fmt.Errorf("no existe administrador y faltan ADMIN_EMAIL y ADMIN_INITIAL_PASSWORD(_FILE)")
		}
		registro.Println("aviso: no existe administrador; define ADMIN_EMAIL y ADMIN_INITIAL_PASSWORD(_FILE) o usa SEED_SYNTHETIC=true en desarrollo")
		return nil
	}
	if err != nil {
		return fmt.Errorf("no se pudo crear el administrador inicial: %w", err)
	}
	if creado {
		registro.Printf("administrador inicial creado: %s", configuracion.EmailAdministrador)
		return nil
	}
	if configuracion.EmailAdministrador != "" {
		registro.Println("ya existe un administrador; variables ADMIN_* ignoradas")
	}
	return nil
}
