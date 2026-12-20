package migrations

import (
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"
)

func archivosDeMigracion(t *testing.T) []string {
	t.Helper()
	entradas, err := fs.ReadDir(FS, ".")
	if err != nil {
		t.Fatalf("no se pudo leer el FS embebido: %v", err)
	}
	nombres := make([]string, 0, len(entradas))
	for _, entrada := range entradas {
		nombres = append(nombres, entrada.Name())
	}
	return nombres
}

// F-22: el prefijo numérico debe ser único para que el orden sea determinista.
func TestF22PrefijosDeMigracionUnicos(t *testing.T) {
	vistos := map[string]string{}
	for _, nombre := range archivosDeMigracion(t) {
		if !strings.HasSuffix(nombre, ".up.sql") {
			continue
		}
		prefijo := strings.SplitN(nombre, "_", 2)[0]
		if anterior, existe := vistos[prefijo]; existe {
			t.Fatalf("F-22: prefijo %q duplicado en %q y %q", prefijo, anterior, nombre)
		}
		vistos[prefijo] = nombre
	}
}

func TestNombresAnterioresDeMigracionesSonValidos(t *testing.T) {
	for actual, anteriores := range nombresAnteriores {
		if _, err := fs.Stat(FS, actual); err != nil {
			t.Fatalf("la migración actual %q no existe en el FS embebido: %v", actual, err)
		}
		for _, anterior := range anteriores {
			if _, err := fs.Stat(FS, anterior); err == nil {
				t.Fatalf("el nombre anterior %q sigue embebido junto a %q", anterior, actual)
			}
		}
	}
}

// B-17: sesion_sesiones.reserva_id debe ser UUID con FK a reservas, igual que
// sesion_outbox, para no necesitar casts TEXT ni aceptar referencias rotas.
func TestB17SesionReservaIDDebeSerUUIDConFK(t *testing.T) {
	contenido, err := fs.ReadFile(FS, "005_sesion.up.sql")
	if err != nil {
		t.Fatalf("no se pudo leer la migración de sesiones: %v", err)
	}
	definicionValida := regexp.MustCompile(
		`(?is)reserva_id\s+UUID\s+NOT NULL[^,]*REFERENCES\s+reservas\s*\(\s*id\s*\)`,
	)
	if !definicionValida.Match(contenido) {
		t.Fatalf(
			"B-17: sesion_sesiones.reserva_id debe declararse UUID NOT NULL REFERENCES reservas(id); se encontró %q",
			lineaDe(string(contenido), "reserva_id"),
		)
	}
}

func lineaDe(contenido, fragmento string) string {
	for _, linea := range strings.Split(contenido, "\n") {
		if strings.Contains(linea, fragmento) {
			return strings.TrimSpace(linea)
		}
	}
	return ""
}

// B-19: el pool de conexiones solo fija el máximo abierto; sin máximo de
// inactivas ni caducidad las conexiones quedan retenidas indefinidamente.
func TestB19PoolDebeConfigurarInactivasYCaducidad(t *testing.T) {
	contenido, err := os.ReadFile("db.go")
	if err != nil {
		t.Fatalf("no se pudo leer db.go: %v", err)
	}
	codigo := string(contenido)
	for _, ajuste := range []string{
		"SetMaxIdleConns",
		"SetConnMaxIdleTime",
		"SetConnMaxLifetime",
	} {
		if !strings.Contains(codigo, ajuste) {
			t.Fatalf("B-19: la configuración del pool no llama a %s", ajuste)
		}
	}
}

// I19: la retención arranca con plazos aprobados y una bitácora que admite la
// categoría y el actor del job.
func TestI19RetencionConPlazosAprobadosYAuditoria(t *testing.T) {
	contenido, err := fs.ReadFile(FS, "022_retencion.up.sql")
	if err != nil {
		t.Fatalf("no se pudo leer la migración de retención: %v", err)
	}
	sql := string(contenido)
	for _, fragmento := range []string{
		"CREATE TABLE retencion_politicas",
		"CREATE TABLE retencion_excepciones",
		"'evidencias_incidente', 365",
		"'adjuntos_reserva', 180",
		"'documentos_tutor', 365",
		"'sesiones_expiradas', 30",
		"'retencion'",
		"'sistema'",
	} {
		if !strings.Contains(sql, fragmento) {
			t.Fatalf("I19: falta %q en la migración de retención", fragmento)
		}
	}
}

func TestCatalogoSinteticoNoSeSiembraEnLasMigraciones(t *testing.T) {
	contenido008, err := fs.ReadFile(FS, "008_catalogo.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, prohibido := range []string{
		"sintetico: fixture inicial I07",
		"Matemática básica",
		"Colegio Sintético",
	} {
		if strings.Contains(string(contenido008), prohibido) {
			t.Fatalf("008_catalogo no debe sembrar datos sintéticos (%q)", prohibido)
		}
	}
	contenido025, err := fs.ReadFile(FS, "025_limpiar_catalogo_sintetico.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(contenido025), "DELETE FROM catalogo_importaciones") ||
		!strings.Contains(string(contenido025), "sintetico: fixture inicial I07") {
		t.Fatalf("025 debe limpiar el catálogo sintético de bases existentes")
	}
}
