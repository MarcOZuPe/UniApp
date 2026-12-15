package acceso

import (
	"context"
	"testing"
	"time"
)

func TestSembrarCuentasYVinculacionSinteticas(t *testing.T) {
	repositorio := nuevoRepositorioPrueba()
	servicio, _ := servicioPrueba(t, repositorio, time.Now)
	ctx := context.Background()
	datos := DatosSiembra{DominioTutor: "uni.edu.pe,uni.pe", Clave: clavePrueba}
	if err := Sembrar(ctx, servicio, datos); err != nil {
		t.Fatalf("sembrar cuentas: %v", err)
	}
	if err := Sembrar(ctx, servicio, datos); err != nil {
		t.Fatalf("sembrar cuentas idempotente: %v", err)
	}
	if _, err := repositorio.UsuarioPorEmail(ctx, EmailApoderadoSintetico); err != nil {
		t.Fatalf("falta apoderado sintético: %v", err)
	}
	if _, err := repositorio.UsuarioPorEmail(ctx, "tutor.prueba@uni.edu.pe"); err != nil {
		t.Fatalf("falta tutor sintético: %v", err)
	}
	vinculo := DatosSiembraVinculacion{
		EmailApoderado: EmailApoderadoSintetico, EmailEscolar: EmailEscolarSintetico,
	}
	if err := SembrarVinculacion(ctx, servicio, vinculo); err != nil {
		t.Fatalf("sembrar vinculación: %v", err)
	}
	if err := SembrarVinculacion(ctx, servicio, vinculo); err != nil {
		t.Fatalf("sembrar vinculación idempotente: %v", err)
	}
	if err := SembrarVinculacion(ctx, servicio, DatosSiembraVinculacion{
		EmailApoderado: "no-existe@example.test", EmailEscolar: EmailEscolarSintetico,
	}); err == nil {
		t.Fatal("apoderado inexistente debe fallar")
	}
	if err := SembrarVinculacion(ctx, servicio, DatosSiembraVinculacion{
		EmailApoderado: EmailApoderadoSintetico, EmailEscolar: "no-existe@example.test",
	}); err == nil {
		t.Fatal("escolar inexistente debe fallar")
	}
	if correos := CorreosTutoresSinteticos(""); len(correos) == 0 || correos[0] != "tutor.prueba@example.test" {
		t.Fatalf("correos sintéticos inesperados: %v", correos)
	}
	if dominio := primerDominioDe(" , uni.edu.pe "); dominio != "uni.edu.pe" {
		t.Fatalf("primer dominio inesperado: %q", dominio)
	}
}
