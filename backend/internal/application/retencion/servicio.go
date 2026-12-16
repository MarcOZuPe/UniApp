package retencion

import (
	"context"
	"fmt"
	"strings"
	"time"

	dominio "uniapp/internal/domain/retencion"
)

const (
	maxPlazoDias         = 3650
	maxDuracionExcepcion = 3650 * 24 * time.Hour
)

// Actor identifica a quien aprueba una politica, crea una excepcion o dispara
// una ejecucion. El job programado usa Rol "sistema" y ActorID vacio.
type Actor struct {
	ID  string
	Rol string
	IP  string
}

func (actor Actor) esSistema() bool {
	return strings.TrimSpace(actor.Rol) == "sistema" && strings.TrimSpace(actor.ID) == ""
}

func (actor Actor) valido() bool {
	return strings.TrimSpace(actor.ID) != "" || actor.esSistema()
}

func (actor Actor) rol() string {
	if strings.TrimSpace(actor.Rol) == "" {
		return "administrador"
	}
	return strings.TrimSpace(actor.Rol)
}

type Servicio struct {
	Repositorio dominio.Repositorio
	Almacen     dominio.Almacen
	Auditoria   dominio.Auditoria
	Ahora       func() time.Time
}

func (servicio *Servicio) ahora() time.Time {
	if servicio.Ahora != nil {
		return servicio.Ahora().UTC()
	}
	return time.Now().UTC()
}

func (servicio *Servicio) ListarPoliticas(ctx context.Context) ([]dominio.Politica, error) {
	return servicio.Repositorio.ListarPoliticas(ctx)
}

// AprobarPolitica fija el plazo aprobado por un administrador. No existe una
// operacion para borrar la aprobacion: cambiarla exige una nueva aprobacion
// auditada.
func (servicio *Servicio) AprobarPolitica(
	ctx context.Context,
	actor Actor,
	tipo dominio.Tipo,
	plazoDias int,
) (*dominio.Politica, error) {
	if !actor.valido() || actor.esSistema() {
		return nil, dominio.ErrActorRequerido
	}
	if !dominio.TipoValido(tipo) {
		return nil, dominio.ErrTipoNoSoportado
	}
	if plazoDias < 1 || plazoDias > maxPlazoDias {
		return nil, dominio.ErrPlazoInvalido
	}
	ahora := servicio.ahora()
	politica := dominio.Politica{
		Tipo:          tipo,
		PlazoDias:     plazoDias,
		AprobadaPor:   strings.TrimSpace(actor.ID),
		AprobadaEn:    ahora,
		ActualizadaEn: ahora,
	}
	if err := servicio.Repositorio.GuardarPolitica(ctx, politica); err != nil {
		return nil, err
	}
	if err := servicio.auditar(ctx, actor, "retencion.politica_aprobada", map[string]any{
		"tipo":       string(tipo),
		"plazo_dias": plazoDias,
	}); err != nil {
		return nil, err
	}
	return &politica, nil
}

func (servicio *Servicio) ListarExcepciones(
	ctx context.Context,
	tipo dominio.Tipo,
) ([]dominio.Excepcion, error) {
	if tipo != "" && !dominio.TipoValido(tipo) {
		return nil, dominio.ErrTipoNoSoportado
	}
	return servicio.Repositorio.ListarExcepciones(ctx, tipo)
}

type DatosExcepcion struct {
	Tipo         dominio.Tipo
	ReferenciaID string
	Motivo       string
	ExpiraEn     time.Time
}

// CrearExcepcion protege una referencia concreta del job. El motivo y el actor
// quedan en la bitacora; la excepcion vence automaticamente.
func (servicio *Servicio) CrearExcepcion(
	ctx context.Context,
	actor Actor,
	datos DatosExcepcion,
) (*dominio.Excepcion, error) {
	if !actor.valido() || actor.esSistema() {
		return nil, dominio.ErrActorRequerido
	}
	if !dominio.TipoValido(datos.Tipo) {
		return nil, dominio.ErrTipoNoSoportado
	}
	if _, err := servicio.Repositorio.Politica(ctx, datos.Tipo); err != nil {
		return nil, err
	}
	referencia := strings.TrimSpace(datos.ReferenciaID)
	motivo := strings.TrimSpace(datos.Motivo)
	if referencia == "" || len([]rune(motivo)) < 10 || len([]rune(motivo)) > 500 {
		return nil, dominio.ErrExcepcionInvalida
	}
	ahora := servicio.ahora()
	if !datos.ExpiraEn.After(ahora) || datos.ExpiraEn.After(ahora.Add(maxDuracionExcepcion)) {
		return nil, dominio.ErrExcepcionInvalida
	}
	excepcion, err := servicio.Repositorio.CrearExcepcion(ctx, dominio.Excepcion{
		Tipo:         datos.Tipo,
		ReferenciaID: referencia,
		Motivo:       motivo,
		AprobadaPor:  strings.TrimSpace(actor.ID),
		CreadaEn:     ahora,
		ExpiraEn:     datos.ExpiraEn.UTC(),
	})
	if err != nil {
		return nil, err
	}
	if err := servicio.auditar(ctx, actor, "retencion.excepcion_creada", map[string]any{
		"tipo":          string(datos.Tipo),
		"referencia_id": referencia,
		"motivo":        motivo,
		"expira_en":     datos.ExpiraEn.UTC().Format(time.RFC3339),
	}); err != nil {
		return nil, err
	}
	return excepcion, nil
}

