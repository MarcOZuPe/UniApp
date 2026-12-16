package retencion

import (
	"context"
	"errors"
	"testing"
	"time"

	dominio "uniapp/internal/domain/retencion"
)

const tipoPrueba = dominio.EvidenciasIncidente

type repositorioFalso struct {
	politicas      map[dominio.Tipo]dominio.Politica
	excepciones    []dominio.Excepcion
	excluidos      []string
	corte          time.Time
	claves         []string
	eliminados     int64
	eventos        []dominio.EventoAuditoria
	sinPolitica    bool
	errExcepciones error
	errEjecutar    error
	errAuditoria   error
}

func (r *repositorioFalso) ListarPoliticas(context.Context) ([]dominio.Politica, error) {
	politicas := make([]dominio.Politica, 0, len(r.politicas))
	for _, politica := range r.politicas {
		politicas = append(politicas, politica)
	}
	return politicas, nil
}

func (r *repositorioFalso) Politica(_ context.Context, tipo dominio.Tipo) (*dominio.Politica, error) {
	if r.sinPolitica {
		return nil, dominio.ErrPoliticaNoExiste
	}
	politica, existe := r.politicas[tipo]
	if !existe {
		return nil, dominio.ErrPoliticaNoExiste
	}
	return &politica, nil
}

func (r *repositorioFalso) GuardarPolitica(_ context.Context, politica dominio.Politica) error {
	if r.politicas == nil {
		r.politicas = map[dominio.Tipo]dominio.Politica{}
	}
	r.politicas[politica.Tipo] = politica
	return nil
}

func (r *repositorioFalso) ListarExcepciones(_ context.Context, tipo dominio.Tipo) ([]dominio.Excepcion, error) {
	if r.errExcepciones != nil {
		return nil, r.errExcepciones
	}
	resultado := make([]dominio.Excepcion, 0)
	for _, excepcion := range r.excepciones {
		if tipo == "" || excepcion.Tipo == tipo {
			resultado = append(resultado, excepcion)
		}
	}
	return resultado, nil
}

func (r *repositorioFalso) CrearExcepcion(_ context.Context, excepcion dominio.Excepcion) (*dominio.Excepcion, error) {
	excepcion.ID = int64(len(r.excepciones) + 1)
	r.excepciones = append(r.excepciones, excepcion)
	return &excepcion, nil
}

func (r *repositorioFalso) RevocarExcepcion(_ context.Context, id int64, actorID string, ahora time.Time) error {
	for indice := range r.excepciones {
		if r.excepciones[indice].ID == id {
			r.excepciones[indice].RevocadaEn = &ahora
			r.excepciones[indice].RevocadaPor = actorID
			return nil
		}
	}
	return dominio.ErrExcepcionNoExiste
}

func (r *repositorioFalso) Ejecutar(_ context.Context, tipo dominio.Tipo, corte time.Time, excluir []string) (dominio.Resultado, error) {
	if r.errEjecutar != nil {
		return dominio.Resultado{}, r.errEjecutar
	}
	r.corte = corte
	r.excluidos = append([]string(nil), excluir...)
	return dominio.Resultado{Tipo: tipo, Eliminados: r.eliminados, Claves: r.claves}, nil
}

func (r *repositorioFalso) Registrar(_ context.Context, evento dominio.EventoAuditoria) error {
	if r.errAuditoria != nil {
		return r.errAuditoria
	}
	r.eventos = append(r.eventos, evento)
	return nil
}

type almacenFalso struct{ eliminadas []string }

func (a *almacenFalso) Eliminar(_ context.Context, _ dominio.Tipo, clave string) error {
	a.eliminadas = append(a.eliminadas, clave)
	return nil
}

func nuevoServicioPrueba(repositorio *repositorioFalso, ahora time.Time, almacen *almacenFalso) *Servicio {
	return &Servicio{
		Repositorio: repositorio,
		Almacen:     almacen,
		Auditoria:   repositorio,
		Ahora:       func() time.Time { return ahora },
	}
}

