package acceso

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// Un atacante que rota correos para evitar el bloqueo por cuenta debe ser
// frenado por el límite de fallos por IP (password spraying).
func TestLockoutPorIPFrenaPasswordSpraying(t *testing.T) {
	servicio, _ := servicioPrueba(t, nuevoRepositorioPrueba(), time.Now)
	ctx := context.Background()
	ipAtacante := "203.0.113.10"

	intentoBloqueo := 0
	for i := 0; i < 100; i++ {
		_, _, err := servicio.Sesion.Ingresar(ctx, CredencialesIngreso{
			Email: fmt.Sprintf("spray%d@example.test", i),
			Clave: "Clave-Incorrecta-1",
			IP:    ipAtacante,
		})
		if errors.Is(err, ErrDemasiadosIntentos) {
			intentoBloqueo = i + 1
			break
		}
		if !errors.Is(err, ErrCredenciales) {
			t.Fatalf("intento %d: error inesperado %v", i+1, err)
		}
	}
	if intentoBloqueo == 0 {
		t.Fatal("el password spraying desde una misma IP debía terminar bloqueado")
	}
	if intentoBloqueo > 10 {
		t.Fatalf("el bloqueo por IP tardó demasiados intentos: %d", intentoBloqueo)
	}

	// Otra IP no queda afectada por el bloqueo de la IP atacante.
	_, _, err := servicio.Sesion.Ingresar(ctx, CredencialesIngreso{
		Email: "otra-ip@example.test", Clave: "Clave-Incorrecta-1", IP: "203.0.113.11",
	})
	if !errors.Is(err, ErrCredenciales) {
		t.Fatalf("otra IP no debía estar bloqueada: %v", err)
	}

	// La IP bloqueada sigue bloqueada aunque cambie de correo.
	_, _, err = servicio.Sesion.Ingresar(ctx, CredencialesIngreso{
		Email: "otro-correo@example.test", Clave: "Clave-Incorrecta-1", IP: ipAtacante,
	})
	if !errors.Is(err, ErrDemasiadosIntentos) {
		t.Fatalf("la IP bloqueada debía seguir rechazando intentos: %v", err)
	}
}

func TestBloqueoPorIPRechazaCredencialesCorrectasHastaVencer(t *testing.T) {
	ahora := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	repositorio := nuevoRepositorioPrueba()
	servicio, _ := servicioPrueba(t, repositorio, func() time.Time { return ahora })
	ctx := context.Background()
	ip := "203.0.113.30"

	hash, err := servicio.Hasher.Hash(clavePrueba)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repositorio.CrearUsuario(ctx, &Usuario{
		Email: "victima@example.test", NombreUso: "Victima", ClaveHash: hash,
		Rol: RolEscolar, Activo: true, EmailConfirmado: true,
	}); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 5; i++ {
		_, _, err = servicio.Sesion.Ingresar(ctx, CredencialesIngreso{
			Email: fmt.Sprintf("fallo%d@example.test", i), Clave: "Clave-Incorrecta-1", IP: ip,
		})
		if !errors.Is(err, ErrCredenciales) {
			t.Fatalf("fallo %d: se esperaba ErrCredenciales, se obtuvo %v", i+1, err)
		}
	}

	// Con la IP bloqueada ni siquiera una contraseña correcta puede entrar.
	if _, _, err = servicio.Sesion.Ingresar(ctx, CredencialesIngreso{
		Email: "victima@example.test", Clave: clavePrueba, IP: ip,
	}); !errors.Is(err, ErrDemasiadosIntentos) {
		t.Fatalf("la IP bloqueada debía rechazar credenciales correctas: %v", err)
	}

	ahora = ahora.Add(15*time.Minute + time.Second)
	if _, _, err = servicio.Sesion.Ingresar(ctx, CredencialesIngreso{
		Email: "victima@example.test", Clave: clavePrueba, IP: ip,
	}); err != nil {
		t.Fatalf("al vencer la espera debía permitir el ingreso: %v", err)
	}
}
