package main

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMainGeneraAliasesDesdeDirectorio(t *testing.T) {
	dir := t.TempDir()
	escribir := func(nombre, contenido string) {
		t.Helper()
		ruta := filepath.Join(dir, nombre)
		if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, []byte(contenido), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	escribir("dominio.go", `package dominio

type Exportado struct{}
type privado struct{}
type Sombra int

const Visible = 1
const oculto = 2
const Sombra = 3

var Global = 4
var privada = 5
var Otra = 6

func Funcion() {}
func (Exportado) Metodo() {}
func privadaFuncion() {}
func Otra() {}
`)
	escribir("solo_test.go", "package dominio\nfunc DeTest() {}\n")
	escribir("sub/ignorado.go", "package sub\ntype Ignorado int\n")
	escribir("notas.txt", "no es codigo")

	originales := os.Args
	t.Cleanup(func() { os.Args = originales })
	salida := filepath.Join(t.TempDir(), "aliases.go")
	os.Args = []string{"aliasgen", dir, "aliaspkg", salida}
	main()

	contenido, err := os.ReadFile(salida)
	if err != nil {
		t.Fatal(err)
	}
	texto := string(contenido)
	if _, err := parser.ParseFile(token.NewFileSet(), salida, contenido, 0); err != nil {
		t.Fatalf("el archivo generado no es Go valido: %v", err)
	}
	for _, esperado := range []string{
		"package aliaspkg",
		`import dominio "uniapp/internal/domain/` + filepath.Base(dir) + `"`,
		"Exportado", "Sombra", "Visible", "Global", "Otra",
	} {
		if !strings.Contains(texto, esperado) {
			t.Fatalf("falta %q en:\n%s", esperado, texto)
		}
	}
	for _, prohibido := range []string{
		"privado", "oculto", "privada", "privadaFuncion", "Metodo", "DeTest", "Ignorado",
	} {
		if strings.Contains(texto, prohibido) {
			t.Fatalf("no debia incluir %q en:\n%s", prohibido, texto)
		}
	}
	if strings.Count(texto, "Sombra") != 2 {
		t.Fatalf("Sombra debia quedar solo como type alias:\n%s", texto)
	}
}

func TestGenerarAliasesSinExportados(t *testing.T) {
	dir := t.TempDir()
	nombres := recolectarExportados(dir)
	contenido := generarAliases("vacio", dir, nombres)
	texto := string(contenido)
	if !strings.Contains(texto, "package vacio") {
		t.Fatalf("falta el paquete:\n%s", texto)
	}
	if strings.Contains(texto, "type (") || strings.Contains(texto, "const (") || strings.Contains(texto, "var (") {
		t.Fatalf("no debia generar bloques vacios:\n%s", texto)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "aliases.go", contenido, 0); err != nil {
		t.Fatalf("el archivo generado no es Go valido: %v", err)
	}
}
