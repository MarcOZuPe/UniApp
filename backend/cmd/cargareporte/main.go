// Command cargareporte mide la carga y la latencia del reporte de minutos de
// I18 contra una base Postgres real, y deja una huella del reporte para
// comprobar que un respaldo restaurado entrega exactamente lo mismo (I23).
//
// Usa los mismos casos de uso y adaptadores que la API (composition root),
// sin pasar por HTTP: lo que se mide es la generacion del reporte, la
// exportacion a CSV/PDF y el registro de la constancia.
//
//	DATABASE_URL=... go run ./cmd/cargareporte -accion sembrar -sesiones 500
//	DATABASE_URL=... go run ./cmd/cargareporte -accion medir -repeticiones 30 -concurrencia 1,4
//	DATABASE_URL=... go run ./cmd/cargareporte -accion huella
//
// Solo escribe datos sinteticos marcados con el prefijo i23 y en el periodo
// de marzo de 2030, que no se cruza con datos reales ni con la semilla.
package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	presentacion "uniapp/internal/adapters/presentation/sesion"
	sesionMemoria "uniapp/internal/adapters/repositories/memory/sesion"
	accesoRepo "uniapp/internal/adapters/repositories/postgres/acceso"
	sesionRepo "uniapp/internal/adapters/repositories/postgres/sesion"
	modeloAcceso "uniapp/internal/application/acceso"
	modelo "uniapp/internal/application/sesion"
	"uniapp/migrations"
)

const (
	// Clave fija y publica: solo seudonimiza datos sinteticos de la prueba.
	claveSeudonimoCarga = "uniapp-i23-carga-solo-datos-sinteticos"
	coordinadorCarga    = "00000000-0000-4000-8000-0000000c0023"
	prefijoSesion       = "i23-s-"
	idReporteHuella     = "rep-i23-huella"
	tutoresCarga        = 20
	escolaresCarga      = 150
)

var (
	// Periodo de la carga en hora de Lima (UTC-5): 1 al 31 de marzo de 2030.
	desdeCarga = time.Date(2030, 3, 1, 5, 0, 0, 0, time.UTC)
	hastaCarga = time.Date(2030, 3, 31, 5, 0, 0, 0, time.UTC)
	// Momento fijo de lectura: todas las sesiones ya terminaron.
	ahoraCarga = time.Date(2030, 4, 2, 15, 0, 0, 0, time.UTC)
)

func main() {
	accion := flag.String("accion", "medir", "sembrar | medir | huella")
	sesiones := flag.Int("sesiones", 500, "sesiones sinteticas a sembrar (sembrar)")
	repeticiones := flag.Int("repeticiones", 30, "reportes por formato y nivel de concurrencia (medir)")
	concurrencia := flag.String("concurrencia", "1,4", "niveles de concurrencia separados por coma (medir)")
	calentamiento := flag.Int("calentamiento", 3, "reportes descartados antes de medir (medir)")
	registrar := flag.Bool("registrar", true, "guardar la constancia de cada reporte, como la API (medir)")
	flag.Parse()

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		salir(errors.New("DATABASE_URL no definida"))
	}
	ctx := context.Background()
	db, err := migrations.Abrir(url)
	if err != nil {
		salir(err)
	}
	defer db.Close()
	if err := migrations.Migrar(ctx, db, migrations.FS); err != nil {
		salir(fmt.Errorf("migraciones: %w", err))
	}

	switch *accion {
	case "sembrar":
		err = sembrar(ctx, db, *sesiones)
	case "medir":
		var niveles []int
		if niveles, err = enteros(*concurrencia); err == nil {
			err = medir(ctx, db, os.Stdout, *repeticiones, *calentamiento, niveles, *registrar)
		}
	case "huella":
		err = huella(ctx, db, os.Stdout)
	default:
		err = fmt.Errorf("accion desconocida %q", *accion)
	}
	if err != nil {
		salir(err)
	}
}

func salir(err error) {
	fmt.Fprintln(os.Stderr, "cargareporte:", err)
	os.Exit(1)
}

// --- composicion (igual que cmd/api/reporte.go) ---

type nombresDeAcceso struct {
	repositorio accesoRepo.RepositorioPostgres
}

func (n nombresDeAcceso) NombreDe(ctx context.Context, usuarioID string) (string, error) {
	usuario, err := n.repositorio.UsuarioPorID(ctx, usuarioID)
	if errors.Is(err, modeloAcceso.ErrNoEncontrado) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return usuario.NombreUso, nil
}

