package acceso

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestVinculacionServiceFlujoCompleto(t *testing.T) {
	repositorio := nuevoRepositorioPrueba()
	servicio, bus := servicioPrueba(t, repositorio, time.Now)
	ctx := context.Background()
	var token string
	capturarToken(bus, VinculacionSolicitada, "captura-token-vinculacion", &token)

	apoderado := usuarioActivo(t, repositorio, "apoderado.vinc@example.test", RolApoderado, "")
	escolar := usuarioActivo(t, repositorio, "escolar.vinc@example.test", RolEscolar, "")
	creada, err := servicio.Vinculacion.SolicitarVinculacion(ctx, apoderado, " ESCOLAR.VINC@example.test ")
	if err != nil || creada.Estado != EstadoVinculacionPendiente || token == "" {
		t.Fatalf("solicitar vinculación: %+v token=%q err=%v", creada, token, err)
	}
	if _, err := servicio.Vinculacion.SolicitarVinculacion(ctx, apoderado, escolar.Email); !errors.Is(err, ErrSolicitudPendiente) {
		t.Fatalf("solicitud pendiente: %v", err)
	}
	consultada, err := servicio.Vinculacion.ConsultarVinculacion(ctx, escolar, token)
	if err != nil || consultada.ID != creada.ID {
		t.Fatalf("consultar vinculación: %+v err=%v", consultada, err)
	}
	aceptada, err := servicio.Vinculacion.AceptarVinculacion(ctx, escolar, token)
	if err != nil || aceptada.Estado != EstadoVinculacionAceptada {
		t.Fatalf("aceptar vinculación: %+v err=%v", aceptada, err)
	}
	if _, err := servicio.Vinculacion.ConsultarVinculacion(ctx, escolar, token); !errors.Is(err, ErrTokenInvalido) {
		t.Fatalf("token consumido: %v", err)
	}
	if _, err := servicio.Vinculacion.SolicitarVinculacion(ctx, apoderado, escolar.Email); !errors.Is(err, ErrYaVinculado) {
		t.Fatalf("escolar ya vinculado: %v", err)
	}
	vinculaciones, err := servicio.Vinculacion.VinculacionesDeApoderado(ctx, apoderado)
	if err != nil || len(vinculaciones) != 1 {
		t.Fatalf("vinculaciones del apoderado: %+v err=%v", vinculaciones, err)
	}
	deEscolar, err := servicio.Vinculacion.VinculacionDeEscolar(ctx, escolar)
	if err != nil || deEscolar == nil || deEscolar.ID != creada.ID {
		t.Fatalf("vinculación del escolar: %+v err=%v", deEscolar, err)
	}
}

func TestVinculacionServiceRechazaDatosInvalidos(t *testing.T) {
	repositorio := nuevoRepositorioPrueba()
	servicio, _ := servicioPrueba(t, repositorio, time.Now)
	ctx := context.Background()
	apoderado := usuarioActivo(t, repositorio, "apoderado.inv@example.test", RolApoderado, "")
	escolar := usuarioActivo(t, repositorio, "escolar.inv@example.test", RolEscolar, "")
	inactivo, err := repositorio.CrearUsuario(ctx, &Usuario{
		Email: "inactivo@example.test", NombreUso: "Inactivo", ClaveHash: "hash",
		Rol: RolEscolar, Activo: false, EmailConfirmado: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := servicio.Vinculacion.SolicitarVinculacion(ctx, nil, escolar.Email); !errors.Is(err, ErrNoEsApoderado) {
		t.Fatalf("apoderado nil: %v", err)
	}
	if _, err := servicio.Vinculacion.SolicitarVinculacion(ctx, escolar, escolar.Email); !errors.Is(err, ErrNoEsApoderado) {
		t.Fatalf("apoderado con rol incorrecto: %v", err)
	}
	if _, err := servicio.Vinculacion.SolicitarVinculacion(ctx, apoderado, " "); err == nil {
		t.Fatal("correo vacío debe fallar")
	}
	if _, err := servicio.Vinculacion.SolicitarVinculacion(ctx, apoderado, "no-existe@example.test"); !errors.Is(err, ErrEscolarNoEncontrado) {
		t.Fatalf("escolar inexistente: %v", err)
	}
	if _, err := servicio.Vinculacion.SolicitarVinculacion(ctx, apoderado, inactivo.Email); !errors.Is(err, ErrEscolarNoValido) {
		t.Fatalf("escolar inactivo: %v", err)
	}
	if _, err := servicio.Vinculacion.ConsultarVinculacion(ctx, nil, "token"); !errors.Is(err, ErrNoEsEscolar) {
		t.Fatalf("consultar sin escolar: %v", err)
	}
	if _, err := servicio.Vinculacion.ConsultarVinculacion(ctx, escolar, ""); !errors.Is(err, ErrTokenInvalido) {
		t.Fatalf("consultar sin token: %v", err)
	}
	if _, err := servicio.Vinculacion.ConsultarVinculacion(ctx, escolar, "token-invalido"); !errors.Is(err, ErrTokenInvalido) {
		t.Fatalf("consultar token inválido: %v", err)
	}
	if _, err := servicio.Vinculacion.AceptarVinculacion(ctx, apoderado, "token"); !errors.Is(err, ErrNoEsEscolar) {
		t.Fatalf("aceptar con apoderado: %v", err)
	}
	if _, err := servicio.Vinculacion.AceptarVinculacion(ctx, escolar, ""); !errors.Is(err, ErrTokenInvalido) {
		t.Fatalf("aceptar sin token: %v", err)
	}
	if _, err := servicio.Vinculacion.VinculacionesDeApoderado(ctx, escolar); !errors.Is(err, ErrNoEsApoderado) {
		t.Fatalf("listar vinculaciones con escolar: %v", err)
	}
	if _, err := servicio.Vinculacion.VinculacionDeEscolar(ctx, nil); !errors.Is(err, ErrNoEsEscolar) {
		t.Fatalf("vinculación de escolar nil: %v", err)
	}
	if vinculacion, err := servicio.Vinculacion.VinculacionDeEscolar(ctx, escolar); err != nil || vinculacion != nil {
		t.Fatalf("escolar sin vinculación debe devolver nil: %+v %v", vinculacion, err)
	}
}
