#!/usr/bin/env bash
# Respaldo completo de la base Postgres de UniApp (I23).
#
# Uso:
#   ./scripts/respaldo-bd.sh [carpeta]          # por defecto: respaldos/
#   CONTENEDOR_BD=mi-postgres ./scripts/respaldo-bd.sh
#
# Genera <carpeta>/uniapp-AAAAMMDD-HHMMSS.dump (formato custom de pg_dump,
# comprimido) y su .sha256. Por defecto usa el servicio "db" de
# docker-compose.yml; con CONTENEDOR_BD usa ese contenedor. Usuario y base se
# leen de las variables del propio contenedor (POSTGRES_USER, POSTGRES_DB), así
# que la clave nunca pasa por la línea de comandos.
#
# Los respaldos contienen datos personales: la carpeta respaldos/ está en
# .gitignore y no debe subirse a Git ni compartirse.

set -euo pipefail

DESTINO="${1:-respaldos}"
mkdir -p "$DESTINO"
ARCHIVO="$DESTINO/uniapp-$(date +%Y%m%d-%H%M%S).dump"

bd() {
  if [ -n "${CONTENEDOR_BD:-}" ]; then
    docker exec -i "$CONTENEDOR_BD" "$@"
  else
    docker compose exec -T db "$@"
  fi
}

inicio=$(date +%s%N)
if ! bd sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --format=custom --no-owner --no-privileges' > "$ARCHIVO"; then
  rm -f "$ARCHIVO"
  echo "respaldo: pg_dump falló" >&2
  exit 1
fi
fin=$(date +%s%N)

if [ ! -s "$ARCHIVO" ]; then
  rm -f "$ARCHIVO"
  echo "respaldo: el archivo quedó vacío" >&2
  exit 1
fi

(cd "$(dirname "$ARCHIVO")" && sha256sum "$(basename "$ARCHIVO")" > "$(basename "$ARCHIVO").sha256")
echo "respaldo: $ARCHIVO ($(wc -c < "$ARCHIVO") bytes) en $(( (fin - inicio) / 1000000 )) ms"