func servicioMinutos(db *sql.DB) modelo.ServicioMinutos {
	return modelo.ServicioMinutos{
		Sesiones: sesionRepo.RepositorioPostgres{DB: db},
		Minutos:  sesionRepo.RepositorioMinutosPostgres{DB: db},
		Reservas: sesionMemoria.NuevasCancelacionesFijas(),
	}
}

func servicioReporte(db *sql.DB, nuevoID func() (string, error)) (modelo.ServicioReporte, error) {
	seudonimos, err := modelo.NuevoSeudonimizador([]byte(claveSeudonimoCarga))
	if err != nil {
		return modelo.ServicioReporte{}, err
	}
	return modelo.ServicioReporte{
		Reportes:   sesionRepo.RepositorioReportesPostgres{DB: db},
		Minutos:    servicioMinutos(db),
		Nombres:    nombresDeAcceso{repositorio: accesoRepo.RepositorioPostgres{DB: db}},
		Seudonimos: seudonimos,
		NuevoID:    nuevoID,
	}, nil
}

// --- sembrar ---

func uuidSintetico(tipo, n int) string {
	return fmt.Sprintf("00000000-0000-4000-8%03d-%012d", tipo, n)
}

// sembrar crea sesiones terminadas con asistencia y minutos repartidos asi:
// 7 de cada 10 verificadas, 2 propuestas y 1 sin minutos (asistencia parcial).
// Es idempotente: si la sesion ya existe, la salta.
func sembrar(ctx context.Context, db *sql.DB, total int) error {
	if total < 1 {
		return errors.New("-sesiones debe ser mayor que 0")
	}
	sesiones := sesionRepo.RepositorioPostgres{DB: db}
	minutos := servicioMinutos(db)
	inicioCarga := time.Now()
	creadas := 0
	for i := 0; i < total; i++ {
		creada, err := sembrarSesion(ctx, sesiones, minutos, i)
		if err != nil {
			return err
		}
		if creada {
			creadas++
		}
	}
	fmt.Printf("sembrar: %d sesiones nuevas (de %d pedidas) en %s\n", creadas, total, time.Since(inicioCarga).Round(time.Millisecond))
	return nil
}

func sembrarSesion(
	ctx context.Context,
	sesiones sesionRepo.RepositorioPostgres,
	minutos modelo.ServicioMinutos,
	i int,
) (bool, error) {
	id := fmt.Sprintf("%s%05d", prefijoSesion, i)
	if _, err := sesiones.SesionPorID(ctx, id); err == nil {
		return false, nil
	}
	tutor := uuidSintetico(1, i%tutoresCarga)
	escolar := uuidSintetico(2, i%escolaresCarga)
	// 30 dias x 10 franjas de 1 hora (8:00 a 17:00 de Lima).
	dia, franja := (i/10)%30, i%10
	inicio := desdeCarga.AddDate(0, 0, dia).Add(time.Duration(8+franja) * time.Hour)
	sesion, err := modelo.NuevaSesion(id, "i23-r-"+id[len(prefijoSesion):], tutor, escolar, inicio, inicio.Add(modelo.DuracionSesion))
	if err != nil {
		return false, fmt.Errorf("%s: %w", id, err)
	}
	if err := sesiones.CrearSesion(ctx, sesion); err != nil {
		return false, fmt.Errorf("%s: %w", id, err)
	}
	if _, err := sesiones.DeclararAsistencia(ctx, id, tutor, inicio.Add(2*time.Minute)); err != nil {
		return false, fmt.Errorf("%s asistencia tutor: %w", id, err)
	}
	if i%10 == 9 {
		return true, nil // sin asistencia del escolar: no hay minutos
	}
	if _, err := sesiones.DeclararAsistencia(ctx, id, escolar, inicio.Add(3*time.Minute)); err != nil {
		return false, fmt.Errorf("%s asistencia escolar: %w", id, err)
	}
	fin := inicio.Add(modelo.DuracionSesion)
	if _, err := minutos.Proponer(ctx, id, tutor, 40+i%21, fin.Add(10*time.Minute)); err != nil {
		return false, fmt.Errorf("%s proponer: %w", id, err)
	}
	if i%10 < 7 {
		if _, err := minutos.Aprobar(ctx, id, coordinadorCarga, fin.Add(time.Hour)); err != nil {
			return false, fmt.Errorf("%s aprobar: %w", id, err)
		}
	}
	return true, nil
}

// --- medir ---

type medicion struct {
	generar, exportar, registrar, total time.Duration
	filas, bytes                        int
}

