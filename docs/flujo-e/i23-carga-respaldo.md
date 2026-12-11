# I23 · Carga, respaldos y recuperación del reporte (flujo E)

**Estado:** implementado en la rama `feature/i23-carga-respaldo-reporte`; pendiente de revisión.
**Requisitos:** RNF-03, RNF-05, RNF-08 (asignación del plan v0.3, sección 7) · **Depende de:** I18
**Revisor:** Víctor (plan v0.4: Marco → Víctor) · **Issue:** #30 · **Sprint:** S4

## Objetivo

Registro de ambiente, carga y latencias de la generación de reportes. Prueba de respaldo y
restauración de la base completa. Regla del plan: **las metas de RNF no se presentan como
resultados sin medición**; aquí solo hay números medidos, con el comando para repetirlos.

## Qué se entrega

| Pieza | Archivo |
|---|---|
| Herramienta de carga y huella | `backend/cmd/cargareporte/main.go` (`-accion sembrar | medir | huella`) |
| Respaldo | `scripts/respaldo-bd.sh` (`pg_dump` formato custom + `.sha256`) |
| Restauración | `scripts/restaurar-bd.sh` (comprueba la huella, exige `--confirmar`) |
| Prueba completa en Docker | `scripts/probar-i23-docker.sh` (Postgres aislado, no toca la base de la app) |
| Optimización del reporte | `adapters/repositories/postgres/sesion/lote.go`, `SesionesEntre` en `reportes.go`, `ServicioMinutos.VistaDeSesiones` |
| Pruebas | `application/sesion/reporte_i23_test.go`, `postgres/sesion/reportes_i23_test.go` |
| Evidencia | `docs/flujo-e/evidencia-i23/` |

## 1. Ambiente de la medición

| Elemento | Valor |
|---|---|
| Fecha | 06/12/2026 |
| Equipo | Laptop Intel Core 5 205H, 7.7 GB de RAM, Windows 11 |
| Contenedores | Docker Desktop 29.9.3 (12 CPU visibles, 3.7 GiB asignados) |
| Base | PostgreSQL 16.16 (`postgres:16-alpine`), contenedor nuevo y vacío en cada corrida |
| Código | Go 1.22.12 linux/amd64 (`golang:1.22-alpine`), mismo cableado que `cmd/api/reporte.go` |
| Red | Bridge de Docker entre la herramienta y Postgres (sin HTTP ni navegador) |

**Qué se mide:** el camino de una descarga de reporte sin la capa HTTP. Es decir, `ServicioReporte.Generar`
(sesiones, minutos de I17, nombres de tutores y seudónimos), la exportación CSV o PDF (Strategy) y
`RegistrarDescarga` (constancia inmutable con SHA-256), con los repositorios Postgres reales.

**Carga sintética** (`-accion sembrar`): sesiones de marzo de 2030 con 20 tutores y 150 escolares.
De cada 10 sesiones, 7 tienen minutos **verificados**, 2 **propuestos** y 1 sin minutos (falta la
asistencia del escolar). El reporte pide el período completo (30 días, todos los tutores).
Cada fila de la tabla son 30 reportes medidos tras 3 de calentamiento. Los percentiles usan el método
del rango más cercano.

## 2. Resultados

### Línea base (código de `main` en `eafcc51`, antes de optimizar) · 500 sesiones

| Formato | Concurrencia | Generar p50 | Exportar p50 | Total p50 | Total p95 | Total máx | Reportes/s |
|---|---:|---:|---:|---:|---:|---:|---:|
| CSV | 1 | 828.8 ms | 0.5 ms | **842.5 ms** | 1469.8 ms | 2135.0 ms | 1.1 |
| CSV | 4 | 1443.4 ms | 0.9 ms | 1453.1 ms | 2260.3 ms | 2267.0 ms | 2.5 |
| PDF | 1 | 1263.5 ms | 10.1 ms | **1364.8 ms** | 1992.7 ms | 2165.6 ms | 0.7 |
| PDF | 4 | 1300.1 ms | 11.2 ms | 1316.7 ms | 1806.8 ms | 1838.6 ms | 2.8 |

