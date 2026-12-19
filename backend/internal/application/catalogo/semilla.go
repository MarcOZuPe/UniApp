package catalogo

import (
	"context"
	"errors"
	"strings"
)

const (
	FuenteSinteticaInicial = "sintetico: fixture inicial I07"
	gradoPrimeroSecundaria = "1.° de secundaria"
	gradoSegundoSecundaria = "2.° de secundaria"
)

// SembrarCatalogoSintetico crea el fixture inicial de demostración cuando la
// base todavía no tiene importaciones y deja aprobado un curso visible. Solo se
// invoca con SEED_SYNTHETIC=true; en producción el catálogo arranca vacío.
func SembrarCatalogoSintetico(ctx context.Context, servicio *Servicio, coordinadorID string) error {
	if servicio == nil || strings.TrimSpace(coordinadorID) == "" {
		return nil
	}
	_, err := servicio.repositorio.ImportacionActual(ctx)
	if errors.Is(err, ErrNoEncontrado) {
		if _, errImportar := servicio.Importar(ctx, datosSinteticos()); errImportar != nil {
			return errImportar
		}
	} else if err != nil {
		return err
	}
	return SembrarAprobacionSintetica(ctx, servicio, coordinadorID)
}

func datosSinteticos() DatosImportacion {
	return DatosImportacion{
		Fuente: FuenteSinteticaInicial,
		Cursos: []CursoEntrada{
			{Nombre: "Matemática básica", Grado: gradoPrimeroSecundaria},
			{Nombre: "Comunicación", Grado: gradoPrimeroSecundaria},
			{Nombre: "Ciencias naturales", Grado: gradoSegundoSecundaria},
		},
		Colegios: []ColegioEntrada{
			{Nombre: "Colegio Sintético 001", Distrito: "Distrito Sintético"},
			{Nombre: "Colegio Sintético 002", Distrito: "Distrito Sintético"},
		},
	}
}

// SembrarAprobacionSintetica deja un curso aprobado para que el catálogo público
// tenga una muestra visible desde el inicio. Solo actúa sobre la importación
// sintética inicial y cuando ningún curso fue revisado todavía; así no revierte
// decisiones de coordinación ni afecta importaciones reales.
func SembrarAprobacionSintetica(ctx context.Context, servicio *Servicio, coordinadorID string) error {
	if servicio == nil || strings.TrimSpace(coordinadorID) == "" {
		return nil
	}
	importacion, err := servicio.repositorio.ImportacionActual(ctx)
	if err != nil {
		return err
	}
	if importacion.Fuente != FuenteSinteticaInicial {
		return nil
	}
	for _, curso := range importacion.Cursos {
		if curso.Estado != EstadoPendiente {
			return nil
		}
	}
	for _, curso := range importacion.Cursos {
		if curso.Nombre == "Matemática básica" && curso.Grado == gradoPrimeroSecundaria {
			_, err := servicio.RevisarCurso(ctx, curso.ID, coordinadorID, EstadoAprobado, "")
			return err
		}
	}
	return nil
}
