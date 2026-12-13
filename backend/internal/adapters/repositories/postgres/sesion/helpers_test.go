package sesion

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"testing"
	"time"
)

// uuidPrueba convierte identificadores legibles en UUID válidos y estables.
// La columna sesion_sesiones.reserva_id es UUID desde I19/B-17, por lo que las
// pruebas no pueden usar cadenas arbitrarias como "reserva-i11".
func uuidPrueba(base string) string {
	suma := sha256.Sum256([]byte(base))
	bytes := suma[:16]
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16])
}

const usuarioPruebaSesion = "00000000-0000-4000-8000-000000000001"

// reservaParaSesion crea la reserva mínima que exige la FK de sesion_sesiones
// en las pruebas que aplican todas las migraciones.
func reservaParaSesion(t *testing.T, db *sql.DB, ctx context.Context, reservaID string, inicio time.Time) {
	t.Helper()
	if _, err := db.ExecContext(ctx, `INSERT INTO usuarios
		(id, email, nombre_uso, clave_hash, rol_id)
		VALUES ($1, $2, 'Escolar de prueba', 'hash', 1)
		ON CONFLICT (id) DO NOTHING`,
		usuarioPruebaSesion, "sesion-"+reservaID+"@example.test"); err != nil {
		t.Fatalf("crear usuario de prueba: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO reservas
		(id, escolar_id, tutor_id, tutor_nombre, slot_id, curso, grado, inicio, fin, tema, objetivo)
		VALUES ($1, $2, 'tutor-prueba', 'Tutor de prueba', $3, 'Álgebra', '5to de secundaria', $4, $5,
			'Tema de prueba', 'Objetivo de prueba con longitud suficiente')
		ON CONFLICT (id) DO NOTHING`,
		reservaID, usuarioPruebaSesion, "slot-"+reservaID, inicio, inicio.Add(time.Hour)); err != nil {
		t.Fatalf("crear reserva de prueba: %v", err)
	}
}