func medir(ctx context.Context, db *sql.DB, w io.Writer, repeticiones, calentamiento int, niveles []int, registrar bool) error {
	if repeticiones < 1 {
		return errors.New("-repeticiones debe ser mayor que 0")
	}
	servicio, err := servicioReporte(db, nil)
	if err != nil {
		return err
	}
	filtro, err := modelo.NuevoFiltroReporte(desdeCarga, hastaCarga, "")
	if err != nil {
		return err
	}
	if err := ambiente(ctx, db, w); err != nil {
		return err
	}
	escribirCabeceraMedicion(w, repeticiones, calentamiento, registrar)
	opciones := opcionesMedicion{repeticiones: repeticiones, calentamiento: calentamiento, niveles: niveles, registrar: registrar}
	for _, formato := range []modelo.FormatoReporte{modelo.FormatoCSV, modelo.FormatoPDF} {
		if err := medirFormato(ctx, w, servicio, filtro, formato, opciones); err != nil {
			return err
		}
	}
	return nil
}

func escribirCabeceraMedicion(w io.Writer, repeticiones, calentamiento int, registrar bool) {
	fmt.Fprintf(w, "\nPeriodo %s a %s (todos los tutores) · %d reportes por fila · %d de calentamiento · constancia: %v\n\n",
		desdeCarga.Format("2006-01-02"), hastaCarga.Format("2006-01-02"), repeticiones, calentamiento, registrar)
	fmt.Fprintln(w, "| Formato | Concurrencia | Filas | Tamaño | Generar p50 | Exportar p50 | Constancia p50 | Total p50 | Total p95 | Total máx | Reportes/s |")
	fmt.Fprintln(w, "|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|")
}

type opcionesMedicion struct {
	repeticiones, calentamiento int
	niveles                     []int
	registrar                   bool
}

func medirFormato(
	ctx context.Context,
	w io.Writer,
	servicio modelo.ServicioReporte,
	filtro modelo.FiltroReporte,
	formato modelo.FormatoReporte,
	opciones opcionesMedicion,
) error {
	exportador, err := presentacion.ExportadorPara(formato)
	if err != nil {
		return err
	}
	una := func() (medicion, error) {
		return medirUna(ctx, servicio, exportador, filtro, formato, opciones.registrar)
	}
	for i := 0; i < opciones.calentamiento; i++ {
		if _, err := una(); err != nil {
			return err
		}
	}
	for _, nivel := range opciones.niveles {
		resultados, duracion, err := enParalelo(opciones.repeticiones, nivel, una)
		if err != nil {
			return err
		}
		escribirFilaMedicion(w, formato, nivel, resultados, duracion)
	}
	return nil
}

func medirUna(
	ctx context.Context,
	servicio modelo.ServicioReporte,
	exportador modelo.ExportadorReporte,
	filtro modelo.FiltroReporte,
	formato modelo.FormatoReporte,
	registrar bool,
) (medicion, error) {
	var m medicion
	t0 := time.Now()
	reporte, err := servicio.Generar(ctx, filtro, coordinadorCarga, ahoraCarga)
	if err != nil {
		return m, err
	}
	t1 := time.Now()
	contenido, err := exportador.Exportar(reporte)
	if err != nil {
		return m, err
	}
	t2 := time.Now()
	if registrar {
		if _, err := servicio.RegistrarDescarga(ctx, reporte, formato, contenido); err != nil {
			return m, err
		}
	}
	t3 := time.Now()
	m = medicion{generar: t1.Sub(t0), exportar: t2.Sub(t1), registrar: t3.Sub(t2), total: t3.Sub(t0),
		filas: len(reporte.Filas), bytes: len(contenido)}
	return m, nil
}

func escribirFilaMedicion(w io.Writer, formato modelo.FormatoReporte, nivel int, resultados []medicion, duracion time.Duration) {
	fmt.Fprintf(w, "| %s | %d | %d | %s | %s | %s | %s | %s | %s | %s | %.1f |\n",
		strings.ToUpper(string(formato)), nivel, resultados[0].filas, tamano(resultados[0].bytes),
		ms(percentil(resultados, 50, func(m medicion) time.Duration { return m.generar })),
		ms(percentil(resultados, 50, func(m medicion) time.Duration { return m.exportar })),
		ms(percentil(resultados, 50, func(m medicion) time.Duration { return m.registrar })),
		ms(percentil(resultados, 50, func(m medicion) time.Duration { return m.total })),
		ms(percentil(resultados, 95, func(m medicion) time.Duration { return m.total })),
		ms(percentil(resultados, 100, func(m medicion) time.Duration { return m.total })),
		float64(len(resultados))/duracion.Seconds())
}

