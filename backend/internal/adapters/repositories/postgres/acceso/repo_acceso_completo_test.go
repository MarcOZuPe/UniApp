package acceso

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRepositorioAccesoPostgresCompleto(t *testing.T) {
	db := baseAccesoPrueba(t)
	ctx := context.Background()
	repositorio := RepositorioPostgres{DB: db}
	ahora := time.Now().UTC()

	if existe, err := repositorio.ExisteAdministrador(ctx); err != nil || existe {
		t.Fatalf("ExisteAdministrador inicial: %v %v", existe, err)
	}
	if _, err := repositorio.CrearUsuario(ctx, &Usuario{
		Email: "admin.completo@example.test", NombreUso: "Admin", ClaveHash: "hash",
		Rol: RolAdministrador, EmailConfirmado: true,
	}); err != nil {
		t.Fatalf("CrearUsuario admin: %v", err)
	}
	if existe, err := repositorio.ExisteAdministrador(ctx); err != nil || !existe {
		t.Fatalf("ExisteAdministrador tras crear admin: %v %v", existe, err)
	}

	escolar, err := repositorio.CrearUsuario(ctx, &Usuario{
		Email: "escolar.completo@example.test", NombreUso: "Escolar", ClaveHash: "hash",
		Rol: RolEscolar,
	})
	if err != nil || escolar.ID == "" {
		t.Fatalf("CrearUsuario escolar: %+v %v", escolar, err)
	}
	tutor, err := repositorio.CrearUsuario(ctx, &Usuario{
		Email: "tutor.completo@example.test", NombreUso: "Tutor", ClaveHash: "hash",
		Rol: RolTutor, EmailConfirmado: true,
	})
	if err != nil || tutor.ID == "" {
		t.Fatalf("CrearUsuario tutor: %+v %v", tutor, err)
	}
	if _, err := repositorio.CrearUsuario(ctx, &Usuario{
		Email: "tutor.completo@example.test", NombreUso: "Duplicado", ClaveHash: "hash", Rol: RolTutor,
	}); !errors.Is(err, ErrEmailEnUso) {
		t.Fatalf("email duplicado: %v", err)
	}
	if porEmail, err := repositorio.UsuarioPorEmail(ctx, "tutor.completo@example.test"); err != nil || porEmail.ID != tutor.ID {
		t.Fatalf("UsuarioPorEmail: %+v %v", porEmail, err)
	}
	if porID, err := repositorio.UsuarioPorID(ctx, escolar.ID); err != nil || porID.Email != "escolar.completo@example.test" {
		t.Fatalf("UsuarioPorID: %+v %v", porID, err)
	}
	if _, err := repositorio.UsuarioPorID(ctx, "00000000-0000-4000-8000-000000000000"); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("UsuarioPorID inexistente: %v", err)
	}
	if tutores, err := repositorio.UsuariosActivosPorRol(ctx, RolTutor, "1"); err != nil || len(tutores) != 1 {
		t.Fatalf("UsuariosActivosPorRol: %+v %v", tutores, err)
	}
	if _, err := repositorio.UsuariosActivosPorRol(ctx, Rol("desconocido"), ""); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("rol desconocido: %v", err)
	}
	if err := repositorio.MarcarCorreoConfirmado(ctx, escolar.ID); err != nil {
		t.Fatalf("MarcarCorreoConfirmado: %v", err)
	}
	if err := repositorio.RegistrarIngreso(ctx, escolar.ID, ahora); err != nil {
		t.Fatalf("RegistrarIngreso: %v", err)
	}
	if err := repositorio.ActualizarClave(ctx, escolar.ID, "nuevo-hash"); err != nil {
		t.Fatalf("ActualizarClave: %v", err)
	}
	if err := repositorio.DesactivarUsuario(ctx, tutor.ID); err != nil {
		t.Fatalf("DesactivarUsuario: %v", err)
	}
	if err := repositorio.DesactivarUsuario(ctx, "00000000-0000-4000-8000-000000000000"); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("DesactivarUsuario inexistente: %v", err)
	}
	sinConfirmar, err := repositorio.CrearUsuario(ctx, &Usuario{
		Email: "sin.confirmar@example.test", NombreUso: "Sin Confirmar", ClaveHash: "hash", Rol: RolEscolar,
	})
	if err != nil {
		t.Fatal(err)
	}
	if liberados, err := repositorio.EliminarUsuariosSinConfirmar(ctx, ahora); err != nil || liberados < 1 {
		t.Fatalf("EliminarUsuariosSinConfirmar: %d %v", liberados, err)
	}
	if _, err := repositorio.UsuarioPorID(ctx, sinConfirmar.ID); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("el usuario sin confirmar debió eliminarse: %v", err)
	}

	if err := repositorio.GuardarTokenRecuperacion(ctx, TokenRecuperacion{
		TokenHash: []byte("recuperacion-1"), UsuarioID: escolar.ID, ExpiraEn: ahora.Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	if id, err := repositorio.UsuarioDeTokenRecuperacion(ctx, []byte("recuperacion-1"), ahora); err != nil || id != escolar.ID {
		t.Fatalf("UsuarioDeTokenRecuperacion: %s %v", id, err)
	}
	if id, err := repositorio.ConsumirTokenRecuperacion(ctx, []byte("recuperacion-1"), ahora); err != nil || id != escolar.ID {
		t.Fatalf("ConsumirTokenRecuperacion: %s %v", id, err)
	}
	if _, err := repositorio.ConsumirTokenRecuperacion(ctx, []byte("recuperacion-1"), ahora); !errors.Is(err, ErrTokenInvalido) {
		t.Fatalf("token recuperación usado: %v", err)
	}
	if _, err := repositorio.UsuarioDeTokenRecuperacion(ctx, []byte("no-existe"), ahora); !errors.Is(err, ErrTokenInvalido) {
		t.Fatalf("token recuperación inexistente: %v", err)
	}
	if err := repositorio.GuardarTokenConfirmacion(ctx, TokenConfirmacion{
		TokenHash: []byte("confirmacion-1"), UsuarioID: escolar.ID, ExpiraEn: ahora.Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	if id, err := repositorio.UsuarioDeTokenConfirmacion(ctx, []byte("confirmacion-1"), ahora); err != nil || id != escolar.ID {
		t.Fatalf("UsuarioDeTokenConfirmacion: %s %v", id, err)
	}
	if id, err := repositorio.ConsumirTokenConfirmacion(ctx, []byte("confirmacion-1"), ahora); err != nil || id != escolar.ID {
		t.Fatalf("ConsumirTokenConfirmacion: %s %v", id, err)
	}
	if _, err := repositorio.ConsumirTokenConfirmacion(ctx, []byte("no-existe"), ahora); !errors.Is(err, ErrTokenInvalido) {
		t.Fatalf("token confirmación inexistente: %v", err)
	}

	sesion := Sesion{TokenHash: []byte("sesion-hash-1"), UsuarioID: escolar.ID, ExpiraEn: ahora.Add(time.Hour)}
	if err := repositorio.GuardarSesion(ctx, sesion); err != nil {
		t.Fatal(err)
	}
	if guardada, err := repositorio.SesionPorHash(ctx, []byte("sesion-hash-1")); err != nil || guardada.UsuarioID != escolar.ID {
		t.Fatalf("SesionPorHash: %+v %v", guardada, err)
	}
	if _, err := repositorio.SesionPorHash(ctx, []byte("no-existe")); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("SesionPorHash inexistente: %v", err)
	}
	if err := repositorio.EliminarSesion(ctx, []byte("sesion-hash-1")); err != nil {
		t.Fatal(err)
	}
	if err := repositorio.GuardarSesion(ctx, sesion); err != nil {
		t.Fatal(err)
	}
	if err := repositorio.EliminarSesionesDeUsuario(ctx, escolar.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repositorio.SesionPorHash(ctx, []byte("sesion-hash-1")); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("sesión no eliminada: %v", err)
	}

	facultades, err := repositorio.Facultades(ctx)
	if err != nil || len(facultades) < 3 {
		t.Fatalf("Facultades: %+v %v", facultades, err)
	}
	if facultad, err := repositorio.FacultadPorID(ctx, "1"); err != nil || facultad.ID != "1" {
		t.Fatalf("FacultadPorID: %+v %v", facultad, err)
	}
	if _, err := repositorio.FacultadPorID(ctx, "999"); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("FacultadPorID inexistente: %v", err)
	}

	if err := repositorio.RegistrarLogSistema(ctx, LogSistema{
		Categoria: CategoriaSeguridad, Evento: "prueba", ActorRol: "escolar", IP: "127.0.0.1",
	}); err != nil {
		t.Fatalf("RegistrarLogSistema sin detalle: %v", err)
	}
	if err := repositorio.RegistrarLogSistema(ctx, LogSistema{
		Categoria: CategoriaSeguridad, Evento: "prueba.detalle", ActorID: escolar.ID, ActorRol: "escolar",
		Detalle: map[string]any{"clave": "valor"},
	}); err != nil {
		t.Fatalf("RegistrarLogSistema con detalle: %v", err)
	}
	if err := repositorio.RegistrarLogSistema(ctx, LogSistema{
		Categoria: CategoriaSeguridad, Evento: "prueba.error", Detalle: map[string]any{"malo": make(chan int)},
	}); err == nil {
		t.Fatal("un detalle no serializable debe fallar")
	}
	if logs, err := repositorio.LogsSistema(ctx, FiltroLogsSistema{Limite: 10}); err != nil || len(logs) != 2 {
		t.Fatalf("LogsSistema: %+v %v", logs, err)
	}

	if err := repositorio.CambiarClaveConLimite(ctx, escolar.ID, "hash-2", ahora, 10, 10); err != nil {
		t.Fatalf("CambiarClaveConLimite: %v", err)
	}
	if err := repositorio.CambiarClaveConLimite(ctx, escolar.ID, "hash-3", ahora, 1, 10); !errors.Is(err, ErrDemasiadosCambiosClave) {
		t.Fatalf("límite de cambios: %v", err)
	}
	if err := repositorio.CambiarClaveConLimite(ctx, "00000000-0000-4000-8000-000000000000", "hash-4", ahora, 10, 10); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("cambio de clave inexistente: %v", err)
	}
}
