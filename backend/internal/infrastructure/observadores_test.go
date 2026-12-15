package infra

import (
	"context"
	"errors"
	"testing"

	modelo "uniapp/internal/domain/acceso"
)

type mailerObservador struct {
	mensajes []modelo.Mensaje
	err      error
}

func (m *mailerObservador) Enviar(_ context.Context, mensaje modelo.Mensaje) error {
	m.mensajes = append(m.mensajes, mensaje)
	return m.err
}

func TestObservadoresDeCorreo(t *testing.T) {
	mailer := &mailerObservador{}
	evento := modelo.Event{Payload: map[string]any{
		"email": "a@example.test", "token": "token-1",
		"escolar_nombre": "Escolar", "apoderado_nombre": "Apoderado",
	}}
	observadores := []modelo.Observador{
		NuevoCorreoRecuperacion(mailer, "http://localhost"),
		NuevoCorreoConfirmacion(mailer, "http://localhost"),
		NuevoCorreoCambioClave(mailer),
		NuevoCorreoVinculacion(mailer, "http://localhost"),
	}
	for _, observador := range observadores {
		if observador.ID() == "" {
			t.Fatal("el observador debe tener ID")
		}
		observador.Actualizar(evento)
	}
	if len(mailer.mensajes) != 4 {
		t.Fatalf("esperaba 4 correos, se enviaron %d", len(mailer.mensajes))
	}
	mailer.err = errors.New("smtp caido")
	for _, observador := range observadores {
		observador.Actualizar(evento)
	}
}
