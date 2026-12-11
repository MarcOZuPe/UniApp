# Cobertura y análisis con Sonar

El curso pide pruebas con cobertura y un análisis estático. Esto es lo que hay y lo que falta.

## 1. Cobertura medida

| Capa | Cobertura | Pruebas |
|---|---|---|
| Backend (Go) | 55.8 % de sentencias | 198 aprobadas · 46 fallidas |
| Frontend (React) | 71.4 % de líneas | 68 aprobadas · 45 fallidas |

Las 46 y 45 fallidas son las pruebas de error documentadas (F-xx y B-xx), que fallan a propósito mientras el defecto exista. Los scripts de clasificación separan esos fallos de los reales.

### Cómo se generan

```bash
./scripts/cobertura-docker.sh      # resúmenes en coverage/backend y coverage/frontend
./scripts/cobertura-sonar.sh       # además deja coverage.out y lcov.info para Sonar
```

## 2. Sonar

La configuración está lista en `sonar-project.properties` y el job en `.github/workflows/sonar.yml`.

| Archivo | Qué hace |
|---|---|
| `sonar-project.properties` | Fuentes, pruebas, exclusiones y rutas de cobertura |
| `.github/workflows/sonar.yml` | Genera cobertura y ejecuta SonarCloud |
| `scripts/cobertura-sonar.sh` | Deja `coverage/backend/coverage.out` y `coverage/frontend/lcov.info` |

### Para activarlo

1. Crear el proyecto en SonarCloud con la clave `MarcOZuPe_UniApp` y la organización `marcozupe`.
2. En GitHub: *Settings → Secrets and variables → Actions*.
   - Secreto `SONAR_TOKEN` con el token de SonarCloud.
   - Variable `SONAR_ENABLED` con valor `true`.
3. Abrir un PR: el job `sonar` corre y publica el análisis.

Sin esos dos valores el job no se ejecuta y el CI sigue en verde, para no bloquear a quien no tenga el token.

### En local, con SonarQube en Docker

```bash
docker run -d --name sonarqube -p 9000:9000 sonarqube:lts-community
# esperar a http://localhost:9000 (admin/admin la primera vez)
./scripts/cobertura-sonar.sh
docker run --rm --network host -v "$PWD:/usr/src" \
  -e SONAR_HOST_URL=http://localhost:9000 -e SONAR_TOKEN=<token-local> \
  sonarsource/sonar-scanner-cli
```

## 3. Qué mide Sonar en este proyecto

- Deuda técnica y code smells en Go y JavaScript.
- Duplicación: vigilar los adaptadores de memoria y PostgreSQL.
- Complejidad por función: los servicios de reserva y sesión son los más densos.
- Cobertura por archivo, con las rutas de `coverage/`.
- Vulnerabilidades: consultas SQL, manejo de archivos y secretos.

## 4. Estado

- Configuración preparada y versionada.
- Análisis **pendiente de ejecutar**: requiere el token de SonarCloud o una instancia local. No se inventan resultados.