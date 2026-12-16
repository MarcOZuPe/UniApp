package sesion

import (
	"errors"
	"net/http"
	"time"

	vista "uniapp/internal/adapters/presentation/acceso"
	modelo "uniapp/internal/application/sesion"
)

const mensajeDebeIniciarSesion = "Debes iniciar sesion."

type Controlador struct {
	repositorio     modelo.Repositorio
	origenPermitido string
	reloj           func() time.Time
}

// Opcion configura el controlador sin ampliar la firma de Rutas
// (patron functional options).
type Opcion func(*Controlador)

// ConReloj inyecta la fuente de la hora actual. Produccion usa time.Now;
// las pruebas fijan un momento determinista dentro o fuera de los plazos.
func ConReloj(reloj func() time.Time) Opcion {
	return func(controlador *Controlador) {
		controlador.reloj = reloj
	}
}

func Rutas(
	repositorio modelo.Repositorio,
	autenticar func(http.Handler) http.Handler,
	origenPermitido string,
	opciones ...Opcion,
) http.Handler {
	controlador := &Controlador{
		repositorio:     repositorio,
		origenPermitido: origenPermitido,
		reloj:           time.Now,
	}
	for _, opcion := range opciones {
		opcion(controlador)
	}

	multiplexor := http.NewServeMux()
	multiplexor.HandleFunc("GET /api/sesion/salud", func(response http.ResponseWriter, _ *http.Request) {
		vista.EscribirJSON(response, http.StatusOK, map[string]string{
			"flujo":  "sesion",
			"estado": "implementado",
		})
	})
	multiplexor.Handle("GET /api/sesion/{id}", autenticar(http.HandlerFunc(controlador.consultar)))
	// I05: consultar la sesion asociada a una reserva (navegacion desde la agenda).
	multiplexor.Handle("GET /api/sesion/por-reserva/{reservaID}", autenticar(http.HandlerFunc(controlador.consultarPorReserva)))
	multiplexor.Handle("POST /api/sesion/{id}/asistencias", autenticar(http.HandlerFunc(controlador.declarar)))
	// I11: ausencia propia y resultado de la sesion.
	multiplexor.Handle("POST /api/sesion/{id}/ausencias", autenticar(http.HandlerFunc(controlador.reportarAusencia)))
	multiplexor.Handle("POST /api/sesion/{id}/resultado", autenticar(http.HandlerFunc(controlador.registrarResultado)))
	return multiplexor
}

func (controlador *Controlador) consultar(response http.ResponseWriter, request *http.Request) {
	usuario, ok := exigirUsuario(response, request)
	if !ok {
		return
	}

	sesion, err := controlador.repositorio.SesionPorID(request.Context(), request.PathValue("id"))
	if err != nil {
		responderErrorRepositorio(response, err)
		return
	}

	if !exigirParticipante(response, usuario.ID, sesion) {
		return
	}

	vista.EscribirJSON(response, http.StatusOK, presentarSesion(sesion))
}

// exigirParticipante corta la peticion si el usuario no es tutor ni escolar
// de la sesion.
func exigirParticipante(response http.ResponseWriter, usuarioID string, sesion *modelo.Sesion) bool {
	if usuarioID == sesion.TutorID() || usuarioID == sesion.EscolarID() {
		return true
	}
	responderError(response, detalleErrorHTTP{
		estado: http.StatusForbidden, codigo: "no_autorizado", mensaje: "No participas en esta sesion.",
	})
	return false
}

// rechazarCuerpo responde 400 si la accion, que no recibe datos, trae cuerpo.
func rechazarCuerpo(response http.ResponseWriter, request *http.Request) bool {
	if request.Body == nil || request.Body == http.NoBody {
		return false
	}
	responderError(response, detalleErrorHTTP{
		estado: http.StatusBadRequest, codigo: "solicitud_invalida", mensaje: "No se admite un cuerpo.",
	})
	return true
}

func presentarSesion(sesion *modelo.Sesion) map[string]any {
	asistencias := make([]map[string]any, 0, len(sesion.Asistencias()))
	for _, asistencia := range sesion.Asistencias() {
		asistencias = append(asistencias, presentarAsistencia(asistencia))
	}
	ausencias := make([]map[string]any, 0, len(sesion.Ausencias()))
	for _, ausencia := range sesion.Ausencias() {
		ausencias = append(ausencias, presentarAusencia(ausencia))
	}
	return map[string]any{
		"id":          sesion.ID(),
		"reserva_id":  sesion.ReservaID(),
		"tutor_id":    sesion.TutorID(),
		"escolar_id":  sesion.EscolarID(),
		"inicio":      sesion.Inicio(),
		"fin":         sesion.Fin(),
		"ausencias":   ausencias,
		"resultado":   presentarResultado(sesion.Resultado()),
		"plazos":      presentarPlazos(sesion),
		"asistencias": asistencias,
	}
}

