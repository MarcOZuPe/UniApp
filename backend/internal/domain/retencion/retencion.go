package retencion

import (
	"context"
	"errors"
	"time"
)

// Tipo identifica un conjunto de datos sujeto a una politica de retencion.
type Tipo string

const (
	EvidenciasIncidente Tipo = "evidencias_incidente"
	AdjuntosReserva     Tipo = "adjuntos_reserva"
	DocumentosTutor     Tipo = "documentos_tutor"
	SesionesExpiradas   Tipo = "sesiones_expiradas"
)

var tiposSoportados = []Tipo{EvidenciasIncidente, AdjuntosReserva, DocumentosTutor, SesionesExpiradas}

func Tipos() []Tipo {
	copia := make([]Tipo, len(tiposSoportados))
	copy(copia, tiposSoportados)
	return copia
}

func TipoValido(tipo Tipo) bool {
	for _, candidato := range tiposSoportados {
		if candidato == tipo {
			return true
		}
	}
	return false
}

var (
	ErrTipoNoSoportado   = errors.New("tipo de dato no soportado para retencion")
	ErrPlazoInvalido     = errors.New("el plazo de retencion debe estar entre 1 y 3650 dias")
	ErrActorRequerido    = errors.New("la operacion de retencion requiere un actor identificado")
	ErrExcepcionInvalida = errors.New("la excepcion de retencion no es valida")
	ErrExcepcionNoExiste = errors.New("la excepcion de retencion no existe o ya fue revocada")
	ErrPoliticaNoExiste  = errors.New("el tipo no tiene una politica de retencion aprobada")
	ErrOperacionInvalida = errors.New("operacion de retencion invalida")
)

// Politica es el plazo aprobado para un tipo de dato. La aprobacion queda
// registrada con actor y fecha; no se acepta un plazo sin aprobacion.
type Politica struct {
	Tipo          Tipo
	PlazoDias     int
	AprobadaPor   string
	AprobadaEn    time.Time
	ActualizadaEn time.Time
}

// Excepcion conserva un registro mas alla del plazo aprobado. Toda excepcion
// exige motivo, referencia y fecha de expiracion, y su creacion/revocacion se
// audita.
type Excepcion struct {
	ID           int64
	Tipo         Tipo
	ReferenciaID string
	Motivo       string
	AprobadaPor  string
	CreadaEn     time.Time
	ExpiraEn     time.Time
	RevocadaEn   *time.Time
	RevocadaPor  string
}

func (e Excepcion) Activa(ahora time.Time) bool {
	return e.RevocadaEn == nil && ahora.Before(e.ExpiraEn)
}

// Resultado describe lo eliminado por una ejecucion de retencion.
type Resultado struct {
	Tipo       Tipo
	Eliminados int64
	Claves     []string
	Excluidos  int64
}

// EventoAuditoria se registra en la bitacora inmutable de seguridad.
type EventoAuditoria struct {
	Evento   string
	ActorID  string
	ActorRol string
	IP       string
	Detalle  map[string]any
}

type Repositorio interface {
	ListarPoliticas(ctx context.Context) ([]Politica, error)
	Politica(ctx context.Context, tipo Tipo) (*Politica, error)
	GuardarPolitica(ctx context.Context, politica Politica) error

	ListarExcepciones(ctx context.Context, tipo Tipo) ([]Excepcion, error)
	CrearExcepcion(ctx context.Context, excepcion Excepcion) (*Excepcion, error)
	RevocarExcepcion(ctx context.Context, id int64, actorID string, ahora time.Time) error

	// Ejecutar elimina los datos anteriores al corte, excepto las referencias
	// protegidas por una excepcion vigente. Devuelve los contadores y las claves
	// de almacenamiento que el servicio debe borrar del disco.
	Ejecutar(ctx context.Context, tipo Tipo, corte time.Time, excluir []string) (Resultado, error)
}

type Auditoria interface {
	Registrar(ctx context.Context, evento EventoAuditoria) error
}

// Almacen borra los archivos asociados a una clave. El tipo permite enrutar a
// los directorios de evidencias, adjuntos o documentos.
type Almacen interface {
	Eliminar(ctx context.Context, tipo Tipo, clave string) error
}
