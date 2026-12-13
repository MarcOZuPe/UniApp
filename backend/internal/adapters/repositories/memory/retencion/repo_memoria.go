package retencion

import (
	"context"
	"sort"
	"sync"
	"time"

	dominio "uniapp/internal/domain/retencion"
)

type RepositorioMemoria struct {
	mu          sync.Mutex
	politicas   map[dominio.Tipo]dominio.Politica
	excepciones []dominio.Excepcion
	eventos     []dominio.EventoAuditoria
	secuencia   int64
}

func NuevoRepositorioMemoria() *RepositorioMemoria {
	return &RepositorioMemoria{politicas: map[dominio.Tipo]dominio.Politica{}}
}

func (repositorio *RepositorioMemoria) ListarPoliticas(context.Context) ([]dominio.Politica, error) {
	repositorio.mu.Lock()
	defer repositorio.mu.Unlock()
	politicas := make([]dominio.Politica, 0, len(repositorio.politicas))
	for _, politica := range repositorio.politicas {
		politicas = append(politicas, politica)
	}
	sort.Slice(politicas, func(i, j int) bool { return politicas[i].Tipo < politicas[j].Tipo })
	return politicas, nil
}

func (repositorio *RepositorioMemoria) Politica(_ context.Context, tipo dominio.Tipo) (*dominio.Politica, error) {
	repositorio.mu.Lock()
	defer repositorio.mu.Unlock()
	politica, existe := repositorio.politicas[tipo]
	if !existe {
		return nil, dominio.ErrPoliticaNoExiste
	}
	copia := politica
	return &copia, nil
}

func (repositorio *RepositorioMemoria) GuardarPolitica(_ context.Context, politica dominio.Politica) error {
	repositorio.mu.Lock()
	defer repositorio.mu.Unlock()
	repositorio.politicas[politica.Tipo] = politica
	return nil
}

func (repositorio *RepositorioMemoria) ListarExcepciones(_ context.Context, tipo dominio.Tipo) ([]dominio.Excepcion, error) {
	repositorio.mu.Lock()
	defer repositorio.mu.Unlock()
	excepciones := make([]dominio.Excepcion, 0)
	for _, excepcion := range repositorio.excepciones {
		if tipo == "" || excepcion.Tipo == tipo {
			excepciones = append(excepciones, excepcion)
		}
	}
	return excepciones, nil
}

func (repositorio *RepositorioMemoria) CrearExcepcion(_ context.Context, excepcion dominio.Excepcion) (*dominio.Excepcion, error) {
	repositorio.mu.Lock()
	defer repositorio.mu.Unlock()
	repositorio.secuencia++
	excepcion.ID = repositorio.secuencia
	repositorio.excepciones = append(repositorio.excepciones, excepcion)
	copia := excepcion
	return &copia, nil
}

func (repositorio *RepositorioMemoria) RevocarExcepcion(
	_ context.Context,
	id int64,
	actorID string,
	ahora time.Time,
) error {
	repositorio.mu.Lock()
	defer repositorio.mu.Unlock()
	for indice := range repositorio.excepciones {
		if repositorio.excepciones[indice].ID != id {
			continue
		}
		if repositorio.excepciones[indice].RevocadaEn != nil {
			return dominio.ErrExcepcionNoExiste
		}
		momento := ahora.UTC()
		repositorio.excepciones[indice].RevocadaEn = &momento
		repositorio.excepciones[indice].RevocadaPor = actorID
		return nil
	}
	return dominio.ErrExcepcionNoExiste
}

// Ejecutar no tiene datos históricos propios en memoria: los repositorios de
// cada flujo son los dueños de sus filas. Devuelve un resultado vacío para que
// las pruebas de servicio puedan usar este repositorio sin efectos externos.
func (repositorio *RepositorioMemoria) Ejecutar(
	_ context.Context,
	tipo dominio.Tipo,
	_ time.Time,
	excluir []string,
) (dominio.Resultado, error) {
	return dominio.Resultado{Tipo: tipo, Excluidos: int64(len(excluir))}, nil
}

func (repositorio *RepositorioMemoria) Registrar(_ context.Context, evento dominio.EventoAuditoria) error {
	repositorio.mu.Lock()
	defer repositorio.mu.Unlock()
	repositorio.eventos = append(repositorio.eventos, evento)
	return nil
}

func (repositorio *RepositorioMemoria) Eventos() []dominio.EventoAuditoria {
	repositorio.mu.Lock()
	defer repositorio.mu.Unlock()
	copia := make([]dominio.EventoAuditoria, len(repositorio.eventos))
	copy(copia, repositorio.eventos)
	return copia
}