// enParalelo ejecuta n veces la funcion repartida entre nivel trabajadores.
func enParalelo(n, nivel int, una func() (medicion, error)) ([]medicion, time.Duration, error) {
	if nivel < 1 {
		return nil, 0, errors.New("la concurrencia debe ser mayor que 0")
	}
	trabajos := make(chan struct{}, n)
	for i := 0; i < n; i++ {
		trabajos <- struct{}{}
	}
	close(trabajos)
	var (
		mu         sync.Mutex
		resultados = make([]medicion, 0, n)
		primero    error
		grupo      sync.WaitGroup
	)
	inicio := time.Now()
	for t := 0; t < nivel; t++ {
		grupo.Add(1)
		go func() {
			defer grupo.Done()
			for range trabajos {
				m, err := una()
				mu.Lock()
				if err != nil && primero == nil {
					primero = err
				}
				if err == nil {
					resultados = append(resultados, m)
				}
				mu.Unlock()
			}
		}()
	}
	grupo.Wait()
	return resultados, time.Since(inicio), primero
}

// percentil usa el metodo del rango mas cercano (sin interpolar).
func percentil(datos []medicion, p int, campo func(medicion) time.Duration) time.Duration {
	valores := make([]time.Duration, len(datos))
	for i, d := range datos {
		valores[i] = campo(d)
	}
	sort.Slice(valores, func(i, j int) bool { return valores[i] < valores[j] })
	rango := (p*len(valores) + 99) / 100
	if rango < 1 {
		rango = 1
	}
	return valores[rango-1]
}

func ms(d time.Duration) string { return fmt.Sprintf("%.1f ms", float64(d.Microseconds())/1000) }

func tamano(b int) string {
	if b >= 1024 {
		return fmt.Sprintf("%.1f KiB", float64(b)/1024)
	}
	return fmt.Sprintf("%d B", b)
}

func ambiente(ctx context.Context, db *sql.DB, w io.Writer) error {
	var version string
	if err := db.QueryRowContext(ctx, `SHOW server_version`).Scan(&version); err != nil {
		return err
	}
	fmt.Fprintf(w, "Ambiente: %s %s/%s, %d CPU visibles, PostgreSQL %s, fecha %s\n",
		runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), version, time.Now().Format(time.RFC3339))
	conteos, err := conteoTablas(ctx, db)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "Datos: %s\n", conteos)
	return nil
}

// --- huella ---

var tablasConteo = []string{
	"usuarios", "reservas", "sesion_sesiones", "sesion_asistencias",
	"sesion_minutos", "sesion_minutos_auditoria", "sesion_reportes",
}

func conteoTablas(ctx context.Context, db *sql.DB) (string, error) {
	partes := make([]string, 0, len(tablasConteo))
	for _, tabla := range tablasConteo {
		var n int
		// Los nombres salen de la lista fija de arriba, no del usuario.
		if err := db.QueryRowContext(ctx, `SELECT count(*) FROM `+tabla).Scan(&n); err != nil {
			return "", fmt.Errorf("contar %s: %w", tabla, err)
		}
		partes = append(partes, fmt.Sprintf("%s=%d", tabla, n))
	}
	return strings.Join(partes, " "), nil
}

// huella imprime el conteo de tablas y el SHA-256 del reporte CSV y PDF del
// periodo de carga generados con ID y hora fijos. Dos bases con los mismos
// datos producen exactamente las mismas lineas; no registra constancia.
func huella(ctx context.Context, db *sql.DB, w io.Writer) error {
	servicio, err := servicioReporte(db, func() (string, error) { return idReporteHuella, nil })
	if err != nil {
		return err
	}
	filtro, err := modelo.NuevoFiltroReporte(desdeCarga, hastaCarga, "")
	if err != nil {
		return err
	}
	conteos, err := conteoTablas(ctx, db)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "tablas", conteos)
	reporte, err := servicio.Generar(ctx, filtro, coordinadorCarga, ahoraCarga)
	if err != nil {
		return err
	}
	for _, formato := range []modelo.FormatoReporte{modelo.FormatoCSV, modelo.FormatoPDF} {
		exportador, err := presentacion.ExportadorPara(formato)
		if err != nil {
			return err
		}
		contenido, err := exportador.Exportar(reporte)
		if err != nil {
			return err
		}
		suma := sha256.Sum256(contenido)
		fmt.Fprintf(w, "reporte_%s filas=%d sha256=%s\n", formato, len(reporte.Filas), hex.EncodeToString(suma[:]))
	}
	return nil
}

func enteros(lista string) ([]int, error) {
	var salida []int
	for _, parte := range strings.Split(lista, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(parte))
		if err != nil || n < 1 {
			return nil, fmt.Errorf("concurrencia invalida %q", parte)
		}
		salida = append(salida, n)
	}
	return salida, nil
}
