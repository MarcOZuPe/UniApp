package sesion

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/lib/pq"
)

func TestSiDuplicadoTraduceSoloUnicidad(t *testing.T) {
	duplicado := &pq.Error{Code: codigoUnicoViolado}
	if err := siDuplicado(duplicado, ErrResultadoDuplicado); !errors.Is(err, ErrResultadoDuplicado) {
		t.Fatalf("una clave repetida debe traducirse: %v", err)
	}
	otro := &pq.Error{Code: "23503"}
	if err := siDuplicado(otro, ErrResultadoDuplicado); err != otro {
		t.Fatalf("otro error de Postgres debe pasar tal cual: %v", err)
	}
	comun := errors.New("conexion cerrada")
	if err := siDuplicado(comun, ErrResultadoDuplicado); err != comun {
		t.Fatalf("un error comun debe pasar tal cual: %v", err)
	}
}

func TestNuloSiYEnteroDe(t *testing.T) {
	if nuloSi(10, false) != nil {
		t.Fatal("sin valor debe guardarse NULL")
	}
	if nuloSi(10, true) != 10 {
		t.Fatal("con valor debe guardarse el entero")
	}
	if enteroDe(sql.NullInt64{}) != nil {
		t.Fatal("NULL debe leerse como nil")
	}
	if v := enteroDe(sql.NullInt64{Int64: 30, Valid: true}); v == nil || *v != 30 {
		t.Fatalf("debe leerse 30: %v", v)
	}
}
