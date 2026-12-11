# Informe grupal · UniApp · CC3S2A

**Versión:** borrador actualizado al 11/12/2026 (E07). Se cierra cuando estén integrados los issues del Sprint 4.
**Equipo actual:** Víctor Hugo Cadillo Gutiérrez, Jhon Adelmo Lorenzo Ccancce y Marco Antonio Zúñiga Peralta.
**Integrantes que se retiraron el 04/11/2026:** Mateo Lorenzo Torres Fuero y Miguel Ángel Méndez Gonzalo.

## 1. Resumen

UniApp es una aplicación web para tutorías solidarias de estudiantes de la UNI con escolares.
Cubre el ciclo completo con datos sintéticos: cuentas y autorización de apoderados, expediente
y revisión del tutor, disponibilidad, reserva, sesión con asistencia, minutos verificados y reporte
trazable. No tiene convenio ni reconocimiento de la UNI (E01), así que **no se operó con usuarios
reales**: el piloto se reemplaza por una demo sintética con esa limitación explícita (E06).

## 2. Organización

- **Flujos verticales** (plan v0.3): cada integrante es dueño de un flujo completo (vista, API,
  modelo, pruebas y documentación).
- **Reasignación (plan v0.4, 04/11/2026)** tras la salida de dos integrantes: Víctor A + B, Jhon C + D y
  Marco E + coordinación. Revisión cruzada circular: Víctor revisa a Jhon, Jhon a Marco y Marco a Víctor.
- **Arquitectura:** el plan decía MVC; el equipo adoptó **Clean Architecture por feature** (ADR 0002),
  verificada con un test de arquitectura en el CI.
- **Proceso:** una rama por issue, PR con revisión, Conventional Commits validados por hooks
  (`.githooks`) y CI con `gofmt`, `go vet`, pruebas con Postgres 16 y Vitest. Tablero Kanban con automatización.

## 3. Sprints

| Sprint | Período | Resultado real |
|---|---|---|
| S1 | 10–16/10 | Esqueleto (E02), cuentas (I01), expediente (I02), disponibilidad (I03), reserva base (I04) y sesión base (I05). |
| S2 | 17/10–06/11 | Autorización (I06), catálogo (I07), reserva transaccional (I09) y agenda/outbox (I10). **I08 y E04 no se cerraron.** I11 pasó a S3. |
| S3 | 07–27/11 | Retiro de autorización (I12), incidentes (I13), panel (I14), cancelación (I16, código integrado), minutos (I17), reporte (I18) y recorrido E05. **I15 no se hizo.** |
| S4 | 28/11–18/12 | En curso. I23 integrado (#82) y configuración de Sonar (#84). I19, I20, I21, I22, E06 y E07 en curso al 11/12. |

## 4. Números del repositorio (al 11/12/2026, rama `main`)

| Dato | Valor |
|---|---|
| Issues cerrados / total | 20 / 31 (incluye #31, que era de prueba) |
| PR integrados | 43 |
| Commits sin merges | 249 |
| Pruebas Go (`func Test…`) por feature | sesión 129 · acceso 37 · incidente 19 · reserva 17 · catálogo 13 · tutor 13 · panel 8 · oferta 7 |
| Archivos de prueba del frontend | 41 (Vitest + Testing Library) |
| Migraciones | 26 archivos `.up.sql` |

Los conteos de pruebas incluyen las pruebas en rojo a propósito (F-xx/B-xx), que documentan
defectos reales y el CI excluye hasta que se corrigen.

## 5. Calidad y evidencia

- **Pruebas que revelan defectos:** en el Sprint 3 el equipo escribió pruebas que fallan a propósito
  para demostrar bugs reales (F-01 a F-31, B-09 a B-21), con su reproducción documentada
  (`flujo-c/errores-flujo-c.md`, `flujo-e/errores-flujo-e.md`).
- **Carga y recuperación (I23):** el reporte de 500 sesiones bajó de 842 ms a 21.7 ms (p50) al
  quitar un patrón N+1, sin cambiar un byte de la salida. La base se respaldó, se borró y se
  restauró con la misma huella SHA-256. Ver `flujo-e/i23-carga-respaldo.md`.
- **Calidad estática (SonarQube):** Quality Gate aprobado, 0 bugs, 0 vulnerabilidades, 0 code smells
  y cobertura de 60.4 % (backend 52.6 %, frontend 71.3 %). Ver `cobertura-y-sonar.md` (#85).
- **Concurrencia de la reserva (I22) y endurecimiento de acceso y accesibilidad (I19, I20):** issues
  abiertos al 11/12 (#29, #26 y #27), sin medición todavía; no se presentan resultados.
- Trazabilidad completa en `matriz-trazabilidad.md`.

## 6. Lo que no se hizo y por qué

| Pendiente | Motivo | Cómo se declara |
|---|---|---|
| I08 · Búsqueda por curso y semana | Era de Mateo; se reasignó a Jhon junto con C y D | Hay un listado de horarios para reservar, pero no la búsqueda con filtros |
| I15 · Apelaciones | Tamaño L; el plan v0.4 (§6) lo marca como primer recorte | Fuera de alcance |
| E06 · Piloto real | Sin aprobación institucional ni protocolo de menores (E01) | Demo sintética con la limitación explícita |
| Respaldo programado | Requiere el servidor del piloto | Scripts probados en I23; falta el cron y la política de retención |

## 7. Lecciones aprendidas

Lecciones de Marco, en primera persona. Víctor y Jhon pueden agregar las suyas en un PR aparte.

- **Marco:** medir antes de optimizar. El reporte parecía rápido con pocos datos de prueba, y solo
  con 500 sesiones apareció el N+1. Además, comparar la huella del archivo antes y después da una
  prueba objetiva de que la optimización no cambió el resultado.
- **Marco:** con ramas encadenadas en el Sprint 3, varios PR repetían el mismo código (#68 a #72) y
  hubo que cerrarlos y juntar todo en #74. En S4 uso una rama por issue, basada en `main`.

## 8. Enlaces

| Qué | Dónde |
|---|---|
| Repositorio | https://github.com/MarcOZuPe/UniApp |
| Tablero | GitHub Projects del repositorio |
| Contrato API | `docs/openapi.yaml` · Swagger en http://localhost:8081/swagger/ con Docker Compose |
| SRS | `docs/entrega/srs-final.md` |
| Matriz | `docs/entrega/matriz-trazabilidad.md` |
| Guion | `docs/entrega/guion-exposicion-final.md` |
| Reportes individuales | `docs/entrega/reportes-individuales/` |
| Demo en servidor (VPS del curso, datos sintéticos) | Aplicación: http://159.195.245.124:8084 · Swagger: http://159.195.245.124:8086/swagger/ (respondían el 11/12/2026) |
