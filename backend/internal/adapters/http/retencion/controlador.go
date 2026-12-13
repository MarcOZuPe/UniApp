package retencion

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	ctrlAcceso "uniapp/internal/adapters/http/acceso"
	vistaAcceso "uniapp/internal/adapters/presentation/acceso"
	modeloAcceso "uniapp/internal/application/acceso"
	app "uniapp/internal/application/retencion"
	dominio "uniapp/internal/domain/retencion"
)

type Servicio interface {
	ListarPoliticas(ctx context.Context) ([]dominio.Politica, error)
	AprobarPolitica(ctx context.Context, actor app.Actor, tipo dominio.Tipo, plazoDias int) (*dominio.Politica, error)
	ListarExcepciones(ctx context.Context, tipo dominio.Tipo) ([]dominio.Excepcion, error)
	CrearExcepcion(ctx context.Context, actor app.Actor, datos app.DatosExcepcion) (*dominio.Excepcion, error)
	RevocarExcepcion(ctx context.Context, actor app.Actor, id int64) error
	Ejecutar(ctx context.Context, actor app.Actor, tipo dominio.Tipo) ([]dominio.Resultado, error)
}

type Controlador struct {
	servicio   Servicio
	autenticar func(http.Handler) http.Handler
}

func Nuevo(servicio Servicio, autenticar func(http.Handler) http.Handler) *Controlador {
	return &Controlador{servicio: servicio, autenticar: autenticar}
}

func (controlador *Controlador) Rutas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/administracion/retencion/politicas", controlador.listarPoliticas)
	mux.HandleFunc("PUT /api/administracion/retencion/politicas/{tipo}", controlador.aprobarPolitica)
	mux.HandleFunc("GET /api/administracion/retencion/excepciones", controlador.listarExcepciones)
	mux.HandleFunc("POST /api/administracion/retencion/excepciones", controlador.crearExcepcion)
	mux.HandleFunc("DELETE /api/administracion/retencion/excepciones/{id}", controlador.revocarExcepcion)
	mux.HandleFunc("POST /api/administracion/retencion/ejecutar", controlador.ejecutar)
	return ctrlAcceso.Encadenar(
		mux,
		controlador.autenticar,
		ctrlAcceso.RequierePermiso(modeloAcceso.PermisoAdministracionAcceder),
	)
}

type politicaJSON struct {
	Tipo          dominio.Tipo `json:"tipo"`
	PlazoDias     int          `json:"plazo_dias"`
	AprobadaPor   string       `json:"aprobada_por"`
	AprobadaEn    time.Time    `json:"aprobada_en"`
	ActualizadaEn time.Time    `json:"actualizada_en"`
}

type excepcionJSON struct {
	ID           int64        `json:"id"`
	Tipo         dominio.Tipo `json:"tipo"`
	ReferenciaID string       `json:"referencia_id"`
	Motivo       string       `json:"motivo"`
	AprobadaPor  string       `json:"aprobada_por"`
	CreadaEn     time.Time    `json:"creada_en"`
	ExpiraEn     time.Time    `json:"expira_en"`
	RevocadaEn   *time.Time   `json:"revocada_en,omitempty"`
	RevocadaPor  string       `json:"revocada_por,omitempty"`
	Activa       bool         `json:"activa"`
}

type resultadoJSON struct {
	Tipo       dominio.Tipo `json:"tipo"`
	Eliminados int64        `json:"eliminados"`
	Excluidos  int64        `json:"excluidos"`
}

func (controlador *Controlador) listarPoliticas(w http.ResponseWriter, r *http.Request) {
	politicas, err := controlador.servicio.ListarPoliticas(r.Context())
	if err != nil {
		controlador.responderError(w, err)
		return
	}
	respuesta := make([]politicaJSON, 0, len(politicas))
	for _, politica := range politicas {
		respuesta = append(respuesta, presentarPolitica(politica))
	}
	vistaAcceso.EscribirJSON(w, http.StatusOK, map[string]any{"politicas": respuesta})
}

