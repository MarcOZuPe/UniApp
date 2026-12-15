package reserva

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	modeloAcceso "uniapp/internal/domain/acceso"
)

type Servicio struct {
	repositorio  Repositorio
	oferta       PuertoOferta
	autorizacion PuertoAutorizacion
	almacen      Almacen
	analizador   Analizador
	limites      Limites
	ahora        func() time.Time
}

type PuertoAutorizacion interface {
	AutorizacionVigente(ctx context.Context, escolarID string) (bool, error)
}

type Dependencias struct {
	Repositorio  Repositorio
	Oferta       PuertoOferta
	Autorizacion PuertoAutorizacion
	Almacen      Almacen
	Analizador   Analizador
	Limites      Limites
}

func NuevoServicio(dependencias Dependencias) *Servicio {
	limites := dependencias.Limites
	if limites.MaxFuturas == 0 && limites.MaxPorCursoSemana == 0 {
		limites = LimitesPorDefecto
	}
	analizador := dependencias.Analizador
	if analizador == nil {
		analizador = AnalizadorNoDisponible{}
	}
	autorizacion := dependencias.Autorizacion
	if autorizacion == nil {
		autorizacion = autorizacionNula{}
	}
	return &Servicio{
		repositorio:  dependencias.Repositorio,
		oferta:       dependencias.Oferta,
		autorizacion: autorizacion,
		almacen:      dependencias.Almacen,
		analizador:   analizador,
		limites:      limites,
		ahora:        func() time.Time { return time.Now().UTC() },
	}
}

type autorizacionNula struct{}

func (autorizacionNula) AutorizacionVigente(context.Context, string) (bool, error) {
	return false, nil
}

func (s *Servicio) FijarReloj(f func() time.Time) { s.ahora = f }

func (s *Servicio) Ahora() time.Time { return s.ahora().UTC() }

func (s *Servicio) AutorizacionVigente(ctx context.Context, escolarID string) (bool, error) {
	if strings.TrimSpace(escolarID) == "" {
		return false, ErrNoAutorizado
	}
	return s.autorizacion.AutorizacionVigente(ctx, escolarID)
}

func (s *Servicio) Slots(ctx context.Context) ([]Disposicion, error) {
	slots, err := s.oferta.Slots(ctx)
	if err != nil {
		return nil, err
	}
	ahora := s.Ahora()
	disposiciones := make([]Disposicion, 0, len(slots))
	validos := make([]string, 0, len(slots))
	for _, slot := range slots {
		if MotivoPorTiempo(slot, ahora) == "" {
			validos = append(validos, slot.ID)
		}
	}
	ocupados := map[string]bool{}
	if len(validos) > 0 {
		ocupados, err = s.repositorio.SlotsTomados(ctx, validos)
		if err != nil {
			return nil, err
		}
	}
	for _, slot := range slots {
		motivo := MotivoPorTiempo(slot, ahora)
		if motivo == "" && ocupados[slot.ID] {
			motivo = ErrSlotOcupado.Error()
		}
		disposiciones = append(disposiciones, Disposicion{Slot: slot, Motivo: motivo})
	}
	return disposiciones, nil
}

func (s *Servicio) Reservar(ctx context.Context, escolarID string, datos DatosReserva) (*Reserva, bool, error) {
	if strings.TrimSpace(escolarID) == "" {
		return nil, false, ErrNoAutorizado
	}
	autorizado, err := s.autorizacion.AutorizacionVigente(ctx, escolarID)
	if err != nil {
		return nil, false, err
	}
	if !autorizado {
		return nil, false, ErrSinAutorizacion
	}
	slot, err := s.slotElegido(ctx, datos.SlotID)
	if err != nil {
		return nil, false, err
	}
	reserva, err := NuevaReserva(escolarID, datos, slot, s.Ahora())
	if err != nil {
		return nil, false, err
	}
	if reserva.ClaveIdempotencia != "" {
		guardada, err := s.repositorio.PorClaveIdempotencia(ctx, escolarID, reserva.ClaveIdempotencia)
		switch {
		case err == nil:
			if !MismosDatos(guardada, reserva) {
				return nil, false, ErrIdempotenciaConflicto
			}
			return guardada, false, nil
		case !errors.Is(err, ErrReservaNoEncontrada):
			return nil, false, err
		}
	}
	// Volver a comprobar justo antes de confirmar reduce la ventana de carrera
	// con una revocacion concurrente de la autorizacion.
	autorizado, err = s.autorizacion.AutorizacionVigente(ctx, escolarID)
	if err != nil {
		return nil, false, err
	}
	if !autorizado {
		return nil, false, ErrSinAutorizacion
	}
	return s.repositorio.ReservarTransaccional(ctx, reserva, s.limites)
}