func TestAprobarPoliticaValidaPlazoYRegistraAprobacion(t *testing.T) {
	ahora := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	repositorio := &repositorioFalso{}
	servicio := nuevoServicioPrueba(repositorio, ahora, &almacenFalso{})
	actor := Actor{ID: "admin-1", Rol: "administrador", IP: "127.0.0.1"}

	if _, err := servicio.AprobarPolitica(context.Background(), actor, tipoPrueba, 0); !errors.Is(err, dominio.ErrPlazoInvalido) {
		t.Fatalf("plazo 0 debe rechazarse: %v", err)
	}
	politica, err := servicio.AprobarPolitica(context.Background(), actor, tipoPrueba, 30)
	if err != nil {
		t.Fatal(err)
	}
	if politica.AprobadaPor != "admin-1" || !politica.AprobadaEn.Equal(ahora) || politica.PlazoDias != 30 {
		t.Fatalf("politica inesperada: %+v", politica)
	}
	if len(repositorio.eventos) != 1 || repositorio.eventos[0].Evento != "retencion.politica_aprobada" {
		t.Fatalf("falta auditoria de aprobacion: %+v", repositorio.eventos)
	}
}

func TestExcepcionExigeMotivoYExpira(t *testing.T) {
	ahora := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	repositorio := &repositorioFalso{politicas: map[dominio.Tipo]dominio.Politica{
		tipoPrueba: {Tipo: tipoPrueba, PlazoDias: 30, AprobadaPor: "admin-1", AprobadaEn: ahora},
	}}
	servicio := nuevoServicioPrueba(repositorio, ahora, &almacenFalso{})
	actor := Actor{ID: "admin-1", Rol: "administrador"}

	if _, err := servicio.CrearExcepcion(context.Background(), actor, DatosExcepcion{
		Tipo: tipoPrueba, ReferenciaID: "ev-1", Motivo: "corto", ExpiraEn: ahora.Add(time.Hour),
	}); !errors.Is(err, dominio.ErrExcepcionInvalida) {
		t.Fatalf("un motivo corto debe rechazarse: %v", err)
	}
	if _, err := servicio.CrearExcepcion(context.Background(), actor, DatosExcepcion{
		Tipo: tipoPrueba, ReferenciaID: "ev-1", Motivo: "Investigación interna en curso", ExpiraEn: ahora,
	}); !errors.Is(err, dominio.ErrExcepcionInvalida) {
		t.Fatalf("una excepción sin vigencia futura debe rechazarse: %v", err)
	}
}

func TestEjecutarExcluyeSoloExcepcionesVigentesYBorraArchivos(t *testing.T) {
	ahora := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	revocada := ahora.Add(-time.Hour)
	repositorio := &repositorioFalso{
		politicas: map[dominio.Tipo]dominio.Politica{
			tipoPrueba: {Tipo: tipoPrueba, PlazoDias: 30, AprobadaPor: "admin-1", AprobadaEn: ahora},
		},
		excepciones: []dominio.Excepcion{
			{ID: 1, Tipo: tipoPrueba, ReferenciaID: "ev-vigente", Motivo: "Investigación interna", CreadaEn: ahora, ExpiraEn: ahora.Add(24 * time.Hour)},
			{ID: 2, Tipo: tipoPrueba, ReferenciaID: "ev-vencida", Motivo: "Investigación cerrada", CreadaEn: ahora, ExpiraEn: ahora.Add(-time.Hour)},
			{ID: 3, Tipo: tipoPrueba, ReferenciaID: "ev-revocada", Motivo: "Investigación revocada", CreadaEn: ahora, ExpiraEn: ahora.Add(time.Hour), RevocadaEn: &revocada},
		},
		eliminados: 4,
		claves:     []string{"archivo-1", "archivo-2"},
	}
	almacen := &almacenFalso{}
	servicio := nuevoServicioPrueba(repositorio, ahora, almacen)

	resultados, err := servicio.Ejecutar(context.Background(), Actor{ID: "admin-1", Rol: "administrador"}, tipoPrueba)
	if err != nil {
		t.Fatal(err)
	}
	if len(resultados) != 1 || resultados[0].Eliminados != 4 {
		t.Fatalf("resultado inesperado: %+v", resultados)
	}
	if len(repositorio.excluidos) != 1 || repositorio.excluidos[0] != "ev-vigente" {
		t.Fatalf("solo debía excluirse la excepción vigente: %v", repositorio.excluidos)
	}
	esperadoCorte := ahora.AddDate(0, 0, -30)
	if !repositorio.corte.Equal(esperadoCorte) {
		t.Fatalf("corte=%v, esperado %v", repositorio.corte, esperadoCorte)
	}
	if len(almacen.eliminadas) != 2 {
		t.Fatalf("debían borrarse 2 archivos: %v", almacen.eliminadas)
	}
	evento := repositorio.eventos[len(repositorio.eventos)-1]
	if evento.Evento != "retencion.ejecutada" || evento.ActorRol != "administrador" {
		t.Fatalf("auditoria inesperada: %+v", evento)
	}
}

