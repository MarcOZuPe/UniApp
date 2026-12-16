package acceso

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

const (
	tipoContenidoJSON    = "application/json; charset=utf-8"
	cabeceraCacheControl = "Cache-Control"
	cabeceraContentType  = "Content-Type"
	valorSinCache        = "no-store"
)

type ErrorJSON struct {
	Codigo  string            `json:"codigo"`
	Mensaje string            `json:"mensaje"`
	Campos  map[string]string `json:"campos,omitempty"`
}

type RespuestaError struct {
	Estado  int
	Codigo  string
	Mensaje string
	Campos  map[string]string
}

func EscribirJSON(writer http.ResponseWriter, codigoEstado int, payload any) {
	if payload == nil {
		writer.Header().Set(cabeceraContentType, tipoContenidoJSON)
		writer.Header().Set(cabeceraCacheControl, valorSinCache)
		writer.WriteHeader(codigoEstado)
		return
	}
	cuerpo, err := json.Marshal(payload)
	if err != nil {
		EscribirJSON(writer, http.StatusInternalServerError, ErrorJSON{
			Codigo: "serializacion", Mensaje: "No se pudo preparar la respuesta.",
		})
		return
	}
	writer.Header().Set(cabeceraContentType, tipoContenidoJSON)
	writer.Header().Set(cabeceraCacheControl, valorSinCache)
	writer.WriteHeader(codigoEstado)
	_, _ = writer.Write(append(cuerpo, '\n'))
}

func EscribirError(writer http.ResponseWriter, detalle RespuestaError) {
	EscribirJSON(writer, detalle.Estado, ErrorJSON{
		Codigo:  detalle.Codigo,
		Mensaje: detalle.Mensaje,
		Campos:  detalle.Campos,
	})
}

// EscribirJSONCacheable publica representaciones que no dependen de la sesión
// y que pueden ser reutilizadas por clientes e intermediarios. El ETag permite
// respuestas condicionales 304 sin volver a transferir el cuerpo.
func EscribirJSONCacheable(
	writer http.ResponseWriter,
	request *http.Request,
	codigoEstado int,
	payload any,
	maxAge int,
) {
	cuerpo, err := json.Marshal(payload)
	if err != nil {
		EscribirError(writer, RespuestaError{
			Estado: http.StatusInternalServerError, Codigo: "serializacion",
			Mensaje: "No se pudo preparar la respuesta.",
		})
		return
	}
	suma := sha256.Sum256(cuerpo)
	etag := `"` + hex.EncodeToString(suma[:16]) + `"`
	if maxAge < 0 {
		maxAge = 0
	}
	writer.Header().Set(cabeceraCacheControl, "public, max-age="+strconv.Itoa(maxAge)+", must-revalidate")
	writer.Header().Set("ETag", etag)
	writer.Header().Set("Vary", "Accept-Encoding")
	if etiquetaCoincide(request.Header.Get("If-None-Match"), etag) {
		writer.WriteHeader(http.StatusNotModified)
		return
	}
	writer.Header().Set(cabeceraContentType, tipoContenidoJSON)
	writer.WriteHeader(codigoEstado)
	_, _ = writer.Write(cuerpo)
}

func etiquetaCoincide(cabecera, etag string) bool {
	etag = strings.TrimPrefix(strings.TrimSpace(etag), "W/")
	for _, valor := range strings.Split(cabecera, ",") {
		valor = strings.TrimPrefix(strings.TrimSpace(valor), "W/")
		if valor == etag || valor == "*" {
			return true
		}
	}
	return false
}
