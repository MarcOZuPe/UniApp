package catalogo

import (
	"context"
	"errors"
	"testing"

	memoria "uniapp/internal/adapters/repositories/memory/catalogo"
)

func TestSembrarAprobacionSintetica(t *testing.T) {
	servicio := NuevoServicio(memoria.NuevoRepositorioMemoria())
	ctx := context.Background()
	if err := SembrarAprobacionSintetica(ctx, nil, "coord"); err != nil {
		t.Fatal(err)
	}
	if err := SembrarAprobacionSintetica(ctx, servicio, " "); err != nil {
		t.Fatal(err)
	}
	if _, err := servicio.Importar(ctx, DatosImportacion{
		Fuente: FuenteSinteticaInicial,
		Cursos: []CursoEntrada{
			{Nombre: "Matemática básica", Grado: "1.° de secundaria"},
			{Nombre: "Álgebra", Grado: "5to"},
		},
		Colegios: []ColegioEntrada{{Nombre: "Colegio", Distrito: "Lima"}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := SembrarAprobacionSintetica(ctx, servicio, "coord"); err != nil {
		t.Fatalf("sembrar aprobación: %v", err)
	}
	publica, err := servicio.CatalogoPublico(ctx)
	if err != nil || len(publica.Cursos) != 1 || publica.Cursos[0].Nombre != "Matemática básica" {
		t.Fatalf("catálogo público inesperado: %+v %v", publica, err)
	}
	if err := SembrarAprobacionSintetica(ctx, servicio, "coord"); err != nil {
		t.Fatalf("segunda siembra: %v", err)
	}
}

func TestSembrarCatalogoSinteticoEnRepositorioVacio(t *testing.T) {
	servicio := NuevoServicio(memoria.NuevoRepositorioMemoria())
	ctx := context.Background()
	if err := SembrarCatalogoSintetico(ctx, nil, "coord"); err != nil {
		t.Fatal(err)
	}
	if err := SembrarCatalogoSintetico(ctx, servicio, " "); err != nil {
		t.Fatal(err)
	}
	if _, err := servicio.CatalogoPublico(ctx); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("sin coordinador no debe sembrarse catálogo: %v", err)
	}
	if err := SembrarCatalogoSintetico(ctx, servicio, "coord"); err != nil {
		t.Fatalf("sembrar catálogo: %v", err)
	}
	publica, err := servicio.CatalogoPublico(ctx)
	if err != nil || publica.Fuente != FuenteSinteticaInicial ||
		len(publica.Cursos) != 1 || publica.Cursos[0].Nombre != "Matemática básica" ||
		len(publica.Colegios) != 2 {
		t.Fatalf("catálogo sintético inesperado: %+v %v", publica, err)
	}
	if err := SembrarCatalogoSintetico(ctx, servicio, "coord"); err != nil {
		t.Fatalf("segunda siembra de catálogo: %v", err)
	}
}
