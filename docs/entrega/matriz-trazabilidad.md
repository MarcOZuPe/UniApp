# Matriz requisito → issue → prueba (E07)

**Corte:** 06/12/2026, `main` en `eafcc51` más las ramas de I23 y E07 (sin integrar todavía).
**Fuente de los requisitos:** plan v0.3, sección 7 (trazabilidad). Los IDs `PA-xx` son las pruebas de
aceptación del plan; la columna "Pruebas en el código" dice qué prueba automatizada las cubre hoy.
**Regla:** el estado sale del código y de GitHub, no de lo planificado. Lo que no se pudo comprobar
dice "verificar" y nombra a quien debe hacerlo.

Leyenda: ✅ implementado y probado · 🟡 parcial · ❌ no implementado · 🐞 hay una prueba en rojo
intencional (F-xx/B-xx) que documenta un defecto conocido.

## Requisitos funcionales

| RF | Requisito (según el issue) | Issue (GitHub) | Estado del issue | PA | Pruebas en el código | Documentación | Estado |
|---|---|---|---|---|---|---|---|
| RF-01 | Cuentas, roles y permisos | I01 (#4) | Cerrado 20/10 | PA-01 | `TestRolesYPermisos`, `TestRutasDeAdministracionYCoordinacion`, `TestTokenSesion*`, `Ingreso.test.jsx`, `Registro.test.jsx` | `docs/flujo-a/` | ✅ 🐞 B-10, F-12 |
| RF-02, RF-03 | Expediente de tutor y revisión de coordinación | I02 (#5) | Cerrado 22/10 | PA-02, PA-03 | `TestServicioTutorFlujoCompleto`, `TestRevisarExpediente`, `ExpedienteTutor.test.jsx`, `RevisarTutores.test.jsx` | `flujo-b/i02-expediente.md` | ✅ 🐞 B-16 |
| RF-04 | Escolares, apoderados y autorización | I06 (#10) | Cerrado 23/10 | PA-04 | `TestAutorizacionServiceCambiarYConsultar`, `TestRepositorioMemoriaVinculacionesYAutorizaciones`, `VincularEscolar.test.jsx` | `flujo-a/` (diagramas) | ✅ 🐞 F-09 |
| RF-05, RF-06 | Catálogo de cursos, padrón y perfil del tutor | I07 (#11) | Cerrado 23/10 | PA-05, PA-06 | `TestServicioCatalogoFlujoCompleto`, `TestServicioSolicitudesDeColegio`, `TestControladorTutorPerfilesPublicos`, `Catalogo.test.jsx` | `flujo-b/i07-catalogo-perfil.md` | ✅ |
| RF-07, RF-08 | Disponibilidad en slots de 60 min y cupo semanal | I03 (#6) | Cerrado 22/10 | PA-07, PA-08 | `TestValidarSlotsDetectaSolapamiento`, `TestCupoSemanalYCambios`, `TestF31NoDebeEliminarSlotConReserva` | `flujo-c/i03-disponibilidad.md` | ✅ |
| RF-09 | Búsqueda de oferta por curso y semana | I08 (#12) | **Abierto** | PA-09 | No hay ruta de búsqueda por curso y semana. Existe `GET /api/reserva/slots` (lista de horarios para reservar). | — | ❌/🟡 verificar Jhon |
| RF-10, RF-11 | Reserva con formulario, regla de 48 h y adjuntos | I04 (#7), I09 (#13) | Cerrados | PA-10, PA-11 | `TestControladorReservaFlujo`, `TestNuevaReservaYValidaciones`, `TestMotivoPorTiempo`, `FormularioReserva.test.jsx` | `flujo-d/i04-reserva.md`, `evidencia-i04.md` | ✅ 🐞 B-12 |
| RF-12 | Agenda, outbox y notificaciones | I10 (#14) | Cerrado 29/10 | PA-12 | `outbox_test.go`, `repo_outbox_postgres_test.go`, `Agenda.test.jsx`, `Notificaciones.test.jsx` | `flujo-e/pruebas-flujo-e.md` | ✅ 🐞 F-04, F-14 |
| RF-13 | Reserva transaccional y adjuntos protegidos | I09 (#13) | Cerrado 22/10 | PA-13 | `TestAnalizadorYAdjuntos`, `TestPresentarReservasYAdjuntos` | `flujo-d/i09-reserva-transaccional.md`, `evidencia-i09.md` | ✅ 🐞 F-10, F-17 |
| RF-14 | Cancelar y reprogramar con historial | I16 (#21) | **Abierto** (código integrado en PR #79) | PA-14 | `TestI16CancelarReservaConHistorial`, `TestI16ReprogramarReserva`, `TestI16NoSePuedeCancelarDosVeces`, `TestI16NoSeCancelaUnaSesionEmpezada` | `flujo-d/i16-cancelacion.md` | ✅ falta cerrar #21 |
| RF-15 | Asistencia de ambas partes, ausencia y resultado | I05 (#8), I11 (#15) | Cerrados | PA-15 | `TestI05*` (5), `TestI11*` (20), `DetalleSesion.test.jsx` | `flujo-e/i11-asistencia-resultados.md` | ✅ |
| RF-16 | Minutos verificados y ajustes auditados | I17 (#22) | Cerrado 27/11 | PA-16 | `TestI17*` (17), `TestI17FlujoCompletoHTTP`, `Minutos.test.jsx`, `RevisionMinutos.test.jsx` | `flujo-e/i17-minutos-verificados.md` | ✅ 🐞 F-06, F-26 a F-30 |
| RF-17, RF-18 | Reporte PDF/CSV seudonimizado; registro externo sin conexión ficticia | I18 (#23) | Cerrado 27/11 | PA-17, PA-18 | `TestI18*` (28), `TestE05RecorridoSesionAReporte`, `ReporteMinutos.test.jsx` | `flujo-e/i18-reporte.md` | ✅ |
| RF-19 | Incidentes confidenciales | I13 (#18) | Cerrado 20/11 | PA-19 | `TestAlcance*` (visibilidad por rol), `TestServicioIncidenteRegistrarListarYRevisar`, `Incidentes.test.jsx` | `flujo-a/i13-incidentes.md` | ✅ 🐞 F-11 |
| RF-20 | Justificaciones y apelaciones | I15 (#20) | **Abierto** | PA-20 | Sin código ni pruebas en `main`. | — | ❌ (recorte previsto en el plan v0.4, §6) |
| RF-21 | Retiro de autorización, derechos y retención | I06 (#10), I12 (#17), I19 (#26) | I06 e I12 cerrados; **I19 abierto** | PA-21 | Retiro: `TestAutorizacionService*`, `PanelEscolares.test.jsx`. Retención: sin código. | — | 🟡 verificar Víctor |
| RF-22, RF-23 | Panel de coordinación con métricas y auditoría | I14 (#19) | Cerrado 26/11 | PA-22, PA-23 | `TestControladorPanelMetricasYAuditoria`, `TestServicioPanelAutorizaYNormaliza`, `Coordinacion.test.jsx` | `flujo-a/i14-panel.md` | ✅ 🐞 F-04 |

## Requisitos no funcionales

El texto original de los RNF está en el SRS anterior, que no se migró al repositorio. La columna
"Área" sale de los issues que el plan v0.3 asigna a cada RNF. **Hay que confirmarla con el SRS
antes de la entrega** (ver `srs-final.md`, §5).

| RNF | Área (según los issues asignados) | Issues | Evidencia hoy | Estado |
|---|---|---|---|---|
| RNF-01, RNF-06 | Seguridad de acceso: permisos, CSRF, sesiones | I01, I19, I20 | Pruebas de `acceso` (token firmado, invalidación al cambiar la clave o desactivar); `CabecerasSeguras` y `OrigenPermitido` en cada API | 🟡 I19 e I20 abiertos |
| RNF-02 | Concurrencia y carga de la reserva | I09, I22 | `TestRepositorioMemoriaConcurrencia`, `TestF10...SubidasConcurrentes` (en rojo); sin medición de carga | 🟡 I22 abierto (Jhon) |
| RNF-03, RNF-05 | Rendimiento del reporte; respaldo y recuperación | I23 | `i23-carga-respaldo.md`: p50 de 21.7 ms con 500 sesiones; restauración comprobada con huella SHA-256 idéntica | ✅ (rama de I23, sin integrar) |
| RNF-04 | Accesibilidad y latencia de la búsqueda | I20, I21 | Sin evidencia todavía | ❌ I20 e I21 abiertos |
| RNF-07 | Integración continua y recorrido de punta a punta | E02, E04, E05, E07 | CI con `gofmt`, `go vet`, pruebas con Postgres y Vitest; `TestE05RecorridoSesionAReporte` | ✅ (E04 #9 sigue abierto) |
| RNF-08 | Trazabilidad: auditoría y registro de eventos | I10, I14, I23 | Outbox de I10; auditoría de solo inserción de I14 e I17; constancias inmutables de I18; I23 comprueba que siguen inmutables tras restaurar | ✅ |

## Issues de equipo

| ID | Issue | Estado | Responsable (v0.4) | Evidencia o pendiente |
|---|---|---|---|---|
| E01 | #1 Encaje institucional | Cerrado 23/10 | Marco | Sin convenio: todo es demo sintética. Lo exige el aviso de RF-18. |
| E02 | #2 Esqueleto del repositorio | Cerrado 19/10 | Víctor | ADR 0001 y 0002, CI, hooks. |
| E03 | #3 Evidencia PC2 | **Abierto** | Marco | Cerrar con el enlace a la evidencia de PC2 o declararlo vencido. |
| E04 | #9 Integración del sprint 2 | **Abierto** | Jhon | Depende de I08. |
| E05 | #16 Recorrido sesión → reporte | Cerrado 27/11 | Marco | `TestE05RecorridoSesionAReporte`, `flujo-e/e05-recorrido.md`. |
| E06 | #24 Piloto o simulación | **Abierto** | Víctor | Sin aprobación de E01: solo demo sintética, con la limitación explícita. |
| E07 | #25 Entrega final | **En curso** | Marco | Esta carpeta (`docs/entrega/`). |

## Defectos conocidos (pruebas en rojo a propósito)

El CI las excluye con `scripts/pruebas-verificacion.sh`, y cada una pasa a verde cuando se corrige.
Al corte siguen en rojo, entre otras: F-04, F-06, F-14 y F-17 (flujo E y otros, de #66), F-26 a F-30
(flujo E, `flujo-e/errores-flujo-e.md`), F-09 a F-12, B-09 a B-21 (otros flujos). La lista exacta sale
de ejecutar `./scripts/probar-tests-docker.sh`. **Para la entrega, cada dueño debe decir cuáles
corrigió en S4 y cuáles quedan declarados como deuda.**

## Pendiente para cerrar esta matriz (antes del 18/12)

1. Jhon: confirmar el estado de RF-09 (I08) y de RF-20 (I15), cerrar #21 y adjuntar la medición de I22.
2. Víctor: confirmar RF-21 (retención de I19) y RNF-04 (accesibilidad de I20); enlazar E06.
3. Marco: integrar I23, confirmar el texto de los RNF con el SRS y cerrar E03.
4. Volver a correr la suite y actualizar el corte, el conteo de pruebas y los F-xx que sigan abiertos.
