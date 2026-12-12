package sesion

import (
	"context"
	"sync"
	"time"
	acceso "uniapp/internal/domain/acceso"
)

type ProcesadorOutbox struct {
	Repositorio RepositorioOutbox
	Mailer      acceso.Mailer
	Ahora       func() time.Time
	mu          sync.Mutex
	enviados    map[int64]bool
}

// marcarSiNoEnviado registra la entrega despues de enviarla. Un fallo posterior
// al confirmar el lease no debe provocar un segundo correo en el reintento.
func (p *ProcesadorOutbox) marcarSiNoEnviado(id int64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.enviados == nil {
		p.enviados = map[int64]bool{}
	}
	if p.enviados[id] {
		return false
	}
	p.enviados[id] = true
	return true
}

// Un intento SMTP por reclamo. Los reintentos viven en PostgreSQL, no en memoria.
func (p *ProcesadorOutbox) ProcesarUno(ctx context.Context) (bool, error) {
	ahora := time.Now
	if p.Ahora != nil {
		ahora = p.Ahora
	}
	entrega, err := p.Repositorio.Reclamar(ctx, ahora().UTC())
	if err != nil || entrega == nil {
		return false, err
	}
	codigo := ""
	if entrega.Canal == "correo" {
		correo, err := p.Repositorio.CorreoDe(ctx, entrega.DestinatarioID)
		if err != nil || correo == "" {
			codigo = "destinatario_no_disponible"
		} else if p.marcarSiNoEnviado(entrega.ID) {
			envio, cancelar := context.WithTimeout(ctx, 30*time.Second)
			err = p.Mailer.Enviar(envio, acceso.Mensaje{Para: correo, Asunto: entrega.Asunto, Cuerpo: entrega.Cuerpo})
			cancelar()
			if err != nil {
				p.mu.Lock()
				delete(p.enviados, entrega.ID)
				p.mu.Unlock()
				codigo = "proveedor_no_disponible"
			}
		}
	}
	// Un fallo al guardar deja el lease para recuperación; nunca modifica la reserva.
	return true, p.Repositorio.Resolver(ctx, *entrega, ahora().UTC(), codigo)
}
