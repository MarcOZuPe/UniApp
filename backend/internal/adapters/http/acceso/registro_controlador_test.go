package acceso

import (
	"context"
	"net/http"
	"testing"
)

func TestRegistroPublicoDevuelveRespuestaGenericaSinEnumerar(t *testing.T) {
	entorno := nuevoEntornoHTTP(t)
	cuerpo := `{"email":"nuevo.registro@example.test","nombre_uso":"Nuevo Registro","clave":"Clave-Segura-2026!","rol":"escolar"}`

	nuevo := entorno.solicitar(http.MethodPost, "/api/auth/registro", cuerpo, nil)
	if nuevo.Code != http.StatusCreated {
		t.Fatalf("registro nuevo: %d %s", nuevo.Code, nuevo.Body)
	}
	if _, err := entorno.servicio.RepositorioUsuarios.UsuarioPorEmail(
		context.Background(), "nuevo.registro@example.test",
	); err != nil {
		t.Fatalf("el usuario nuevo debía quedar registrado: %v", err)
	}

	duplicado := entorno.solicitar(http.MethodPost, "/api/auth/registro", cuerpo, nil)
	if duplicado.Code != http.StatusCreated {
		t.Fatalf("registro duplicado: %d %s", duplicado.Code, duplicado.Body)
	}
	if duplicado.Body.String() != nuevo.Body.String() {
		t.Fatalf("la respuesta de duplicado no debe revelar el correo: %s != %s", duplicado.Body, nuevo.Body)
	}

	prohibido := entorno.solicitar(http.MethodPost, "/api/auth/registro",
		`{"email":"otro@example.test","nombre_uso":"Otro","clave":"Clave-Segura-2026!","rol":"administrador"}`, nil)
	if prohibido.Code != http.StatusForbidden {
		t.Fatalf("rol administrativo: %d %s", prohibido.Code, prohibido.Body)
	}
}
