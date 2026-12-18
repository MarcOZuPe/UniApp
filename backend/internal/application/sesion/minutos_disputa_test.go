package sesion

import (
	"context"
	"errors"
	"testing"

	dominio "uniapp/internal/domain/sesion"
)

const motivoPrueba = "El escolar indica que la sesion duro menos."

func TestServicioMinutosDisputaYResolucion(t *testing.T) {
	ctx := context.Background()
	servicio, _, ahora := prepararServicioI17(t)
	if _, err := servicio.Proponer(ctx, "sesion-a", "tutor-a", 50, ahora); err != nil {
		t.Fatal(err)
	}

	disputado, err := servicio.Disputar(ctx, "sesion-a", "escolar-a", motivoPrueba, ahora)
	if err != nil || disputado.Estado() != dominio.MinutosEnDisputa {
		t.Fatalf("el escolar debe poder disputar lo propuesto: %v %v", disputado, err)
	}

	resuelto, err := servicio.Resolver(ctx, "sesion-a", "coord", 40, motivoPrueba, ahora)
	if err != nil || resuelto.Estado() != dominio.MinutosVerificados || resuelto.MinutosComputables() != 40 {
		t.Fatalf("la resolucion debe verificar 40 minutos: %v %v", resuelto, err)
	}

	// La resolucion es final: no se vuelve a disputar.
	if _, err := servicio.Disputar(ctx, "sesion-a", "escolar-a", motivoPrueba, ahora); !errors.Is(err, ErrDisputaNoPermitida) {
		t.Fatalf("tras resolver no se admite otra disputa: %v", err)
	}
}

func TestServicioMinutosAjusteDelCoordinador(t *testing.T) {
	ctx := context.Background()
	servicio, _, ahora := prepararServicioI17(t)
	if _, err := servicio.Proponer(ctx, "sesion-a", "tutor-a", 50, ahora); err != nil {
		t.Fatal(err)
	}

	ajustado, err := servicio.Ajustar(ctx, "sesion-a", "coord", 45, motivoPrueba, ahora)
	if err != nil || ajustado.MinutosComputables() != 45 {
		t.Fatalf("el ajuste debe dejar 45 minutos verificados: %v %v", ajustado, err)
	}
	if _, err := servicio.Resolver(ctx, "sesion-a", "coord", 30, motivoPrueba, ahora); !errors.Is(err, ErrTransicionMinutos) {
		t.Fatalf("no se resuelve lo que no esta en disputa: %v", err)
	}
	if _, err := servicio.Disputar(ctx, "sesion-a", "ajeno", motivoPrueba, ahora); !errors.Is(err, ErrNoAutorizado) {
		t.Fatalf("un ajeno no puede disputar: %v", err)
	}
}
