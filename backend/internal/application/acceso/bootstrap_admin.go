package acceso

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// AsegurarAdministradorInicial crea el primer administrador si la base todavía
// no tiene ninguno. Si ya existe un administrador ignora las credenciales
// recibidas: nunca sobrescribe la contraseña almacenada.
func (servicio *Servicio) AsegurarAdministradorInicial(
	ctx context.Context,
	email, clave string,
) (bool, error) {
	existe, err := servicio.RepositorioUsuarios.ExisteAdministrador(ctx)
	if err != nil {
		return false, err
	}
	if existe {
		return false, nil
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || clave == "" {
		return false, ErrAdministradorInicialRequerido
	}
	if _, err := servicio.Registro.CrearAdministrado(ctx, SolicitudRegistro{
		Email:     email,
		NombreUso: "Administrador",
		Clave:     clave,
		Rol:       RolAdministrador,
	}); err != nil {
		var validacion ErrValidacion
		if errors.As(err, &validacion) {
			return false, fmt.Errorf("datos del administrador inicial inválidos: %s", detalleCampos(validacion.Campos))
		}
		return false, err
	}
	return true, nil
}

func detalleCampos(campos map[string]string) string {
	claves := make([]string, 0, len(campos))
	for clave := range campos {
		claves = append(claves, clave)
	}
	sort.Strings(claves)
	partes := make([]string, 0, len(claves))
	for _, clave := range claves {
		partes = append(partes, clave+": "+campos[clave])
	}
	return strings.Join(partes, "; ")
}
