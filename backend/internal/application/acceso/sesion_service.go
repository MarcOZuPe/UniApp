package acceso

import (
	"context"
	"errors"
	"strings"
)

type SesionService struct {
	*Nucleo
	lockout   LockoutManager
	lockoutIP LockoutManager
}

type CredencialesIngreso struct {
	Email string
	Clave string
	IP    string
}

func (servicio *SesionService) Ingresar(ctx context.Context, credenciales CredencialesIngreso) (string, *Usuario, error) {
	credenciales.Email = normalizarEmail(credenciales.Email)
	ip := strings.TrimSpace(credenciales.IP)

	if ip != "" {
		bloqueadaIP, err := servicio.lockoutIP.EstaBloqueado(ctx, ip)
		if err != nil {
			return "", nil, err
		}
		if bloqueadaIP {
			return "", nil, ErrDemasiadosIntentos
		}
	}

	bloqueado, err := servicio.lockout.EstaBloqueado(ctx, credenciales.Email)
	if err != nil {
		return "", nil, err
	}
	if bloqueado {
		return "", nil, ErrDemasiadosIntentos
	}

	usuario, err := servicio.autenticar(ctx, credenciales)
	if err != nil {
		if errors.Is(err, ErrCredenciales) {
			_ = servicio.lockout.RegistrarFallo(ctx, credenciales.Email)
			if ip != "" {
				_ = servicio.lockoutIP.RegistrarFallo(ctx, ip)
			}
		}
		return "", nil, err
	}

	token, err := servicio.abrirSesion(ctx, usuario)
	if err != nil {
		return "", nil, err
	}

	_ = servicio.lockout.LimpiarFallos(ctx, credenciales.Email)
	return token, usuario, nil
}

func (servicio *SesionService) Salir(ctx context.Context, token string) error {
	return servicio.RepositorioSesiones.EliminarSesion(ctx, servicio.Tokens.Hash(token))
}

func (servicio *SesionService) UsuarioDeSesion(ctx context.Context, token string) (*Usuario, error) {
	registrada, err := servicio.RepositorioSesiones.SesionPorHash(ctx, servicio.Tokens.Hash(token))
	if err != nil {
		if errors.Is(err, ErrNoEncontrado) {
			return nil, ErrNoEncontrado
		}
		return nil, err
	}
	if !registrada.ExpiraEn.After(servicio.Ahora()) {
		_ = servicio.RepositorioSesiones.EliminarSesion(ctx, servicio.Tokens.Hash(token))
		return nil, ErrNoEncontrado
	}
	sesion, err := servicio.TokensSesion.Verificar(token, servicio.Ahora())
	if err != nil {
		return nil, ErrNoEncontrado
	}
	if registrada.UsuarioID != sesion.UsuarioID {
		return nil, ErrNoEncontrado
	}
	usuario, err := servicio.RepositorioUsuarios.UsuarioPorID(ctx, sesion.UsuarioID)
	if err != nil {
		return nil, err
	}
	if !usuario.Activo || huellaClave(usuario.ClaveHash) != sesion.HuellaClave {
		return nil, ErrNoEncontrado
	}
	return usuario, nil
}

func (servicio *SesionService) autenticar(ctx context.Context, credenciales CredencialesIngreso) (*Usuario, error) {
	usuario, err := servicio.RepositorioUsuarios.UsuarioPorEmail(ctx, credenciales.Email)
	hash := servicio.HashSenuelo
	if err == nil {
		hash = usuario.ClaveHash
	}
	credencialesValidas := servicio.Hasher.Verify(credenciales.Clave, hash)
	if err != nil {
		servicio.Bus.Notificar(Event{Nombre: IngresoFallido, Payload: map[string]any{"usuario_id": "-", "rol": "-"}})
		if errors.Is(err, ErrNoEncontrado) {
			return nil, ErrCredenciales
		}
		return nil, err
	}
	if !credencialesValidas || !usuario.Activo || !usuario.EmailConfirmado {
		servicio.Bus.Notificar(Event{Nombre: IngresoFallido, Payload: map[string]any{"usuario_id": "-", "rol": "-"}})
		return nil, ErrCredenciales
	}
	return usuario, nil
}

func (servicio *SesionService) abrirSesion(ctx context.Context, usuario *Usuario) (string, error) {
	momento := servicio.Ahora()
	expira := momento.Add(DuracionSesion)
	token, err := servicio.TokensSesion.Firmar(usuario, expira)
	if err != nil {
		return "", err
	}
	if err := servicio.RepositorioSesiones.GuardarSesion(ctx, Sesion{
		TokenHash: servicio.Tokens.Hash(token), UsuarioID: usuario.ID, ExpiraEn: expira,
	}); err != nil {
		return "", err
	}
	_ = servicio.RepositorioUsuarios.RegistrarIngreso(ctx, usuario.ID, momento)
	servicio.Bus.Notificar(eventoDeUsuario(IngresoExitoso, usuario))
	return token, nil
}