func (controlador *Controlador) declarar(response http.ResponseWriter, request *http.Request) {
	usuario, ok := exigirUsuario(response, request)
	if !ok {
		return
	}

	if rechazarCuerpo(response, request) {
		return
	}

	asistencia, err := controlador.repositorio.DeclararAsistencia(
		request.Context(),
		request.PathValue("id"),
		usuario.ID,
		controlador.ahora(),
	)
	if err != nil {
		responderErrorRepositorio(response, err)
		return
	}

	vista.EscribirJSON(response, http.StatusCreated, presentarAsistencia(asistencia))
}

func (controlador *Controlador) consultarPorReserva(response http.ResponseWriter, request *http.Request) {
	usuario, ok := exigirUsuario(response, request)
	if !ok {
		return
	}

	sesion, err := controlador.repositorio.SesionPorReservaID(request.Context(), request.PathValue("reservaID"))
	if err != nil {
		responderErrorRepositorio(response, err)
		return
	}

	if !exigirParticipante(response, usuario.ID, sesion) {
		return
	}

	vista.EscribirJSON(response, http.StatusOK, map[string]any{
		"id":         sesion.ID(),
		"reserva_id": sesion.ReservaID(),
	})
}

func (controlador *Controlador) ahora() time.Time {
	return controlador.reloj().UTC()
}

func presentarPlazos(sesion *modelo.Sesion) map[string]any {
	return map[string]any{
		"declaracion": presentarIntervalo(sesion.VentanaDeclaracion()),
		"resultado":   presentarIntervalo(sesion.VentanaResultado()),
	}
}

func presentarIntervalo(intervalo modelo.Intervalo) map[string]any {
	return map[string]any{
		"desde": intervalo.Desde(),
		"hasta": intervalo.Hasta(),
	}
}

func presentarAsistencia(asistencia modelo.Asistencia) map[string]any {
	return map[string]any{
		"usuario_id":   asistencia.UsuarioID(),
		"rol":          string(asistencia.Rol()),
		"declarada_en": asistencia.DeclaradaEn(),
	}
}

type detalleErrorHTTP struct {
	estado  int
	codigo  string
	mensaje string
}

func responderError(response http.ResponseWriter, detalle detalleErrorHTTP) {
	vista.EscribirError(response, vista.RespuestaError{
		Estado:  detalle.estado,
		Codigo:  detalle.codigo,
		Mensaje: detalle.mensaje,
	})
}

// erroresRepositorio traduce cada error del dominio a su respuesta HTTP.
var erroresRepositorio = []struct {
	err    error
	estado int
	codigo string
}{
	{modelo.ErrSesionNoEncontrada, http.StatusNotFound, "sesion_no_encontrada"},
	{modelo.ErrNoAutorizado, http.StatusForbidden, "no_autorizado"},
	{modelo.ErrResultadoDuplicado, http.StatusConflict, "resultado_duplicado"},
	{modelo.ErrResultadoInvalido, http.StatusUnprocessableEntity, "resultado_invalido"},
	{modelo.ErrAusenciaDuplicada, http.StatusConflict, "ausencia_duplicada"},
	{modelo.ErrDeclaracionContradictoria, http.StatusConflict, "declaracion_contradictoria"},
	{modelo.ErrAsistenciaDuplicada, http.StatusConflict, "asistencia_duplicada"},
	{modelo.ErrFueraDePlazo, http.StatusUnprocessableEntity, "fuera_de_plazo"},
	{modelo.ErrSesionInvalida, http.StatusUnprocessableEntity, "sesion_invalida"},
}

func responderErrorRepositorio(response http.ResponseWriter, err error) {
	for _, fila := range erroresRepositorio {
		if errors.Is(err, fila.err) {
			responderError(response, detalleErrorHTTP{estado: fila.estado, codigo: fila.codigo, mensaje: err.Error()})
			return
		}
	}
	responderError(response, detalleErrorHTTP{
		estado: http.StatusInternalServerError, codigo: "error_interno", mensaje: "Ocurrio un error inesperado.",
	})
}