func (s *Servicio) slotElegido(ctx context.Context, slotID string) (Slot, error) {
	if slotID == "" {
		return Slot{}, ErrValidacion{Campos: map[string]string{"slot_id": "elige un horario disponible"}}
	}
	return s.oferta.SlotPorID(ctx, slotID)
}

func (s *Servicio) ReservaDe(ctx context.Context, id, escolarID string) (*Reserva, error) {
	reserva, err := s.repositorio.PorID(ctx, id)
	if err != nil {
		return nil, err
	}
	if reserva.EscolarID != escolarID {
		return nil, ErrNoAutorizado
	}
	return reserva, nil
}

func (s *Servicio) ReservasDe(ctx context.Context, escolarID string) ([]Reserva, error) {
	return s.repositorio.PorEscolar(ctx, escolarID)
}

// Cancelar deja la reserva en estado cancelada y guarda el evento en el historial.
// Solo los participantes pueden cancelar y siempre antes de que empiece la sesión.
func (s *Servicio) Cancelar(ctx context.Context, usuarioID string, rol modeloAcceso.Rol, reservaID, motivo string) (*Reserva, error) {
	reserva, err := s.reservaVisible(ctx, reservaID, usuarioID, rol)
	if err != nil {
		return nil, err
	}
	if err := reserva.Cancelar(motivo, s.ahora()); err != nil {
		return nil, err
	}
	return s.repositorio.CancelarTransaccional(ctx, reserva.ID, usuarioID, motivo, s.ahora())
}

// Reprogramar mueve la reserva a otro horario conservando su identidad y su historial.
func (s *Servicio) Reprogramar(ctx context.Context, usuarioID string, rol modeloAcceso.Rol, reservaID, nuevoSlotID, motivo string) (*Reserva, error) {
	reserva, err := s.reservaVisible(ctx, reservaID, usuarioID, rol)
	if err != nil {
		return nil, err
	}
	slot, err := s.oferta.SlotPorID(ctx, nuevoSlotID)
	if err != nil {
		return nil, err
	}
	if err := reserva.Reprogramar(slot, s.ahora()); err != nil {
		return nil, err
	}
	return s.repositorio.ReprogramarTransaccional(ctx, reserva.ID, slot, usuarioID, motivo, s.ahora())
}

// Historial devuelve los cambios de estado de la reserva para los participantes.
func (s *Servicio) Historial(ctx context.Context, usuarioID string, rol modeloAcceso.Rol, reservaID string) ([]EventoHistorial, error) {
	if _, err := s.reservaVisible(ctx, reservaID, usuarioID, rol); err != nil {
		return nil, err
	}
	return s.repositorio.HistorialDe(ctx, reservaID)
}