func TestEjecutarSinPoliticaAprobadaFalla(t *testing.T) {
	ahora := time.Now().UTC()
	repositorio := &repositorioFalso{sinPolitica: true}
	servicio := nuevoServicioPrueba(repositorio, ahora, &almacenFalso{})
	if _, err := servicio.Ejecutar(context.Background(), Actor{ID: "admin-1", Rol: "administrador"}, tipoPrueba); !errors.Is(err, dominio.ErrPoliticaNoExiste) {
		t.Fatalf("una ejecución sin política debe fallar: %v", err)
	}
}

func TestEjecutarErroresDePoliticaExcepcionesYAuditoria(t *testing.T) {
	ahora := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	actor := Actor{ID: "admin-1", Rol: "administrador"}
	casos := []struct {
		nombre string
		repo   *repositorioFalso
		espera error
	}{
		{
			nombre: "plazo invalido",
			repo: &repositorioFalso{politicas: map[dominio.Tipo]dominio.Politica{
				tipoPrueba: {Tipo: tipoPrueba, PlazoDias: 0},
			}},
			espera: dominio.ErrPlazoInvalido,
		},
		{
			nombre: "error de excepciones",
			repo: &repositorioFalso{
				politicas: map[dominio.Tipo]dominio.Politica{
					tipoPrueba: {Tipo: tipoPrueba, PlazoDias: 30},
				},
				errExcepciones: errors.New("excepciones caidas"),
			},
			espera: nil,
		},
		{
			nombre: "error de ejecucion",
			repo: &repositorioFalso{
				politicas: map[dominio.Tipo]dominio.Politica{
					tipoPrueba: {Tipo: tipoPrueba, PlazoDias: 30},
				},
				errEjecutar: errors.New("borrado caido"),
			},
			espera: nil,
		},
		{
			nombre: "error de auditoria",
			repo: &repositorioFalso{
				politicas: map[dominio.Tipo]dominio.Politica{
					tipoPrueba: {Tipo: tipoPrueba, PlazoDias: 30},
				},
				errAuditoria: errors.New("auditoria caida"),
			},
			espera: nil,
		},
	}
	for _, caso := range casos {
		servicio := nuevoServicioPrueba(caso.repo, ahora, &almacenFalso{})
		_, err := servicio.Ejecutar(context.Background(), actor, tipoPrueba)
		if err == nil {
			t.Fatalf("%s: debe fallar", caso.nombre)
		}
		if caso.espera != nil && !errors.Is(err, caso.espera) {
			t.Fatalf("%s: esperaba %v, se obtuvo %v", caso.nombre, caso.espera, err)
		}
	}
}
