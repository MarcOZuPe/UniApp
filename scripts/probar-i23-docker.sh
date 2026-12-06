#!/usr/bin/env bash
# Prueba de I23 en Docker, sobre un Postgres aislado (no toca la base de la app):
#   1. siembra sesiones sintéticas del flujo E y mide la latencia del reporte;
#   2. toma la huella del reporte, hace un respaldo, borra la base,
#      la restaura y comprueba que la huella sea idéntica.
#
# Uso:
#   ./scripts/probar-i23-docker.sh                      # 500 sesiones
#   SESIONES=2000 REPETICIONES=50 ./scripts/probar-i23-docker.sh
#
# Deja la evidencia en docs/flujo-e/evidencia-i23/ (sin datos personales:
# solo datos sintéticos, conteos y huellas).

set -euo pipefail

RAIZ="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# En Git Bash (Windows) docker necesita la ruta con letra de unidad.
RAIZ_DOCKER="$(cd "$RAIZ" && (pwd -W 2>/dev/null || pwd))"
EVIDENCIA="$RAIZ/docs/flujo-e/evidencia-i23"
SESIONES="${SESIONES:-500}"
REPETICIONES="${REPETICIONES:-30}"
CONCURRENCIA="${CONCURRENCIA:-1,4}"

RED=uniapp-i23
BD=uniapp-i23-db
CLAVE="i23-solo-prueba-$(date +%s)"
URL="postgres://uniapp:$CLAVE@$BD:5432/uniapp?sslmode=disable"
export MSYS_NO_PATHCONV=1

limpiar() {
  docker rm -f "$BD" >/dev/null 2>&1 || true
  docker network rm "$RED" >/dev/null 2>&1 || true
  rm -rf "$TMP"
}
TMP="$(mktemp -d)"
trap limpiar EXIT

herramienta() {
  docker run --rm --network "$RED" \
    -v "$RAIZ_DOCKER/backend:/src" -v uniapp-i23-gomod:/go/pkg/mod -v uniapp-i23-gocache:/root/.cache/go-build \
    -w /src -e DATABASE_URL="$URL" golang:1.22-alpine \
    go run ./cmd/cargareporte "$@"
}

mkdir -p "$EVIDENCIA"
docker network create "$RED" >/dev/null 2>&1 || true
docker rm -f "$BD" >/dev/null 2>&1 || true
docker run -d --name "$BD" --network "$RED" \
  -e POSTGRES_USER=uniapp -e POSTGRES_PASSWORD="$CLAVE" -e POSTGRES_DB=uniapp \
  postgres:16-alpine >/dev/null
echo "== esperando a Postgres"
for _ in $(seq 1 60); do
  # pg_isready responde antes de que termine el script de inicio; se exige una consulta real.
  if docker exec "$BD" psql -U uniapp -d uniapp -c 'SELECT 1' >/dev/null 2>&1; then break; fi
  sleep 1
done
sleep 2

echo "== 1. sembrar $SESIONES sesiones"
herramienta -accion sembrar -sesiones "$SESIONES" | tee "$TMP/sembrar.txt"

echo "== 2. medir latencias ($REPETICIONES reportes por fila, concurrencia $CONCURRENCIA)"
herramienta -accion medir -repeticiones "$REPETICIONES" -concurrencia "$CONCURRENCIA" | tee "$TMP/medicion.txt"

echo "== 3. huella antes del respaldo"
herramienta -accion huella | tee "$EVIDENCIA/huella-$SESIONES-antes.txt"

echo "== 4. respaldo"
CONTENEDOR_BD="$BD" "$RAIZ/scripts/respaldo-bd.sh" "$TMP/respaldos" | tee "$TMP/respaldo.txt"
RESPALDO="$(ls "$TMP"/respaldos/*.dump)"

echo "== 5. simular pérdida: borrar la base"
docker exec "$BD" sh -c 'dropdb -U "$POSTGRES_USER" --force "$POSTGRES_DB" && createdb -U "$POSTGRES_USER" "$POSTGRES_DB"'
docker exec "$BD" psql -U uniapp -d uniapp -tAc \
  "SELECT 'tablas tras borrar: ' || count(*) FROM information_schema.tables WHERE table_schema = 'public'" | tee "$TMP/borrado.txt"

echo "== 6. restaurar"
CONTENEDOR_BD="$BD" "$RAIZ/scripts/restaurar-bd.sh" "$RESPALDO" --confirmar | tee "$TMP/restaurar.txt"

echo "== 7. huella después de restaurar"
herramienta -accion huella | tee "$EVIDENCIA/huella-$SESIONES-despues.txt"

echo "== 8. la constancia sigue siendo inmutable tras restaurar"
if docker exec "$BD" psql -U uniapp -d uniapp -v ON_ERROR_STOP=1 -c \
  "UPDATE sesion_reportes SET filas = filas + 1 WHERE id = (SELECT id FROM sesion_reportes LIMIT 1)" >/dev/null 2>&1; then
  INMUTABLE="NO (el UPDATE se aceptó)"
else
  INMUTABLE="sí (el trigger rechaza el UPDATE)"
fi
echo "constancias inmutables tras restaurar: $INMUTABLE"

if diff -u "$EVIDENCIA/huella-$SESIONES-antes.txt" "$EVIDENCIA/huella-$SESIONES-despues.txt"; then
  RESULTADO="IDÉNTICAS"
else
  RESULTADO="DISTINTAS"
fi

{
  echo "# Evidencia I23 (generada por scripts/probar-i23-docker.sh)"
  echo
  echo "## Carga y latencia del reporte"
  echo
  echo '```'
  cat "$TMP/sembrar.txt"
  echo '```'
  echo
  cat "$TMP/medicion.txt"
  echo
  echo "## Respaldo y restauración"
  echo
  echo '```'
  cat "$TMP/respaldo.txt" | sed "s#$TMP/##"
  cat "$TMP/borrado.txt"
  cat "$TMP/restaurar.txt" | sed "s#$TMP/##"
  echo '```'
  echo
  echo "- Huellas antes y después de restaurar: **$RESULTADO** (huella-$SESIONES-antes.txt, huella-$SESIONES-despues.txt)."
  echo "- Constancias inmutables tras restaurar: $INMUTABLE."
} > "$EVIDENCIA/resultado-$SESIONES-sesiones.md"

echo "== resultado: huellas $RESULTADO · evidencia en docs/flujo-e/evidencia-i23/"
[ "$RESULTADO" = "IDÉNTICAS" ]
