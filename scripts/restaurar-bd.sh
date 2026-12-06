#!/usr/bin/env bash
# Restaura la base Postgres de UniApp desde un respaldo de respaldo-bd.sh (I23).
#
# Uso:
#   ./scripts/restaurar-bd.sh respaldos/uniapp-AAAAMMDD-HHMMSS.dump --confirmar
#   CONTENEDOR_BD=mi-postgres ./scripts/restaurar-bd.sh <archivo> --confirmar
#
# BORRA la base actual y la reemplaza por el respaldo. Sin --confirmar no hace
# nada. Antes comprueba la huella .sha256 del respaldo, si existe.
# Con docker compose detiene el backend mientras restaura y lo vuelve a iniciar.

set -euo pipefail

ARCHIVO="${1:-}"
if [ -z "$ARCHIVO" ] || [ ! -s "$ARCHIVO" ]; then
  echo "uso: $0 <respaldo.dump> --confirmar" >&2
  exit 2
fi
if [ "${2:-}" != "--confirmar" ]; then
  echo "restaurar: esto borra la base actual. Repite el comando con --confirmar." >&2
  exit 2
fi

if [ -f "$ARCHIVO.sha256" ]; then
  (cd "$(dirname "$ARCHIVO")" && sha256sum --check --quiet "$(basename "$ARCHIVO").sha256") \
    || { echo "restaurar: la huella SHA-256 no coincide; respaldo dañado" >&2; exit 1; }
fi

bd() {
  if [ -n "${CONTENEDOR_BD:-}" ]; then
    docker exec -i "$CONTENEDOR_BD" "$@"
  else
    docker compose exec -T db "$@"
  fi
}

backend_detenido=false
if [ -z "${CONTENEDOR_BD:-}" ] && [ -n "$(docker compose ps -q backend 2>/dev/null)" ]; then
  docker compose stop backend >/dev/null
  backend_detenido=true
fi

inicio=$(date +%s%N)
bd sh -c 'dropdb -U "$POSTGRES_USER" --if-exists --force "$POSTGRES_DB" && createdb -U "$POSTGRES_USER" "$POSTGRES_DB"'
bd sh -c 'pg_restore -U "$POSTGRES_USER" -d "$POSTGRES_DB" --no-owner --no-privileges --exit-on-error' < "$ARCHIVO"
fin=$(date +%s%N)

if [ "$backend_detenido" = true ]; then
  docker compose start backend >/dev/null
fi
echo "restaurar: $ARCHIVO restaurado en $(( (fin - inicio) / 1000000 )) ms"
