package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	ctrlRetencion "uniapp/internal/adapters/http/retencion"
	retencionRepo "uniapp/internal/adapters/repositories/postgres/retencion"
	appRetencion "uniapp/internal/application/retencion"
	dominioRetencion "uniapp/internal/domain/retencion"
	"uniapp/internal/infrastructure/config"
)

const intervaloRetencion = 6 * time.Hour

func nuevoManejadorRetencion(
	ctx context.Context,
	baseDatos *sql.DB,
	configuracion config.Config,
	autenticar func(http.Handler) http.Handler,
	registro *log.Logger,
) http.Handler {
	repositorio := retencionRepo.RepositorioPostgres{DB: baseDatos}
	servicio := &appRetencion.Servicio{
		Repositorio: repositorio,
		Almacen: almacenRetencion{
			Evidencias: configuracion.DirectorioIncidentes,
			Adjuntos:   configuracion.DirectorioAdjuntos,
			Documentos: configuracion.DirectorioDocumentos,
		},
		Auditoria: repositorio,
	}
	go ejecutarRetencionPeriodicamente(ctx, servicio, registro)
	return ctrlRetencion.Nuevo(servicio, autenticar).Rutas()
}

type almacenRetencion struct {
	Evidencias string
	Adjuntos   string
	Documentos string
}

func (almacen almacenRetencion) Eliminar(_ context.Context, tipo dominioRetencion.Tipo, clave string) error {
	directorio := ""
	switch tipo {
	case dominioRetencion.EvidenciasIncidente:
		directorio = almacen.Evidencias
	case dominioRetencion.AdjuntosReserva:
		directorio = almacen.Adjuntos
	case dominioRetencion.DocumentosTutor:
		directorio = almacen.Documentos
	default:
		return nil
	}
	clave = filepath.Base(clave)
	if clave == "" || clave == "." || clave == string(filepath.Separator) {
		return nil
	}
	err := os.Remove(filepath.Join(directorio, clave))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func ejecutarRetencionPeriodicamente(
	ctx context.Context,
	servicio *appRetencion.Servicio,
	registro *log.Logger,
) {
	ejecutar := func() {
		resultados, err := servicio.Ejecutar(ctx, appRetencion.Actor{Rol: "sistema"}, "")
		if err != nil {
			registro.Printf("retencion de datos: %v", err)
			return
		}
		for _, resultado := range resultados {
			registro.Printf("retencion de datos: %s eliminados=%d excluidos=%d",
				resultado.Tipo, resultado.Eliminados, resultado.Excluidos)
		}
	}

	ejecutar()
	ticker := time.NewTicker(intervaloRetencion)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			ejecutar()
		case <-ctx.Done():
			return
		}
	}
}
