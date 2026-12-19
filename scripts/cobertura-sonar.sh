#!/usr/bin/env sh
# Genera los reportes de cobertura que Sonar consume:
#   coverage/backend/coverage.out   (perfil de Go)
#   coverage/frontend/lcov.info     (LCOV de vitest, con rutas desde la raíz del repo)
#
# Uso:
#   ./scripts/cobertura-sonar.sh            # con Go y Node instalados
#   ./scripts/cobertura-sonar.sh --docker   # dentro de la imagen de tests (Windows)
#
# Corren todas las pruebas, incluidas las de defectos (F-xx y B-xx), que fallan a
# propósito pero también ejecutan código. Un fallo no detiene el script: la
# cobertura se genera igual (vitest tiene reportOnFailure).

set -u
RAIZ="$(cd "$(dirname "$0")/.." && pwd)"

if [ "${1:-}" = "--docker" ]; then
  # En Git Bash de Windows, evita que se conviertan las rutas del contenedor.
  export MSYS_NO_PATHCONV=1
  RAIZ_DOCKER="$(cd "$RAIZ" && (pwd -W 2>/dev/null || pwd))"
  mkdir -p "$RAIZ/coverage"
  docker compose -f "$RAIZ_DOCKER/docker-compose.tests.yml" build tests || exit 1
  exec docker compose -f "$RAIZ_DOCKER/docker-compose.tests.yml" run --rm \
    -v "$RAIZ_DOCKER/scripts/cobertura-sonar.sh:/src/scripts/cobertura-sonar.sh:ro" \
    -v "$RAIZ_DOCKER/coverage:/src/coverage" \
    tests sh /src/scripts/cobertura-sonar.sh
fi

SALIDA="$RAIZ/coverage"
mkdir -p "$SALIDA/backend" "$SALIDA/frontend"

CONTENEDOR_PG=""
limpiar() {
  if [ -n "$CONTENEDOR_PG" ]; then
    docker rm -f "$CONTENEDOR_PG" >/dev/null 2>&1 || true
  fi
}
trap limpiar EXIT INT TERM

# Las pruebas de integracion de PostgreSQL se omiten si no hay TEST_DATABASE_URL.
# Si no se definio y hay Docker, se levanta un PostgreSQL temporal y aislado.
if [ -z "${TEST_DATABASE_URL:-}" ] && command -v docker >/dev/null 2>&1; then
  CONTENEDOR_PG="uniapp-cobertura-pg-$$"
  docker rm -f "$CONTENEDOR_PG" >/dev/null 2>&1 || true
  if docker run -d --name "$CONTENEDOR_PG" \
    -e POSTGRES_USER=uniapp -e POSTGRES_PASSWORD=cobertura -e POSTGRES_DB=uniapp_test \
    -p 127.0.0.1:0:5432 postgres:16-alpine >/dev/null 2>&1; then
    mapeo="$(docker port "$CONTENEDOR_PG" 5432/tcp | head -1)"
    puerto="${mapeo##*:}"
    listo=0
    consecutivos=0
    for _ in $(seq 1 40); do
      if docker exec "$CONTENEDOR_PG" psql -U uniapp -d uniapp_test -tAc 'SELECT 1' >/dev/null 2>&1; then
        consecutivos=$((consecutivos + 1))
        if [ "$consecutivos" -ge 2 ]; then
          listo=1
          break
        fi
      else
        consecutivos=0
      fi
      sleep 1
    done
    if [ "$listo" = 1 ]; then
      export TEST_DATABASE_URL="postgresql://uniapp:cobertura@localhost:$puerto/uniapp_test?sslmode=disable"
      echo "PostgreSQL temporal listo en localhost:$puerto"
    else
      echo "No se pudo iniciar PostgreSQL temporal; se omiten pruebas de integracion" >&2
      limpiar
      CONTENEDOR_PG=""
    fi
  else
    echo "No se pudo crear el contenedor PostgreSQL temporal; se omiten pruebas de integracion" >&2
    CONTENEDOR_PG=""
  fi
fi

if [ -n "${TEST_DATABASE_URL:-}" ]; then
  export I05_TEST_DATABASE_URL="${I05_TEST_DATABASE_URL:-$TEST_DATABASE_URL}"
  export I10_TEST_DATABASE_URL="${I10_TEST_DATABASE_URL:-$TEST_DATABASE_URL}"
else
  echo "Aviso: sin TEST_DATABASE_URL se omiten las pruebas de integracion de PostgreSQL" >&2
fi

echo "Backend: perfil de cobertura"
(cd "$RAIZ/backend" && go test ./... -coverpkg=./... \
  -coverprofile="$SALIDA/backend/coverage.out" >"$SALIDA/backend/backend-tests.log" 2>&1)
if [ -f "$SALIDA/backend/coverage.out" ]; then
  (cd "$RAIZ/backend" && go tool cover -func="$SALIDA/backend/coverage.out") | tail -1 | tee "$SALIDA/backend/backend-resumen.txt"
  # Go escribe rutas con el módulo (uniapp/...); SonarQube 9.9 las busca desde
  # la raíz del repositorio (backend/...).
  sed -i -E 's#^uniapp/#backend/#' "$SALIDA/backend/coverage.out"
else
  echo "No se genero el perfil de backend" >&2
fi

echo "Frontend: LCOV"
(cd "$RAIZ/frontend" && npx vitest run --coverage --coverage.reporter=lcov \
  --coverage.reporter=text-summary --coverage.reportsDirectory=coverage \
  >"$SALIDA/frontend/frontend-tests.log" 2>&1)
if [ -f "$RAIZ/frontend/coverage/lcov.info" ]; then
  # Vitest escribe rutas relativas a frontend/ (SF:src/...); Sonar las busca desde
  # la raíz del repositorio (SF:frontend/src/...).
  sed -e 's#^SF:\(/src/frontend/\)\{0,1\}src/#SF:frontend/src/#' \
    "$RAIZ/frontend/coverage/lcov.info" > "$SALIDA/frontend/lcov.info"
  grep -A4 "Coverage summary" "$SALIDA/frontend/frontend-tests.log" | tail -4
  echo "LCOV en coverage/frontend/lcov.info"
else
  echo "No se genero lcov.info" >&2
fi

echo
echo "Listo. Ahora sonar-scanner, o el job sonar del CI con SONAR_TOKEN."
