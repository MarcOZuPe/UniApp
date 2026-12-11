#!/usr/bin/env bash
# Genera los reportes de cobertura que Sonar consume:
#   coverage/backend/coverage.out   (perfil de Go)
#   coverage/frontend/lcov.info     (LCOV de vitest)
#
# Uso: ./scripts/cobertura-sonar.sh
# Requiere Go y Node instalados (o ejecutarlo dentro de la imagen de tests).

set -u
RAIZ="$(cd "$(dirname "$0")/.." && pwd)"
SALIDA="$RAIZ/coverage"
mkdir -p "$SALIDA/backend" "$SALIDA/frontend"

echo "Backend: perfil de cobertura"
(cd "$RAIZ/backend" && go test ./... -coverpkg=./... -coverprofile="$SALIDA/backend/coverage.out" >"$SALIDA/backend/backend-tests.log" 2>&1)
if [ -f "$SALIDA/backend/coverage.out" ]; then
  go tool cover -func="$SALIDA/backend/coverage.out" | tail -1 | tee "$SALIDA/backend/backend-resumen.txt"
else
  echo "No se genero el perfil de backend" >&2
fi

echo "Frontend: LCOV"
(cd "$RAIZ/frontend" && npx vitest run --coverage --coverage.reporter=lcov --coverage.reportsDirectory=coverage >/dev/null 2>&1)
if [ -f "$RAIZ/frontend/coverage/lcov.info" ]; then
  cp "$RAIZ/frontend/coverage/lcov.info" "$SALIDA/frontend/lcov.info"
  echo "LCOV en coverage/frontend/lcov.info"
else
  echo "No se genero lcov.info" >&2
fi

echo
echo "Listo. Ahora sonar-scanner, o el job sonar del CI con SONAR_TOKEN."
