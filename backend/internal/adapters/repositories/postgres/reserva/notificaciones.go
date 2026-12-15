package reserva

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// I10: llamada exclusivamente antes del commit de una reserva NUEVA de I09.
// No resuelve direcciones ni envía correo dentro de la transacción.
func encolarNotificaciones(ctx context.Context, tx *sql.Tx, id string, r *Reserva, anticipacion time.Duration) error {
	if anticipacion <= 0 {
		anticipacion = 24 * time.Hour
	}
	lima := time.FixedZone("Lima", -5*60*60)
	cuerpo := fmt.Sprintf("Reserva %s. Tutoría de %s: %s (hora de Lima).", id, r.Curso, r.Inicio.In(lima).Format("02/01/2006 15:04"))
	recordatorio := r.Inicio.Add(-anticipacion)
	if recordatorio.Before(r.CreadaEn) {
		recordatorio = r.CreadaEn
	}
	for _, destinatario := range []string{r.EscolarID, r.TutorID} {
		if err := encolarParaDestinatario(ctx, tx, id, r, destinatario, cuerpo, recordatorio); err != nil {
			return err
		}
	}
	return nil
}

func encolarParaDestinatario(
	ctx context.Context,
	tx *sql.Tx,
	id string,
	r *Reserva,
	destinatario, cuerpo string,
	recordatorio time.Time,
) error {
	for _, tipo := range []string{"confirmacion", "recordatorio"} {
		cuando, asunto := r.CreadaEn, "Reserva confirmada"
		if tipo == "recordatorio" {
			if !r.Inicio.After(r.CreadaEn) {
				continue
			}
			cuando, asunto = recordatorio, "Recordatorio de tutoría"
		}
		entrega := datosEntrega{Tipo: tipo, Asunto: asunto, Cuerpo: cuerpo, Cuando: cuando}
		if err := encolarPorCanales(ctx, tx, id, destinatario, entrega); err != nil {
			return err
		}
	}
	return nil
}

type datosEntrega struct {
	Tipo, Asunto, Cuerpo string
	Cuando               time.Time
}

func encolarPorCanales(
	ctx context.Context,
	tx *sql.Tx,
	id, destinatario string,
	entrega datosEntrega,
) error {
	for _, canal := range []string{"interno", "correo"} {
		if _, err := tx.ExecContext(ctx, `INSERT INTO sesion_outbox
      (reserva_id,destinatario_id,tipo,canal,asunto,cuerpo,disponible_en)
      VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (reserva_id,destinatario_id,tipo,canal) DO NOTHING`,
			id, destinatario, entrega.Tipo, canal, entrega.Asunto, entrega.Cuerpo, entrega.Cuando); err != nil {
			return err
		}
	}
	return nil
}
