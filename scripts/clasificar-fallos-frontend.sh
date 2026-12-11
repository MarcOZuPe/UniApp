#!/usr/bin/env bash
# clasificar-fallos-frontend.sh
# Separa los fallos esperados (pruebas B-xx y F-xx) de los que hay que revisar.
#
# Uso:
#   ./scripts/clasificar-fallos-frontend.sh            # corre vitest
#   ./scripts/clasificar-fallos-frontend.sh salida.txt # analiza una salida guardada

set -u
RAIZ="$(cd "$(dirname "$0")/.." && pwd)"
ARCHIVO="${1:-}"

if [ -n "$ARCHIVO" ] && [ -f "$ARCHIVO" ]; then
  SALIDA="$(cat "$ARCHIVO")"
else
  echo "Ejecutando pruebas del frontend..."
  SALIDA="$(cd "$RAIZ/frontend" && npx vitest run --reporter=verbose 2>&1)"
fi

FALLOS="$(printf '%s\n' "$SALIDA" | grep -E '^\s*×' | sed -E 's/^\s*× //' | sort -u)"
DOCUMENTADOS="$(printf '%s\n' "$FALLOS" | grep -E '(^|[^A-Za-z])([BF])-[0-9][0-9]' || true)"
REALES="$(printf '%s\n' "$FALLOS" | grep -vE '(^|[^A-Za-z])([BF])-[0-9][0-9]' | grep -v '^$' || true)"

echo
echo "Pruebas fallidas: $(printf '%s\n' "$FALLOS" | grep -c . || true)"
echo "Documentadas (B-xx / F-xx): $(printf '%s\n' "$DOCUMENTADOS" | grep -c . || true)"
echo "Para revisar: $(printf '%s\n' "$REALES" | grep -c . || true)"
echo
if [ -n "$REALES" ]; then
  echo "== Para revisar (no llevan codigo B-xx ni F-xx)"
  printf '%s\n' "$REALES" | sed 's/^/  - /'
  exit 1
fi
echo "Todo lo que falla esta documentado."