**Hallazgo:** casi todo el tiempo está en *Generar*; exportar cuesta menos de 1 % en CSV.
La causa es un patrón **N+1**: por cada sesión se hacían unas 8 idas y vueltas a Postgres (sesión,
asistencias, ausencias, resultado y una transacción aparte para los minutos y su auditoría).
Con 500 sesiones son unas 4000 consultas por reporte.

### Corrección

- `SesionesEntre` carga las sesiones y sus asistencias, ausencias y resultados con **una consulta por
  tabla** (`WHERE sesion_id = ANY($1)`), dentro de la misma transacción `REPEATABLE READ` de solo lectura.
- `RepositorioMinutosPostgres.MinutosDeSesiones` lee los minutos y su auditoría en **dos consultas**.
- `ServicioMinutos.VistaDeSesiones` usa ese lector si el repositorio implementa el puerto opcional
  `LectorMinutosEnLote`; si no (repositorio en memoria), lee sesión por sesión como antes. Aplica la
  misma regla que `Vista`: si la reserva se canceló, anula **una copia** sin escribir.
- Total: 6 consultas para sesiones y minutos, sin importar cuántas sesiones haya (más una por tutor
  distinto para su nombre, que ya se hacía una sola vez por tutor). No hay cambios en el dominio,
  la API, el contrato OpenAPI ni la base (sin migraciones nuevas).

### Después de la corrección · 500 sesiones

| Formato | Concurrencia | Filas | Tamaño | Generar p50 | Exportar p50 | Constancia p50 | Total p50 | Total p95 | Total máx | Reportes/s |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| CSV | 1 | 500 | 108.5 KiB | 14.9 ms | 0.4 ms | 6.3 ms | **21.7 ms** | 26.7 ms | 40.5 ms | 45.3 |
| CSV | 4 | 500 | 108.5 KiB | 25.3 ms | 0.7 ms | 8.3 ms | 36.3 ms | 69.2 ms | 75.7 ms | 99.3 |
| PDF | 1 | 500 | 351.6 KiB | 15.2 ms | 5.2 ms | 6.6 ms | **27.6 ms** | 33.3 ms | 33.8 ms | 35.9 |
| PDF | 4 | 500 | 351.6 KiB | 26.3 ms | 6.8 ms | 11.0 ms | 45.6 ms | 88.5 ms | 88.7 ms | 79.5 |

### Después de la corrección · 2000 sesiones

| Formato | Concurrencia | Filas | Tamaño | Generar p50 | Exportar p50 | Constancia p50 | Total p50 | Total p95 | Total máx | Reportes/s |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| CSV | 1 | 2000 | 426.5 KiB | 52.1 ms | 2.0 ms | 1.9 ms | **56.0 ms** | 69.7 ms | 81.5 ms | 17.5 |
| CSV | 4 | 2000 | 426.5 KiB | 61.6 ms | 2.7 ms | 2.1 ms | 66.5 ms | 98.1 ms | 99.7 ms | 54.3 |
| PDF | 1 | 2000 | 1375.6 KiB | 42.3 ms | 21.6 ms | 2.6 ms | **68.4 ms** | 78.5 ms | 83.5 ms | 14.2 |
| PDF | 4 | 2000 | 1375.6 KiB | 59.8 ms | 26.2 ms | 2.8 ms | 92.8 ms | 109.9 ms | 113.1 ms | 41.7 |

### Lectura de los resultados

- Con 500 sesiones el p50 del CSV bajó de **842.5 ms a 21.7 ms** (unas 39 veces menos) y el del PDF
  de **1364.8 ms a 27.6 ms**. Con 4 reportes en paralelo, el p95 bajó de 2260 ms a 69 ms.
- **La salida no cambió:** el SHA-256 del CSV y del PDF del mismo período es idéntico antes y
  después de optimizar (`b2b9d1e4…` y `48fcccbb…`, en `linea-base-antes-de-optimizar.md` y
  `huella-500-antes.txt`). Las pruebas `TestI23*` comprueban además que el lote devuelve lo mismo
  que la lectura individual, también con una reserva cancelada.
- Con 2000 sesiones (4 veces más) el tiempo crece de forma casi lineal (21.7 → 56.0 ms en CSV).
  2000 sesiones en un mes es más de lo que el piloto puede generar (el período máximo es de 31 días).
