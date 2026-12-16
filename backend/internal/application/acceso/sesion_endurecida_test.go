package acceso

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestI19SesionExpiradaSeEliminaYNoAutentica(t *testing.T) {
	ahora := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	repositorio := nuevoRepositorioPrueba()
	servicio, _ := servicioPrueba(t, repositorio, func() time.Time { return ahora })
	ctx := context.Background()

	hash, err := servicio.Hasher.Hash(clavePrueba)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repositorio.CrearUsuario(ctx, &Usuario{
		Email: "expirada@example.test", NombreUso: "Expirada", ClaveHash: hash,
		Rol: RolEscolar, Activo: true, EmailConfirmado: true,
	}); err != nil {
		t.Fatal(err)
	}
	token, _, err := servicio.Sesion.Ingresar(ctx, CredencialesIngreso{
		Email: "expirada@example.test", Clave: clavePrueba,
	})
	if err != nil {
		t.Fatal(err)
	}
	// La firma del token sigue vigente, pero la sesión del servidor ya expiró.
	if err := repositorio.GuardarSesion(ctx, Sesion{
		TokenHash: servicio.Tokens.Hash(token), UsuarioID: "usuario-inexistente",
		ExpiraEn: ahora.Add(-time.Minute),
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := servicio.Sesion.UsuarioDeSesion(ctx, token); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("una sesión expirada debe rechazarse: %v", err)
	}
	if _, err := repositorio.SesionPorHash(ctx, servicio.Tokens.Hash(token)); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("la sesión expirada debe eliminarse: %v", err)
	}
}

func TestI19CambioDeClaveYDesactivacionRevocanSesiones(t *testing.T) {
	repositorio := nuevoRepositorioPrueba()
	servicio, _ := servicioPrueba(t, repositorio, time.Now)
	ctx := context.Background()

	hash, err := servicio.Hasher.Hash(clavePrueba)
	if err != nil {
		t.Fatal(err)
	}
	usuario, err := repositorio.CrearUsuario(ctx, &Usuario{
		Email: "revocada@example.test", NombreUso: "Revocada", ClaveHash: hash,
		Rol: RolEscolar, Activo: true, EmailConfirmado: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := servicio.Sesion.Ingresar(ctx, CredencialesIngreso{
		Email: "revocada@example.test", Clave: clavePrueba,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := servicio.Perfil.CambiarClave(ctx, usuario.ID, DatosCambioClave{
		ClaveActual: clavePrueba, ClaveNueva: "Otra-Clave-2026!",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := repositorio.SesionPorHash(ctx, servicio.Tokens.Hash(token)); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("cambiar la clave debe borrar la sesión: %v", err)
	}

	token, _, err = servicio.Sesion.Ingresar(ctx, CredencialesIngreso{
		Email: "revocada@example.test", Clave: "Otra-Clave-2026!",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := repositorio.DesactivarUsuario(ctx, usuario.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := servicio.Sesion.UsuarioDeSesion(ctx, token); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("una cuenta desactivada no debe autenticar: %v", err)
	}
}