func (controlador *Controlador) aprobarPolitica(w http.ResponseWriter, r *http.Request) {
	var cuerpo struct {
		PlazoDias int `json:"plazo_dias"`
	}
	if !decodificar(w, r, &cuerpo) {
		return
	}
	actor, ok := actorDe(r)
	if !ok {
		controlador.responderError(w, modeloAcceso.ErrNoAutorizado)
		return
	}
	politica, err := controlador.servicio.AprobarPolitica(
		r.Context(), actor, dominio.Tipo(r.PathValue("tipo")), cuerpo.PlazoDias,
	)
	if err != nil {
		controlador.responderError(w, err)
		return
	}
	vistaAcceso.EscribirJSON(w, http.StatusOK, presentarPolitica(*politica))
}

func (controlador *Controlador) listarExcepciones(w http.ResponseWriter, r *http.Request) {
	tipo := dominio.Tipo(strings.TrimSpace(r.URL.Query().Get("tipo")))
	excepciones, err := controlador.servicio.ListarExcepciones(r.Context(), tipo)
	if err != nil {
		controlador.responderError(w, err)
		return
	}
	ahora := time.Now().UTC()
	respuesta := make([]excepcionJSON, 0, len(excepciones))
	for _, excepcion := range excepciones {
		respuesta = append(respuesta, presentarExcepcion(excepcion, ahora))
	}
	vistaAcceso.EscribirJSON(w, http.StatusOK, map[string]any{"excepciones": respuesta})
}

func (controlador *Controlador) crearExcepcion(w http.ResponseWriter, r *http.Request) {
	var cuerpo struct {
		Tipo         dominio.Tipo `json:"tipo"`
		ReferenciaID string       `json:"referencia_id"`
		Motivo       string       `json:"motivo"`
		ExpiraEn     time.Time    `json:"expira_en"`
	}
	if !decodificar(w, r, &cuerpo) {
		return
	}
	actor, ok := actorDe(r)
	if !ok {
		controlador.responderError(w, modeloAcceso.ErrNoAutorizado)
		return
	}
	excepcion, err := controlador.servicio.CrearExcepcion(r.Context(), actor, app.DatosExcepcion{
		Tipo: cuerpo.Tipo, ReferenciaID: cuerpo.ReferenciaID,
		Motivo: cuerpo.Motivo, ExpiraEn: cuerpo.ExpiraEn,
	})
	if err != nil {
		controlador.responderError(w, err)
		return
	}
	vistaAcceso.EscribirJSON(w, http.StatusCreated, presentarExcepcion(*excepcion, time.Now().UTC()))
}

