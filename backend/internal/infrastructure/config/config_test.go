package config

import (
	"os"
	"path/filepath"
	"testing"
)

func limpiarEntorno(t *testing.T) {
	t.Helper()
	for _, clave := range []string{
		"DATABASE_URL", "FRONTEND_ORIGIN", "APP_ENV", "COOKIE_SECURE",
		"SEED_SYNTHETIC", "SEED_PASSWORD", "SMTP_PASSWORD", "SMTP_PASSWORD_FILE",
		"ADMIN_EMAIL", "ADMIN_INITIAL_PASSWORD", "ADMIN_INITIAL_PASSWORD_FILE",
		"PORT", "SWAGGER_PORT", "TUTOR_EMAIL_DOMAIN", "TUTOR_DOCUMENTS_DIR",
		"RESERVA_ATTACHMENTS_DIR", "INCIDENT_EVIDENCE_DIR", "RESERVA_ATTACHMENTS_SCAN",
		"SMTP_HOST", "SMTP_PORT", "SMTP_USER", "SMTP_FROM",
	} {
		t.Setenv(clave, "")
	}
}

func entornoMinimo(t *testing.T) {
	t.Helper()
	limpiarEntorno(t)
	t.Setenv("DATABASE_URL", "postgres://localhost:5432/uniapp?sslmode=disable")
	t.Setenv("FRONTEND_ORIGIN", "https://app.uni.edu.pe")
}

// F-05: con APP_ENV=prod no deberían aceptarse semillas sintéticas ni cookies sin Secure.
func TestF05ProduccionRechazaSemillasYCookiesInseguras(t *testing.T) {
	entornoMinimo(t)
	t.Setenv("APP_ENV", "prod")
	t.Setenv("SESSION_SECRET", "secreto-de-sesion-de-produccion-con-32-caracteres")
	t.Setenv("SEED_SYNTHETIC", "true")
	t.Setenv("SEED_PASSWORD", "clave-conocida")
	t.Setenv("COOKIE_SECURE", "false")
	if _, err := Cargar(); err == nil {
		t.Fatal("F-05: producción no debe aceptar SEED_SYNTHETIC=true")
	}
	entornoMinimo(t)
	t.Setenv("APP_ENV", "prod")
	t.Setenv("SESSION_SECRET", "secreto-de-sesion-de-produccion-con-32-caracteres")
	t.Setenv("SEED_SYNTHETIC", "false")
	t.Setenv("COOKIE_SECURE", "false")
	if configuracion, err := Cargar(); err != nil || configuracion.SembrarSintetico {
		t.Fatalf("producción sin semilla debe cargar sin datos sintéticos: %+v %v", configuracion, err)
	}
}

func TestCargaAdministradorInicialDesdeEntornoYArchivo(t *testing.T) {
	entornoMinimo(t)
	t.Setenv("ADMIN_EMAIL", "  Admin@Example.Test  ")
	t.Setenv("ADMIN_INITIAL_PASSWORD", "Clave-Administrador-2026!")
	configuracion, err := Cargar()
	if err != nil {
		t.Fatalf("Cargar: %v", err)
	}
	if configuracion.EmailAdministrador != "admin@example.test" || configuracion.ClaveAdministradorInicial != "Clave-Administrador-2026!" {
		t.Fatalf("administrador por entorno inesperado: %q", configuracion.EmailAdministrador)
	}

	entornoMinimo(t)
	archivo := filepath.Join(t.TempDir(), "admin-pass.txt")
	if err := os.WriteFile(archivo, []byte("Clave-Desde-Archivo-2026!\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ADMIN_EMAIL", "admin2@example.test")
	t.Setenv("ADMIN_INITIAL_PASSWORD_FILE", archivo)
	configuracion, err = Cargar()
	if err != nil {
		t.Fatalf("Cargar con archivo: %v", err)
	}
	if configuracion.ClaveAdministradorInicial != "Clave-Desde-Archivo-2026!" {
		t.Fatalf("clave desde archivo inesperada: %q", configuracion.ClaveAdministradorInicial)
	}

	entornoMinimo(t)
	t.Setenv("ADMIN_INITIAL_PASSWORD_FILE", filepath.Join(t.TempDir(), "no-existe.txt"))
	if _, err := Cargar(); err == nil {
		t.Fatal("un ADMIN_INITIAL_PASSWORD_FILE inexistente debe reportar error")
	}
}

// F-23: un booleano de entorno inválido no debe convertirse silenciosamente en false.
func TestF23BooleanosInvalidosNoSeIgnoran(t *testing.T) {
	entornoMinimo(t)
	t.Setenv("COOKIE_SECURE", "sí")
	if _, err := Cargar(); err == nil {
		t.Fatal("F-23: COOKIE_SECURE inválido debe reportarse, no convertirse a false")
	}
}
