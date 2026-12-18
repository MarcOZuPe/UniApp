# SRS final · UniApp · Tutorías solidarias con estudiantes UNI

**Versión:** 1.0-borrador (E07) · **Corte:** 06/12/2026 · **Responsable:** Marco (E07, plan v0.4)
**Revisor:** Víctor · **Base:** SRS del proyecto anterior, plan v0.3 (10/10/2026) y plan v0.4 (04/11/2026).

> Propuesta académica independiente del curso CC3S2A. **No acredita autorización, convenio ni
> reconocimiento de la UNI** (E01). Toda la operación descrita usa datos sintéticos.

## 1. Propósito y alcance

UniApp conecta a escolares con estudiantes de la UNI que dan tutorías solidarias de 60 minutos.
Coordinación aprueba a los tutores, verifica los minutos dictados y obtiene un reporte trazable.
Es un MVP académico: no hay operación con menores reales mientras no existan aprobación
institucional y un protocolo de protección (plan v0.3, §10).

**Fuera de alcance:** pagos, reconocimiento oficial de créditos, integración con sistemas de la UNI o
del MINEDU (no se inventan API externas), sesiones presenciales y la operación con usuarios reales.

## 2. Actores

| Actor | Qué hace |
|---|---|
| Escolar | Busca oferta, reserva, declara asistencia, reporta incidentes y disputa minutos. |
| Apoderado | Vincula al escolar, autoriza su participación y puede retirar la autorización. |
| Tutor (estudiante UNI) | Presenta su expediente, publica disponibilidad, dicta la sesión, registra el resultado y propone minutos. |
| Coordinación | Revisa expedientes, cursos e incidentes, verifica minutos y descarga reportes. Nunca aprueba lo propio. |
| Administración | Gestiona coordinadores y consulta los registros del sistema. |

## 3. Arquitectura

- **Backend** en Go 1.22 con la librería estándar y `lib/pq` (ADR 0001), y **Clean Architecture
  por feature** (ADR 0002): `domain ← application ← adapters ← infrastructure`, con un test de
  arquitectura que lo hace cumplir en CI. Hay ocho *features*: acceso, catálogo, incidente, oferta,
  panel, reserva, sesión y tutor.
- **Frontend** en React 18 + Vite, con la misma separación (domain, application, adapters, presentation).
- **PostgreSQL 16**, con migraciones versionadas en `backend/migrations` y una tabla por flujo; la
  auditoría es de solo inserción (protegida por *triggers*).
- **Docker Compose**: db, backend (API en :8080 y Swagger en :8081) y frontend (:5173).
- **Contrato** OpenAPI en `docs/openapi.yaml`.
- Patrones documentados: Strategy (exportador del reporte), Adapter, Facade y Cadena de
  responsabilidad (`docs/flujo-a/diagrama_*.md`), y Outbox (notificaciones).

## 4. Requisitos funcionales

Títulos derivados de los issues del plan v0.3. La matriz `matriz-trazabilidad.md` da para cada uno
el issue, la prueba y el estado real al corte.

