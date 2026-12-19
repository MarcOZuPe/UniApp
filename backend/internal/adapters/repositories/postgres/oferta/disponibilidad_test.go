package oferta_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	repo "uniapp/internal/adapters/repositories/postgres/oferta"
)

func cursoAprobadoPrueba(t *testing.T, baseDatos *sql.DB, revisorID, nombre string) int64 {
	t.Helper()
	var importacionID, cursoID int64
	if err := baseDatos.QueryRow(
		`INSERT INTO catalogo_importaciones (fuente) VALUES ('prueba') RETURNING id`,
	).Scan(&importacionID); err != nil {
		t.Fatalf("crear importación: %v", err)
	}
	if err := baseDatos.QueryRow(
		`INSERT INTO catalogo_cursos (importacion_id, nombre, grado, estado, revisado_por, revisado_en)
		 VALUES ($1, $2, '5to', 'aprobado', $3, now()) RETURNING id`,
		importacionID, nombre, revisorID,
	).Scan(&cursoID); err != nil {
		t.Fatalf("crear curso aprobado: %v", err)
	}
	return cursoID
}

func TestAgregarSlotsYConsultarDisponibilidad(t *testing.T) {
	baseDatos := baseParaErrores(t)
	tutor := usuarioParaErrores(t, baseDatos, "tutor.disponibilidad@example.test", 3)
	revisor := usuarioParaErrores(t, baseDatos, "coord.disponibilidad@example.test", 4)
	cursoID := cursoAprobadoPrueba(t, baseDatos, revisor, "Matemática básica")
	repositorio := repo.RepositorioPostgres{DB: baseDatos}
	ctx := context.Background()

	slot := func(dia time.Weekday, inicio time.Duration) repo.SlotSemanal {
		return repo.SlotSemanal{
			TutorID: tutor, CursoID: cursoID, DiaSemana: dia,
			Inicio: inicio, Fin: inicio + time.Hour,
		}
	}
	if _, _, err := repositorio.AgregarSlots(ctx, tutor, []repo.SlotSemanal{
		{TutorID: tutor, DiaSemana: time.Monday, Inicio: 9 * time.Hour, Fin: 10 * time.Hour},
	}); !errors.Is(err, repo.ErrCursoObligatorio) {
		t.Fatalf("se esperaba ErrCursoObligatorio, se obtuvo %v", err)
	}
	if _, _, err := repositorio.AgregarSlots(ctx, tutor, []repo.SlotSemanal{
		{TutorID: tutor, CursoID: cursoID + 999, DiaSemana: time.Monday, Inicio: 9 * time.Hour, Fin: 10 * time.Hour},
	}); !errors.Is(err, repo.ErrCursoNoAprobado) {
		t.Fatalf("se esperaba ErrCursoNoAprobado, se obtuvo %v", err)
	}
	cupo, creados, err := repositorio.AgregarSlots(ctx, tutor, []repo.SlotSemanal{slot(time.Monday, 9*time.Hour)})
	if err != nil {
		t.Fatalf("agregar slots: %v", err)
	}
	if cupo.Minutos != repo.CupoSemanalMinimo || len(creados) != 1 || creados[0].ID == 0 ||
		creados[0].CursoID != cursoID || creados[0].Curso != "Matemática básica" {
		t.Fatalf("cupo o slots creados inesperados: %+v %+v", cupo, creados)
	}
	cupo, existentes, err := repositorio.ObtenerDisponibilidad(ctx, tutor)
	if err != nil {
		t.Fatalf("obtener disponibilidad: %v", err)
	}
	if cupo.Minutos != repo.CupoSemanalMinimo || len(existentes) != 1 || existentes[0].DiaSemana != time.Monday ||
		existentes[0].CursoID != cursoID || existentes[0].Curso != "Matemática básica" {
		t.Fatalf("disponibilidad inesperada: %+v %+v", cupo, existentes)
	}
	if _, _, err := repositorio.AgregarSlots(ctx, tutor, []repo.SlotSemanal{slot(time.Monday, 9*time.Hour)}); !errors.Is(err, repo.ErrSolapamiento) {
		t.Fatalf("se esperaba ErrSolapamiento, se obtuvo %v", err)
	}
	if _, _, err := repositorio.AgregarSlots(ctx, tutor, []repo.SlotSemanal{
		slot(time.Monday, 10*time.Hour), slot(time.Monday, 11*time.Hour),
	}); err != nil {
		t.Fatalf("completar cupo: %v", err)
	}
	if _, _, err := repositorio.AgregarSlots(ctx, tutor, []repo.SlotSemanal{slot(time.Monday, 12*time.Hour)}); !errors.Is(err, repo.ErrCapacidadSemanal) {
		t.Fatalf("se esperaba ErrCapacidadSemanal, se obtuvo %v", err)
	}
}
