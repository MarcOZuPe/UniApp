package tutor

import (
	"context"
	"errors"
	"testing"
	"time"

	memoria "uniapp/internal/adapters/repositories/memory/tutor"
)

// I20: un coordinador sin facultad no puede listar ni descargar documentos.
func TestI20CoordinadorSinFacultadNoAccedeADocumentos(t *testing.T) {
	ctx := context.Background()
	servicio := NuevoServicio(memoria.NuevoRepositorioMemoria(), &almacenPrueba{})
	expediente, err := servicio.Presentar(ctx, "tutor-1", datosTutor())
	if err != nil {
		t.Fatal(err)
	}
	documentoID := expediente.Documentos[0].ID

	if _, err := servicio.Pendientes(ctx, ""); !errors.Is(err, ErrSinPermiso) {
		t.Fatalf("listar pendientes sin facultad debe rechazarse: %v", err)
	}
	if _, err := servicio.Aprobados(ctx, ""); !errors.Is(err, ErrSinPermiso) {
		t.Fatalf("listar aprobados sin facultad debe rechazarse: %v", err)
	}
	if _, err := servicio.Revisar(ctx, "tutor-1", "coord-1", "", EstadoAprobado, "", time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)); !errors.Is(err, ErrSinPermiso) {
		t.Fatalf("revisar sin facultad debe rechazarse: %v", err)
	}
	if _, _, err := servicio.DescargarDocumento(ctx, documentoID, "coord-1", "", true); !errors.Is(err, ErrSinPermiso) {
		t.Fatalf("descargar como coordinador sin facultad debe rechazarse: %v", err)
	}
	if _, _, err := servicio.DescargarDocumento(ctx, documentoID, "otro-tutor", "1", false); !errors.Is(err, ErrSinPermiso) {
		t.Fatalf("un tutor ajeno no debe descargar documentos: %v", err)
	}
	if _, _, err := servicio.DescargarDocumento(ctx, documentoID, "coord-1", "2", true); !errors.Is(err, ErrSinPermiso) {
		t.Fatalf("un coordinador de otra facultad no debe descargar: %v", err)
	}
	if _, _, err := servicio.DescargarDocumento(ctx, documentoID, "coord-1", "1", true); err != nil {
		t.Fatalf("un coordinador de la misma facultad debe descargar: %v", err)
	}
}

// I20: el perfil público nunca expone documentos ni datos de revisión.
func TestI20PerfilPublicoNoExponeDocumentosNiRevision(t *testing.T) {
	ctx := context.Background()
	servicio := NuevoServicio(memoria.NuevoRepositorioMemoria(), &almacenPrueba{})
	expediente, err := servicio.Presentar(ctx, "tutor-1", datosTutor())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := servicio.Revisar(ctx, expediente.TutorID, "coord-1", "1", EstadoAprobado, "", time.Now().Add(24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	publico, err := servicio.PerfilPublico(ctx, expediente.TutorID)
	if err != nil {
		t.Fatal(err)
	}
	if len(publico.Documentos) != 0 || publico.Motivo != "" || publico.RevisadoPor != "" || publico.RevisadoEn != nil {
		t.Fatalf("el perfil público expone datos privados: %+v", publico)
	}
}