| RF | Descripción | Flujo | Estado al corte |
|---|---|---|---|
| RF-01 | Registro, ingreso, recuperación de clave, roles y permisos por rol | A | Implementado |
| RF-02 | Expediente del tutor con documentos en almacenamiento privado | B | Implementado |
| RF-03 | Revisión de coordinación: un tutor pendiente no publica; el aprobado tiene vencimiento | B | Implementado |
| RF-04 | Vínculo escolar–apoderado y autorización versionada; sin autorización vigente no hay reserva | A | Implementado |
| RF-05 | Catálogo de cursos y padrón escolar con origen y fecha, o muestra sintética identificada; solicitud de colegio faltante | B | Implementado |
| RF-06 | Perfil público del tutor sin constancias ni contactos privados; cursos aprobados por grado | B | Implementado |
| RF-07 | Disponibilidad semanal en slots de 60 minutos, con excepciones y sin solapamiento | C | Implementado |
| RF-08 | Cupo semanal que no se reduce por debajo de los compromisos existentes | C | Implementado |
| RF-09 | Búsqueda de oferta por curso y semana, en hora de Lima, que oculta lo que está a menos de 48 h o sin cupo | C | **No implementado como búsqueda** (I08 abierto) |
| RF-10 | Reserva con tema y objetivo, con la regla de 48 horas | D | Implementado |
| RF-11 | Adjuntos opcionales en la reserva | D | Implementado |
| RF-12 | Agenda del escolar y del tutor; confirmación y recordatorios por outbox con reintento controlado | E | Implementado |
| RF-13 | Reserva transaccional (sin carreras ni doble reserva) y adjuntos con cuarentena y enlaces privados | D | Implementado (con defectos conocidos F-10 y F-17) |
| RF-14 | Cancelar y reprogramar con historial; la regla de 48 h rige también para el nuevo horario | D | Implementado (#21 sin cerrar) |
| RF-15 | Asistencia declarada por ambas partes, ausencia reportada y resultado de la sesión | E | Implementado |
| RF-16 | Minutos verificados por coordinación, sin autoaprobación; la disputa congela, la cancelación suma 0 y los ajustes quedan auditados | E | Implementado |
| RF-17 | Reporte PDF y CSV con trazabilidad, escolares seudonimizados y constancia de cada descarga | E | Implementado |
| RF-18 | Reconocimiento oficial solo con evidencia externa, sin conexión ficticia (aviso permanente) | E | Implementado |
| RF-19 | Incidentes confidenciales: el denunciado no ve los adjuntos sensibles | A | Implementado |
| RF-20 | Justificaciones y apelaciones con reglas versionadas y decisiones motivadas | C | **No implementado** (I15, recorte del plan v0.4) |
| RF-21 | Retiro de la autorización y derechos del titular; retención de datos con plazos aprobados | A | Retiro implementado; **retención pendiente** (I19) |
| RF-22 | Panel de coordinación con métricas agregadas | B | Implementado |
| RF-23 | Auditoría de decisiones y cambios de reglas, sin borrado por operador | B | Implementado |

## 5. Requisitos no funcionales

> **Pendiente de confirmar:** el texto original de RNF-01 a RNF-08 está en el SRS anterior, que no
> está en el repositorio. La descripción de abajo se deduce de los issues que el plan les asigna; no
> se agregan metas numéricas que el equipo no haya fijado. Si el SRS original tiene metas, deben
> copiarse aquí tal cual y compararse con lo medido.

| RNF | Área | Cómo se verifica |
|---|---|---|
| RNF-01 | Seguridad de acceso: permisos por rol, sesiones y CSRF | Pruebas de `acceso`, origen permitido y cabeceras seguras (I19) |
| RNF-02 | Integridad bajo concurrencia y carga de la reserva | Pruebas de carreras de I09 y medición de I22 |
| RNF-03 | Rendimiento de la generación de reportes | Medición de I23: ambiente, carga y latencias |
| RNF-04 | Accesibilidad y respuesta de la búsqueda | I20 (teclado y accesibilidad) e I21 (latencia de la búsqueda) |
| RNF-05 | Respaldo y recuperación de la base | Prueba de I23: respaldo, pérdida simulada y restauración con huella idéntica |
| RNF-06 | Privacidad: documentos y datos de menores no expuestos | Almacenamiento privado (I02), seudónimos (I18), visibilidad de incidentes (I13) |
| RNF-07 | Integración continua y arranque reproducible | CI (gofmt, vet, pruebas con Postgres, Vitest), Docker Compose y recorridos E04, E05 y E07 |
| RNF-08 | Trazabilidad y auditoría | Outbox (I10), auditoría de solo inserción (I14, I17) y constancias inmutables (I18, I23) |
| RNF-09 | Calidad medida: cobertura y análisis estático | SonarCloud: Quality Gate aprobado, 0 bugs, 0 vulnerabilidades, 0 code smells, 83.0 % de cobertura (17/12/2026); detalle en `docs/cobertura-y-sonar.md` |

## 6. Reglas de negocio principales

- **48 horas:** no se reserva ni se reprograma con menos de 48 h de anticipación (RF-10, RF-14).
- **RN-03:** la hora la pone el servidor (hora de Lima), nunca el cliente.
- **RN-05:** al cancelar, el cupo se libera o se conserva según la regla de cancelación.
- **Minutos:** el máximo es 60 por sesión; solo suman los VERIFICADOS. La coordinación no aprueba lo
  que le concierne; la disputa congela; la cancelación anula y suma 0.
- **Reporte:** período de hasta 31 días; escolar como `ESC-` + HMAC; CSV protegido contra fórmulas;
  sin constancia no hay archivo.

## 7. Restricciones y supuestos

- Sin aprobación institucional (E01) solo hay demo sintética (E06). No se promete crédito académico.
- Normas por revisar antes de cualquier piloto real: Ley 29733 y su reglamento D.S. 016-2024-JUS
  (datos personales, en especial de menores) y la R.R. 2663-2024-UNI (créditos extracurriculares).
- El equipo pasó de 5 a 3 integrantes el 04/11/2026 (plan v0.4). Recortes declarados: I15 y,
  según el tiempo, I20 reducido a las pantallas críticas.

## 8. Historial

| Versión | Fecha | Cambio |
|---|---|---|
| v0.3 | 10/10/2026 | Plan por flujos verticales (5 integrantes) |
| v0.4 | 04/11/2026 | Reparto para 3 integrantes y revisión circular |
| 1.0-borrador | 06/12/2026 | SRS final con el estado real al corte (E07) |
