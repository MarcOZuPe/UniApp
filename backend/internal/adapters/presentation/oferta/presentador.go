package oferta

import (
	"fmt"
	"net/http"
	"time"

	vistaAcceso "uniapp/internal/adapters/presentation/acceso"
	modelo "uniapp/internal/application/oferta"
)

type SlotJSON struct {
	ID        int64  `json:"id"`
	CursoID   int64  `json:"curso_id,omitempty"`
	Curso     string `json:"curso"`
	DiaSemana int    `json:"dia_semana"`
	Inicio    string `json:"inicio"`
	Fin       string `json:"fin"`
	Zona      string `json:"zona_horaria"`
}

type DisponibilidadJSON struct {
	CupoSemanalMinutos int        `json:"cupo_semanal_minutos"`
	Slots              []SlotJSON `json:"slots"`
}

type ErrorJSON struct {
	Codigo  string            `json:"codigo"`
	Mensaje string            `json:"mensaje"`
	Campos  map[string]string `json:"campos,omitempty"`
}

func PresentarDisponibilidad(cupo modelo.CupoSemanal, slots []modelo.SlotSemanal) DisponibilidadJSON {
	respuesta := DisponibilidadJSON{
		CupoSemanalMinutos: cupo.Minutos,
		Slots:              make([]SlotJSON, 0, len(slots)),
	}
	for _, slot := range slots {
		respuesta.Slots = append(respuesta.Slots, SlotJSON{
			ID: slot.ID, CursoID: slot.CursoID, Curso: slot.Curso,
			DiaSemana: int(slot.DiaSemana),
			Inicio:    formatoHora(slot.Inicio), Fin: formatoHora(slot.Fin),
			Zona: modelo.ZonaHoraria,
		})
	}
	return respuesta
}

func EscribirJSON(w http.ResponseWriter, estado int, valor any) {
	vistaAcceso.EscribirJSON(w, estado, valor)
}

func EscribirError(w http.ResponseWriter, estado int, codigo, mensaje string, campos map[string]string) {
	vistaAcceso.EscribirError(w, vistaAcceso.RespuestaError{
		Estado: estado, Codigo: codigo, Mensaje: mensaje, Campos: campos,
	})
}

func formatoHora(duracion time.Duration) string {
	totalMinutos := int(duracion / time.Minute)
	return fmt.Sprintf("%02d:%02d", totalMinutos/60, totalMinutos%60)
}