func (servicio *Servicio) RevocarExcepcion(
	ctx context.Context,
	actor Actor,
	id int64,
) error {
	if !actor.valido() || actor.esSistema() {
		return dominio.ErrActorRequerido
	}
	if id <= 0 {
		return dominio.ErrExcepcionNoExiste
	}
	ahora := servicio.ahora()
	if err := servicio.Repositorio.RevocarExcepcion(ctx, id, strings.TrimSpace(actor.ID), ahora); err != nil {
		return err
	}
	return servicio.auditar(ctx, actor, "retencion.excepcion_revocada", map[string]any{
		"excepcion_id": id,
	})
}

// Ejecutar aplica todas las politicas (o solo una) y devuelve el detalle de lo
// eliminado. Las excepciones vigentes se excluyen de cada tipo.
func (servicio *Servicio) Ejecutar(
	ctx context.Context,
	actor Actor,
	tipo dominio.Tipo,
) ([]dominio.Resultado, error) {
	if !actor.valido() {
		return nil, dominio.ErrActorRequerido
	}
	tipos := dominio.Tipos()
	if tipo != "" {
		if !dominio.TipoValido(tipo) {
			return nil, dominio.ErrTipoNoSoportado
		}
		tipos = []dominio.Tipo{tipo}
	}
	ahora := servicio.ahora()
	resultados := make([]dominio.Resultado, 0, len(tipos))
	for _, tipoActual := range tipos {
		resultado, err := servicio.ejecutarTipo(ctx, actor, tipoActual, ahora)
		if err != nil {
			return resultados, err
		}
		resultados = append(resultados, resultado)
	}
	return resultados, nil
}

func (servicio *Servicio) ejecutarTipo(
	ctx context.Context,
	actor Actor,
	tipoActual dominio.Tipo,
	ahora time.Time,
) (dominio.Resultado, error) {
	politica, err := servicio.Repositorio.Politica(ctx, tipoActual)
	if err != nil {
		return dominio.Resultado{}, fmt.Errorf("%s: %w", tipoActual, err)
	}
	if politica.PlazoDias < 1 {
		return dominio.Resultado{}, fmt.Errorf("%s: %w", tipoActual, dominio.ErrPlazoInvalido)
	}
	excepciones, err := servicio.Repositorio.ListarExcepciones(ctx, tipoActual)
	if err != nil {
		return dominio.Resultado{}, err
	}
	excluir := make([]string, 0, len(excepciones))
	for _, excepcion := range excepciones {
		if excepcion.Activa(ahora) {
			excluir = append(excluir, excepcion.ReferenciaID)
		}
	}
	corte := ahora.AddDate(0, 0, -politica.PlazoDias)
	resultado, err := servicio.Repositorio.Ejecutar(ctx, tipoActual, corte, excluir)
	if err != nil {
		return dominio.Resultado{}, err
	}
	resultado.Excluidos = int64(len(excluir))
	servicio.eliminarArchivos(ctx, tipoActual, resultado.Claves)
	resultado.Claves = nil
	if err := servicio.auditar(ctx, actor, "retencion.ejecutada", map[string]any{
		"tipo":       string(tipoActual),
		"corte":      corte.Format(time.RFC3339),
		"eliminados": resultado.Eliminados,
		"excluidos":  resultado.Excluidos,
		"plazo_dias": politica.PlazoDias,
	}); err != nil {
		return dominio.Resultado{}, err
	}
	return resultado, nil
}

func (servicio *Servicio) eliminarArchivos(ctx context.Context, tipo dominio.Tipo, claves []string) {
	if servicio.Almacen == nil {
		return
	}
	for _, clave := range claves {
		if strings.TrimSpace(clave) == "" {
			continue
		}
		// El archivo ya puede no existir; el borrado es idempotente y no debe
		// impedir que continue la retencion del resto.
		_ = servicio.Almacen.Eliminar(ctx, tipo, clave)
	}
}

func (servicio *Servicio) auditar(ctx context.Context, actor Actor, evento string, detalle map[string]any) error {
	if servicio.Auditoria == nil {
		return nil
	}
	if err := servicio.Auditoria.Registrar(ctx, dominio.EventoAuditoria{
		Evento:   evento,
		ActorID:  strings.TrimSpace(actor.ID),
		ActorRol: actor.rol(),
		IP:       strings.TrimSpace(actor.IP),
		Detalle:  detalle,
	}); err != nil {
		return fmt.Errorf("auditar %s: %w", evento, err)
	}
	return nil
}
