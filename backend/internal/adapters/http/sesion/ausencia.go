package sesion

import (
	"net/http"

	vista "uniapp/internal/adapters/presentation/acceso"
	modelo "uniapp/internal/application/sesion"
)

// reportarAusencia registra la ausencia propia del usuario autenticado.
// No se admite identidad ni participante objetivo enviado por el cliente.
func (controlador *Controlador) reportarAusencia(response http.ResponseWriter, request *http.Request) {
	usuario, ok := exigirUsuario(response, request)
	if !ok || rechazarCuerpo(response, request) {
		return
	}

	ausencia, err := controlador.repositorio.ReportarAusencia(
		request.Context(),
		request.PathValue("id"),
		usuario.ID,
		controlador.ahora(),
	)
	if err != nil {
		responderErrorRepositorio(response, err)
		return
	}

	vista.EscribirJSON(response, http.StatusCreated, presentarAusencia(ausencia))
}

func presentarAusencia(ausencia modelo.Ausencia) map[string]any {
	return map[string]any{
		"usuario_id":   ausencia.UsuarioID(),
		"rol":          string(ausencia.Rol()),
		"reportada_en": ausencia.ReportadaEn(),
	}
}