func (controlador *Controlador) revocarExcepcion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		controlador.responderError(w, dominio.ErrExcepcionNoExiste)
		return
	}
	actor, ok := actorDe(r)
	if !ok {
		controlador.responderError(w, modeloAcceso.ErrNoAutorizado)
		return
	}
	if err := controlador.servicio.RevocarExcepcion(r.Context(), actor, id); err != nil {
		controlador.responderError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (controlador *Controlador) ejecutar(w http.ResponseWriter, r *http.Request) {
	var cuerpo struct {
		Tipo dominio.Tipo `json:"tipo"`
	}
	if r.Body != nil && r.ContentLength != 0 && !decodificar(w, r, &cuerpo) {
		return
	}
	actor, ok := actorDe(r)
	if !ok {
		controlador.responderError(w, modeloAcceso.ErrNoAutorizado)
		return
	}
	resultados, err := controlador.servicio.Ejecutar(r.Context(), actor, cuerpo.Tipo)
	if err != nil {
		controlador.responderError(w, err)
		return
	}
	respuesta := make([]resultadoJSON, 0, len(resultados))
	for _, resultado := range resultados {
		respuesta = append(respuesta, resultadoJSON{
			Tipo: resultado.Tipo, Eliminados: resultado.Eliminados, Excluidos: resultado.Excluidos,
		})
	}
	vistaAcceso.EscribirJSON(w, http.StatusOK, map[string]any{"resultados": respuesta})
}

func actorDe(r *http.Request) (app.Actor, bool) {
	usuario := ctrlAcceso.UsuarioDe(r.Context())
	if usuario == nil {
		return app.Actor{}, false
	}
	return app.Actor{ID: usuario.ID, Rol: string(usuario.Rol), IP: ipDe(r)}, true
}

func ipDe(r *http.Request) string {
	if reenviada := r.Header.Get("X-Forwarded-For"); reenviada != "" {
		return strings.TrimSpace(strings.Split(reenviada, ",")[0])
	}
	if real := strings.TrimSpace(r.Header.Get("X-Real-IP")); real != "" {
		return real
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func presentarPolitica(politica dominio.Politica) politicaJSON {
	return politicaJSON{
		Tipo: politica.Tipo, PlazoDias: politica.PlazoDias, AprobadaPor: politica.AprobadaPor,
		AprobadaEn: politica.AprobadaEn, ActualizadaEn: politica.ActualizadaEn,
	}
}

func presentarExcepcion(excepcion dominio.Excepcion, ahora time.Time) excepcionJSON {
	return excepcionJSON{
		ID: excepcion.ID, Tipo: excepcion.Tipo, ReferenciaID: excepcion.ReferenciaID,
		Motivo: excepcion.Motivo, AprobadaPor: excepcion.AprobadaPor,
		CreadaEn: excepcion.CreadaEn, ExpiraEn: excepcion.ExpiraEn,
		RevocadaEn: excepcion.RevocadaEn, RevocadaPor: excepcion.RevocadaPor,
		Activa: excepcion.Activa(ahora),
	}
}

func decodificar(w http.ResponseWriter, r *http.Request, destino any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decodificador := json.NewDecoder(r.Body)
	decodificador.DisallowUnknownFields()
	if err := decodificador.Decode(destino); err != nil {
		escribirInvalido(w)
		return false
	}
	if err := decodificador.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		escribirInvalido(w)
		return false
	}
	return true
}

func escribirInvalido(w http.ResponseWriter) {
	vistaAcceso.EscribirError(w, vistaAcceso.RespuestaError{
		Estado: http.StatusBadRequest, Codigo: "solicitud_invalida",
		Mensaje: "El cuerpo de la solicitud no es válido.",
	})
}

func (controlador *Controlador) responderError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, modeloAcceso.ErrNoAutorizado):
		vistaAcceso.EscribirError(w, vistaAcceso.RespuestaError{
			Estado: http.StatusForbidden, Codigo: "sin_permiso",
			Mensaje: "Tu rol no tiene acceso a esta sección.",
		})
	case errors.Is(err, dominio.ErrExcepcionNoExiste), errors.Is(err, dominio.ErrPoliticaNoExiste):
		vistaAcceso.EscribirError(w, vistaAcceso.RespuestaError{
			Estado: http.StatusNotFound, Codigo: "no_encontrado",
			Mensaje: err.Error(),
		})
	case errors.Is(err, dominio.ErrTipoNoSoportado), errors.Is(err, dominio.ErrPlazoInvalido),
		errors.Is(err, dominio.ErrExcepcionInvalida), errors.Is(err, dominio.ErrActorRequerido):
		vistaAcceso.EscribirError(w, vistaAcceso.RespuestaError{
			Estado: http.StatusUnprocessableEntity, Codigo: "validacion",
			Mensaje: err.Error(),
		})
	default:
		log.Printf("error de retencion: %v", err)
		vistaAcceso.EscribirError(w, vistaAcceso.RespuestaError{
			Estado: http.StatusInternalServerError, Codigo: "error_interno",
			Mensaje: "Ocurrió un error inesperado.",
		})
	}
}
