package lockout

import (
	"context"
	"sync"
	"time"
)

const (
	maxFallos           = 5
	ventanaBloqueo      = 15 * time.Minute
	maxFallosPorIP      = 5
	ventanaBloqueoPorIP = 15 * time.Minute
	maxEntradasMemoria  = 10000
	intervaloLimpieza   = time.Minute
)

type registroFallos struct {
	intentos int
	ultimo   time.Time
	hasta    time.Time
}

// Memoria implementa LockoutManager para un único proceso. En producción debe
// sustituirse por una implementación distribuida.
type Memoria struct {
	mu             sync.Mutex
	fallos         map[string]*registroFallos
	ahora          func() time.Time
	maxFallos      int
	ventanaBloqueo time.Duration
	maxEntradas    int
	ultimaLimpieza time.Time
}

func NuevaMemoria() *Memoria {
	return NuevaMemoriaConReloj(func() time.Time { return time.Now().UTC() })
}

func NuevaMemoriaConReloj(ahora func() time.Time) *Memoria {
	return nuevaMemoria(ahora, maxFallos, ventanaBloqueo)
}

// NuevaMemoriaPorIP usa un límite más amplio que el bloqueo por cuenta para
// frenar password spraying desde una misma IP.
func NuevaMemoriaPorIP() *Memoria {
	return NuevaMemoriaPorIPConReloj(func() time.Time { return time.Now().UTC() })
}

func NuevaMemoriaPorIPConReloj(ahora func() time.Time) *Memoria {
	return nuevaMemoria(ahora, maxFallosPorIP, ventanaBloqueoPorIP)
}

func nuevaMemoria(ahora func() time.Time, maximoFallos int, ventana time.Duration) *Memoria {
	if ahora == nil {
		ahora = func() time.Time { return time.Now().UTC() }
	}
	if maximoFallos <= 0 {
		maximoFallos = maxFallosPorIP
	}
	if ventana <= 0 {
		ventana = ventanaBloqueo
	}
	return &Memoria{
		fallos:         map[string]*registroFallos{},
		ahora:          ahora,
		maxFallos:      maximoFallos,
		ventanaBloqueo: ventana,
		maxEntradas:    maxEntradasMemoria,
	}
}

func (m *Memoria) EstaBloqueado(_ context.Context, clave string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	registro := m.fallos[clave]
	return registro != nil && m.ahora().Before(registro.hasta), nil
}

func (m *Memoria) RegistrarFallo(_ context.Context, clave string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	ahora := m.ahora()
	m.limpiarOportunista(ahora)
	registro := m.fallos[clave]
	if registro == nil {
		if len(m.fallos) >= m.maxEntradas {
			m.evictarMasAntiguo()
		}
		registro = &registroFallos{}
		m.fallos[clave] = registro
	} else if m.conteoVencidoCon(registro, ahora) {
		registro.intentos = 0
		registro.hasta = time.Time{}
	}
	registro.intentos++
	registro.ultimo = ahora
	if registro.intentos >= m.maxFallos {
		registro.hasta = ahora.Add(m.ventanaBloqueo)
	}
	return nil
}

func (m *Memoria) LimpiarFallos(_ context.Context, clave string) error {
	m.mu.Lock()
	delete(m.fallos, clave)
	m.mu.Unlock()
	return nil
}

func (m *Memoria) limpiarOportunista(ahora time.Time) {
	if !m.ultimaLimpieza.IsZero() && ahora.Sub(m.ultimaLimpieza) < intervaloLimpieza {
		return
	}
	for clave, registro := range m.fallos {
		if m.conteoVencidoCon(registro, ahora) {
			delete(m.fallos, clave)
		}
	}
	m.ultimaLimpieza = ahora
}

func (m *Memoria) evictarMasAntiguo() {
	var claveMasAntigua string
	var ultimoMasAntiguo time.Time
	primero := true
	for clave, registro := range m.fallos {
		if primero || registro.ultimo.Before(ultimoMasAntiguo) {
			claveMasAntigua = clave
			ultimoMasAntiguo = registro.ultimo
			primero = false
		}
	}
	if !primero {
		delete(m.fallos, claveMasAntigua)
	}
}

func (m *Memoria) conteoVencidoCon(registro *registroFallos, ahora time.Time) bool {
	if registro == nil {
		return true
	}
	if registro.intentos >= m.maxFallos {
		return !ahora.Before(registro.hasta)
	}
	return ahora.Sub(registro.ultimo) > m.ventanaBloqueo
}