- La constancia (un `INSERT`) cuesta entre 2 y 11 ms y es obligatoria: sin ella no se entrega el archivo.

## 3. Respaldo y recuperación

Procedimiento (también lo ejecuta `probar-i23-docker.sh`):

```bash
./scripts/respaldo-bd.sh                      # respaldos/uniapp-AAAAMMDD-HHMMSS.dump + .sha256
./scripts/restaurar-bd.sh respaldos/<archivo>.dump --confirmar
```

- `pg_dump --format=custom` respalda **la base completa** de todos los flujos (no solo el flujo E),
  incluidos los *triggers* de solo inserción de la auditoría de I17 y de las constancias de I18.
- La restauración comprueba primero el `.sha256` (un respaldo dañado no se restaura), detiene el
  backend, recrea la base y ejecuta `pg_restore --exit-on-error`.
- Usuario y base se leen dentro del contenedor (`POSTGRES_USER`, `POSTGRES_DB`): la clave no pasa por
  la línea de comandos. `respaldos/` está en `.gitignore`, porque un respaldo contiene datos personales.

### Prueba de recuperación (06/12/2026)

| Paso | 500 sesiones | 2000 sesiones |
|---|---|---|
| Huella antes (conteo de 7 tablas + SHA-256 del CSV y PDF) | tomada | tomada |
| Respaldo | 132 541 B en 482 ms | 197 975 B en 581 ms |
| Pérdida simulada (`dropdb` + `createdb`) | 0 tablas | 0 tablas |
| Restauración | 3661 ms | 1404 ms |
| Huella después | **idéntica** | **idéntica** |
| Constancias siguen inmutables (UPDATE rechazado por el trigger) | sí | sí |

En la primera corrida de 500 sesiones (línea base) la restauración tardó 1769 ms. El tiempo varía
entre corridas en la misma máquina, y lo domina la creación de índices y *triggers*, no el volumen.

**Qué demuestra:** tras perder la base, el respaldo la recupera con los mismos datos, el reporte que
genera es idéntico byte a byte y las reglas de inmutabilidad se mantienen.

## 4. Cómo repetirlo

```bash
./scripts/probar-i23-docker.sh                     # 500 sesiones (unos 2 minutos)
SESIONES=2000 ./scripts/probar-i23-docker.sh       # escala
REPETICIONES=50 CONCURRENCIA=1,4,8 ./scripts/probar-i23-docker.sh
```

Requiere Docker. Crea una red y un Postgres propios (`uniapp-i23*`), y los borra al terminar.
Deja `resultado-<N>-sesiones.md` y las huellas en `docs/flujo-e/evidencia-i23/`.

## 5. Límites (lo que esta medición NO dice)

- No incluye la capa HTTP (login, cookies, middleware) ni la red hacia el navegador; mide el caso de
  uso con la base real. Una medición HTTP de punta a punta queda como mejora.
- Es una sola máquina de desarrollo, con Docker Desktop sobre Windows; no es el servidor del piloto
  (VPS del equipo). Los números sirven para comparar, no como garantía de producción.
- Los datos son sintéticos y la carga es de un solo coordinador concurrente por hilo; el reporte lo usa
  solo coordinación, así que la concurrencia real esperada es baja.
- **No hay respaldo automático programado.** Los scripts existen y están probados; programarlos
  (cron en la VPS) y definir retención y copia fuera del servidor depende de E06/E07 y de la
  aprobación institucional (E01).
- El texto exacto de RNF-03, RNF-05 y RNF-08 no está en el repositorio (el SRS original no se migró).
  Aquí se cubre lo que el plan v0.3 pide para I23; la matriz de E07 debe enlazar este documento.

## 6. Criterios de cierre (issue #30)

- [x] Registro de ambiente, carga y latencias de la generación de reportes (secciones 1 y 2).
- [x] Prueba de respaldo y restauración de la base completa (sección 3).
- [x] Pruebas y evidencia pertinente, sin inventar resultados (`TestI23*`, `evidencia-i23/`).
- [ ] Revisión de otra persona (Víctor).
- [ ] PR integrado en `main`.