func (s *Servicio) Adjuntar(ctx context.Context, usuarioID string, reservaID, nombre string, contenido []byte) (*Adjunto, error) {
	reserva, err := s.repositorio.PorID(ctx, reservaID)
	if err != nil {
		return nil, err
	}
	if reserva.EscolarID != usuarioID {
		return nil, ErrNoAutorizado
	}
	if s.almacen == nil {
		return nil, ErrAlmacen
	}
	total, err := s.repositorio.ContarAdjuntos(ctx, reservaID)
	if err != nil {
		return nil, err
	}
	if total >= MaxAdjuntos {
		return nil, ErrAdjuntosLlenos
	}
	if err := ValidarEntradaAdjunto(nombre, int64(len(contenido))); err != nil {
		return nil, err
	}
	tipo := TipoDetectado(contenido)
	if _, permitido := ExtensionPermitida(tipo); !permitido {
		return nil, ErrAdjuntoInvalido
	}
	clave, err := nuevaClaveAlmacen()
	if err != nil {
		return nil, err
	}
	if err := s.almacen.Guardar(ctx, clave, contenido); err != nil {
		return nil, ErrAlmacen
	}
	estado, motivo, errAnalisis := s.analizador.Analizar(nombre, tipo, contenido)
	if errors.Is(errAnalisis, ErrAnalisisNoDisponible) {
		estado = AdjuntoEnCuarentena
	} else if errAnalisis != nil {
		estado, motivo = AdjuntoEnCuarentena, "pendiente de análisis: "+errAnalisis.Error()
	}
	adjunto, err := NuevoAdjunto(DatosAdjunto{
		Nombre: nombre, Tipo: tipo, TamanoBytes: int64(len(contenido)),
		Huella: HuellaAdjunto(contenido), ClaveAlmacenamiento: clave,
		Estado: estado, Motivo: motivo, Ahora: s.Ahora(),
	})
	if err != nil {
		_ = s.almacen.Eliminar(ctx, clave)
		return nil, err
	}
	guardado, err := s.repositorio.AgregarAdjuntoConLimite(ctx, reservaID, adjunto, MaxAdjuntos)
	if err != nil {
		_ = s.almacen.Eliminar(ctx, clave)
		return nil, err
	}
	if guardado.ClaveAlmacenamiento != clave {
		// Ya existia un adjunto identico: se conserva el original.
		_ = s.almacen.Eliminar(ctx, clave)
	}
	if guardado.Estado == AdjuntoRechazado {
		_ = s.almacen.Eliminar(ctx, guardado.ClaveAlmacenamiento)
		guardado.ClaveAlmacenamiento = ""
	}
	return guardado, nil
}

func (s *Servicio) AdjuntosDe(ctx context.Context, usuarioID string, rol modeloAcceso.Rol, reservaID string) ([]Adjunto, error) {
	reserva, err := s.reservaVisible(ctx, reservaID, usuarioID, rol)
	if err != nil {
		return nil, err
	}
	return s.repositorio.AdjuntosDe(ctx, reserva.ID)
}

func (s *Servicio) AbrirAdjunto(ctx context.Context, usuarioID string, rol modeloAcceso.Rol, reservaID, adjuntoID string) (*Adjunto, []byte, error) {
	reserva, err := s.reservaVisible(ctx, reservaID, usuarioID, rol)
	if err != nil {
		return nil, nil, err
	}
	adjunto, err := s.repositorio.AdjuntoPorID(ctx, reserva.ID, adjuntoID)
	if err != nil {
		return nil, nil, err
	}
	switch adjunto.Estado {
	case AdjuntoEnCuarentena:
		return nil, nil, ErrAdjuntoEnCuarentena
	case AdjuntoRechazado:
		return nil, nil, ErrAdjuntoRechazado
	}
	if s.almacen == nil {
		return nil, nil, ErrAlmacen
	}
	contenido, err := s.almacen.Leer(ctx, adjunto.ClaveAlmacenamiento)
	if err != nil {
		return nil, nil, ErrAlmacen
	}
	return adjunto, contenido, nil
}

func (s *Servicio) reservaVisible(ctx context.Context, reservaID, usuarioID string, rol modeloAcceso.Rol) (*Reserva, error) {
	reserva, err := s.repositorio.PorID(ctx, reservaID)
	if err != nil {
		return nil, err
	}
	if reserva.EscolarID == usuarioID || reserva.TutorID == usuarioID || rol.EsCoordinacion() {
		return reserva, nil
	}
	return nil, ErrNoAutorizado
}

func nuevaClaveAlmacen() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", ErrAlmacen
	}
	return hex.EncodeToString(bytes), nil
}
