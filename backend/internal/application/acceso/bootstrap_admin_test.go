package acceso

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	memoria "uniapp/internal/adapters/repositories/memory/acceso"
)

func TestAsegurarAdministradorInicialCreaSoloSiNoExiste(t *testing.T) {
	repositorio := nuevoRepositorioPrueba()
	servicio, _ := servicioPrueba(t, repositorio, time.Now)
	ctx := context.Background()

	if creado, err := servicio.AsegurarAdministradorInicial(ctx, "", ""); !errors.Is(err, ErrAdministradorInicialRequerido) || creado {
		t.Fatalf("sin credenciales se esperaba ErrAdministradorInicialRequerido; creado=%v err=%v", creado, err)
	}
	if _, err := servicio.AsegurarAdministradorInicial(ctx, "admin@example.test", "corta"); err == nil ||
		!strings.Contains(err.Error(), "clave") {
		t.Fatalf("una clave débil no debe crear al administrador: %v", err)
	}
	if existe, _ := repositorio.ExisteAdministrador(ctx); existe {
		t.Fatal("no debió quedar ningún administrador tras una clave inválida")
	}

	creado, err := servicio.AsegurarAdministradorInicial(ctx, "Admin@Example.Test", clavePrueba)
	if err != nil || !creado {
		t.Fatalf("primer arranque: creado=%v err=%v", creado, err)
	}
	admin, err := repositorio.UsuarioPorEmail(ctx, "admin@example.test")
	if err != nil {
		t.Fatal(err)
	}
	if admin.Rol != RolAdministrador || !admin.Activo || !admin.EmailConfirmado {
		t.Fatalf("administrador inicial inesperado: %+v", admin)
	}
	if _, _, err := servicio.Sesion.Ingresar(ctx, CredencialesIngreso{
		Email: "admin@example.test", Clave: clavePrueba,
	}); err != nil {
		t.Fatalf("el administrador inicial debe poder ingresar: %v", err)
	}

	// Segundo arranque: existen administradores, las nuevas variables se ignoran
	// y no se sobrescribe la contraseña ni se crea otro administrador.
	creado, err = servicio.AsegurarAdministradorInicial(ctx, "otro.admin@example.test", "Otra-Clave-2026!")
	if err != nil || creado {
		t.Fatalf("segundo arranque: creado=%v err=%v", creado, err)
	}
	if _, err := repositorio.UsuarioPorEmail(ctx, "otro.admin@example.test"); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("no debió crearse un segundo administrador: %v", err)
	}
	admins, err := repositorio.UsuariosActivosPorRol(ctx, RolAdministrador, "")
	if err != nil || len(admins) != 1 {
		t.Fatalf("se esperaba un único administrador: %v %v", admins, err)
	}
	if _, _, err := servicio.Sesion.Ingresar(ctx, CredencialesIngreso{
		Email: "admin@example.test", Clave: "Otra-Clave-2026!",
	}); !errors.Is(err, ErrCredenciales) {
		t.Fatalf("la contraseña almacenada no debe sobrescribirse: %v", err)
	}
	if _, _, err := servicio.Sesion.Ingresar(ctx, CredencialesIngreso{
		Email: "admin@example.test", Clave: clavePrueba,
	}); err != nil {
		t.Fatalf("la contraseña original debe seguir funcionando: %v", err)
	}
}

type repositorioConFalloExisteAdministrador struct {
	*memoria.RepositorioMemoria
	fallo error
}

func (repositorio repositorioConFalloExisteAdministrador) ExisteAdministrador(context.Context) (bool, error) {
	return false, repositorio.fallo
}

func TestAsegurarAdministradorInicialPropagaErrorDeRepositorio(t *testing.T) {
	fallo := errors.New("postgres no disponible")
	servicio, _ := servicioPrueba(t, repositorioConFalloExisteAdministrador{
		RepositorioMemoria: nuevoRepositorioPrueba(),
		fallo:              fallo,
	}, time.Now)
	if _, err := servicio.AsegurarAdministradorInicial(context.Background(), "admin@example.test", clavePrueba); !errors.Is(err, fallo) {
		t.Fatalf("se esperaba propagar el error del repositorio: %v", err)
	}
}

func TestAsegurarAdministradorInicialNoPromueveCuentaExistente(t *testing.T) {
	repositorio := nuevoRepositorioPrueba()
	servicio, _ := servicioPrueba(t, repositorio, time.Now)
	ctx := context.Background()
	if _, err := repositorio.CrearUsuario(ctx, &Usuario{
		Email: "ocupado@example.test", NombreUso: "Escolar", ClaveHash: "hash",
		Rol: RolEscolar, Activo: true, EmailConfirmado: true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := servicio.AsegurarAdministradorInicial(ctx, "ocupado@example.test", clavePrueba); !errors.Is(err, ErrEmailEnUso) {
		t.Fatalf("se esperaba ErrEmailEnUso, se obtuvo %v", err)
	}
	usuario, err := repositorio.UsuarioPorEmail(ctx, "ocupado@example.test")
	if err != nil || usuario.Rol != RolEscolar {
		t.Fatalf("la cuenta existente no debe cambiar de rol: %+v %v", usuario, err)
	}
	if existe, _ := repositorio.ExisteAdministrador(ctx); existe {
		t.Fatal("no debe existir administrador tras el conflicto de correo")
	}
}
