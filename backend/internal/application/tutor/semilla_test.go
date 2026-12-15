package tutor

import (
	"context"
	"testing"

	memoriaTutor "uniapp/internal/adapters/repositories/memory/tutor"
)

func TestSembrarExpedienteSintetico(t *testing.T) {
	ctx := context.Background()
	repositorio := memoriaTutor.NuevoRepositorioMemoria()
	almacen := nuevoAlmacenDocumentosEnMemoria()
	servicio := NuevoServicio(repositorio, almacen)
	if err := SembrarExpedienteSintetico(ctx, servicio, "t-semilla"); err != nil {
		t.Fatalf("sembrar: %v", err)
	}
	expediente, err := servicio.MiExpediente(ctx, "t-semilla")
	if err != nil || expediente.Presentacion != PresentacionSintetica || len(expediente.Documentos) != 1 {
		t.Fatalf("expediente sembrado inesperado: %+v %v", expediente, err)
	}
	if err := SembrarExpedienteSintetico(ctx, servicio, "t-semilla"); err != nil {
		t.Fatalf("sembrar idempotente: %v", err)
	}
	documentoID := expediente.Documentos[0].ID
	if err := almacen.Eliminar(ctx, documentoID); err != nil {
		t.Fatal(err)
	}
	if err := SembrarExpedienteSintetico(ctx, servicio, "t-semilla"); err != nil {
		t.Fatalf("reparar semilla: %v", err)
	}
	reparado, err := servicio.MiExpediente(ctx, "t-semilla")
	if err != nil || len(reparado.Documentos) != 1 || reparado.Documentos[0].ID == documentoID {
		t.Fatalf("semilla no reparada: %+v %v", reparado, err)
	}
	// Un expediente con presentación distinta no se toca.
	if _, err := servicio.Presentar(ctx, "t-otro", datosExpedientePrueba("otro.pdf")); err != nil {
		t.Fatal(err)
	}
	if err := SembrarExpedienteSintetico(ctx, servicio, "t-otro"); err != nil {
		t.Fatalf("semilla con expediente existente: %v", err)
	}
}

func TestPdfSinteticoValido(t *testing.T) {
	valido := pdfSintetico()
	if !pdfSinteticoValido(valido) {
		t.Fatal("el PDF sintético debe ser válido")
	}
	for _, invalido := range [][]byte{
		nil,
		[]byte("%PDF-corto"),
		[]byte("%PDF-1.4 sin xref %%EOF"),
		append([]byte("%PDF-1.4\nstartxref\n999999\n%%EOF\n"), make([]byte, 80)...),
		[]byte("%PDF-1.4\n" + string(make([]byte, 100)) + "startxref\nno-numero\n%%EOF\n"),
	} {
		if pdfSinteticoValido(invalido) {
			t.Fatalf("contenido inválido aceptado: %q", invalido)
		}
	}
}
