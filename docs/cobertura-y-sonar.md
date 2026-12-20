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
./scripts/cobertura-sonar.sh --docker   # lo mismo dentro de la imagen de tests (Windows)
```

`cobertura-sonar.sh` corre todas las pruebas, también las de defectos: fallan a propósito pero
ejecutan código, así que cuentan para la cobertura. Un fallo no corta el script ni el job del CI.
El LCOV de vitest trae rutas `src/...`; el script las reescribe a `frontend/src/...`, que es como
Sonar las busca desde la raíz del repositorio (sin eso, el frontend sale con 0 % en Sonar).

## 2. Sonar

La configuración está lista en `sonar-project.properties` y el job en `.github/workflows/sonar.yml`.

| Archivo | Qué hace |
|---|---|
| `sonar-project.properties` | Fuentes, pruebas, exclusiones y rutas de cobertura. Analiza todo el repositorio (`sonar.sources=.`): backend, frontend, Dockerfiles, compose, workflows y scripts |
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
docker run -d --name sonarqube -p 9000:9000 sonarqube:community
# esperar a http://localhost:9000 (admin/admin la primera vez) y crear un token
./scripts/cobertura-sonar.sh --docker
docker run --rm -v "$PWD:/usr/src" \
  -e SONAR_HOST_URL=http://host.docker.internal:9000 -e SONAR_TOKEN=<token-local> \
  sonarsource/sonar-scanner-cli -Dsonar.scm.disabled=true -Dsonar.javascript.node.maxspace=1024
```

- En Docker Desktop (Windows) `--network host` no llega al host: se usa `host.docker.internal`.
- `sonar.scm.disabled=true`: el escáner (JGit) no lee el `multi-pack-index` que crea Git para Windows.
- Docker Desktop trae unos 3.7 GB: SonarQube y el analizador de JavaScript juntos pueden agotarlos;
  `node.maxspace=1024` lo evita.

## 3. Qué mide Sonar en este proyecto

- Deuda técnica y code smells en Go y JavaScript.
- Duplicación: vigilar los adaptadores de memoria y PostgreSQL.
- Complejidad por función: los servicios de reserva y sesión son los más densos.
- Cobertura por archivo, con las rutas de `coverage/`.
- Vulnerabilidades: consultas SQL, manejo de archivos y secretos.

## 4. Resultado del análisis (11/12/2026)

SonarQube Community 26.12 en Docker, con `sonar-project.properties` de este repositorio,
`main` en `55bc151` más esta rama.

| Métrica | Resultado |
|---|---|
| Quality Gate | **Aprobado** |
| Bugs | **0** (confiabilidad A) |
| Vulnerabilidades | **0** (seguridad A) |
| Security hotspots | **0** |
| Code smells | **0** (mantenibilidad A) |
| Cobertura | **60.4 %** (backend 52.6 %, frontend 71.3 %) |
| Duplicación | 5.3 % |
| Líneas de código | 25 033 (Go, JavaScript, CSS y Dockerfile) |

Por capa del backend: dominio 94.8 %, aplicación 67.8 %, adaptadores 46.6 %. `cmd/` (arranque y
herramientas) casi no tiene pruebas, por eso baja el total del backend.

### Hallazgos corregidos

El primer análisis dio 20 hallazgos, todos corregidos:

| Hallazgo | Dónde | Corrección |
|---|---|---|
| Botón sin `type` (7) | Formularios de acceso, apoderado y reserva | `type="submit"` en el botón principal |
| Promesa sin manejar (9) | `useEffect` y envíos de acceso, reserva, tutor y sesión | `void`: cada función ya captura su error |
| Generador pseudoaleatorio | Clave de idempotencia de la reserva | `crypto.getRandomValues` |
| Regex con backtracking | Validación de correo | Partes del dominio sin punto: validación lineal |
| `NaN` global | Servicio de oferta | `Number.NaN` |
| `tabIndex` en elemento no interactivo | Tabla de constancias (reporte) | Se mantiene por accesibilidad (región desplazable, WCAG 2.1.1) con `NOSONAR` y su motivo |
| Contenedor con `root` | `backend/Dockerfile` | Usuario `uniapp` (uid 10001) |

**Volúmenes ya creados:** el backend ya no corre como `root`, así que un volumen `backend_data`
creado antes necesita cambiar de dueño una vez:

```bash
docker compose run --rm --user root --entrypoint sh backend -c 'chown -R 10001:10001 /app/data'
```

### Para repetirlo

Pasos de la sección 2 (*En local, con SonarQube en Docker*). Con SonarCloud, el job `sonar` del CI
lo hace solo en cada PR cuando están `SONAR_TOKEN` y `SONAR_ENABLED`.

## 5. SonarCloud (17/12/2026)

Análisis sobre `main`, versión 3.0 del proyecto:

| Métrica | Resultado |
|---|---|
| Quality Gate | **Aprobado** |
| Cobertura | **83.0 %** |
| Bugs | 0 |
| Vulnerabilidades | 0 |
| Security hotspots | 0 |
| Code smells | 0 |
| Duplicación | 0.0 % |
| Confiabilidad / Seguridad / Mantenibilidad | A / A / A |

El análisis anterior en local (sección 4) medía 60.4 % sobre un `main` distinto; esta corrida es la que vale para la entrega.

Proyecto: https://sonarcloud.io/project/overview?id=MarcOZuPe_UniApp
