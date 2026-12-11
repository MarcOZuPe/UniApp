#!/usr/bin/env bash
# clasificar-fallos.sh
# Separa los fallos esperados (pruebas de error F-xx y B-xx) de los fallos reales.
#
# Uso:
#   ./scripts/clasificar-fallos.sh              # corre go test ./... -v
#   ./scripts/clasificar-fallos.sh salida.txt   # analiza una salida ya guardada
#
# Los fallos documentados son los que empiezan por TestF<numero> o TestB<numero>.

set -u
RAIZ="$(cd "$(dirname "$0")/.." && pwd)"
ARCHIVO="${1:-}"

if [ -n "$ARCHIVO" ] && [ -f "$ARCHIVO" ]; then
  SALIDA="$(cat "$ARCHIVO")"
else
  echo "Ejecutando pruebas del backend..."
  SALIDA="$(cd "$RAIZ/backend" && go test ./... -v 2>&1)"
fi

TODOS="$(printf '%s\n' "$SALIDA" | grep -E '^--- FAIL' | sed -E 's/^--- FAIL: ([^ ]+).*/\1/' | sort -u)"
DOCUMENTADOS="$(printf '%s\n' "$TODOS" | grep -E '^Test[FB][0-9]+' || true)"
REALES="$(printf '%s\n' "$TODOS" | grep -vE '^Test[FB][0-9]+' | grep -v '^$' || true)"

echo
echo "Fallos totales: $(printf '%s\n' "$TODOS" | grep -c . || true)"
echo "Documentados (F-xx / B-xx): $(printf '%s\n' "$DOCUMENTADOS" | grep -c . || true)"
echo "Para revisar: $(printf '%s\n' "$REALES" | grep -c . || true)"
echo
if [ -n "$DOCUMENTADOS" ]; then
  echo "== Documentados (fallan a proposito mientras el defecto exista)"
  printf '%s\n' "$DOCUMENTADOS" | sed 's/^/  - /'
fi
if [ -n "$REALES" ]; then
  echo
  echo "== Para revisar (no son F-xx ni B-xx)"
  printf '%s\n' "$REALES" | sed 's/^/  - /'
  exit 1
fi
