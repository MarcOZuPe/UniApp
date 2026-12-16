# I19 · Retención de datos y endurecimiento de acceso

**Fecha:** 2026-12-12
**Alcance:** job de retención con plazos aprobados, excepciones auditadas,
endurecimiento CSRF/sesiones del flujo A y cierre de defectos críticos previos al piloto.

## 1. Job de retención

`backend/cmd/api/retencion.go` construye el servicio y lo ejecuta al arrancar y
cada **6 horas**. También puede dispararse manualmente desde la API.

El job elimina datos **solo** si existe una política aprobada y guardada en
`retencion_politicas`. No hay plazos hardcodeados en el código: la migración
`022_retencion.up.sql` siembra los valores iniciales y cada cambio exige una nueva
aprobación con actor y fecha.

| Tipo | Plazo inicial | Qué elimina |
|---|---:|---|
| `evidencias_incidente` | 365 días | filas de `incidente_evidencias` y su archivo |
| `adjuntos_reserva` | 180 días | filas de `reserva_adjuntos` y su archivo |
| `documentos_tutor` | 365 días | filas de `tutor_documentos` y su archivo |
| `sesiones_expiradas` | 30 días | sesiones de autenticación vencidas |

Reglas:

- el corte es `ahora - plazo_dias`;
- una excepción vigente excluye su `referencia_id`;
- las excepciones vencidas o revocadas no protegen nada;
- si no existe política para un tipo, el job falla y no borra ese tipo;
- los archivos se borran después de confirmar la transacción de base de datos;
- el resultado se audita en `logs_sistema` con categoría `retencion`.

## 2. Excepciones auditadas

`retencion_excepciones` guarda:

- tipo y referencia protegida;
- motivo obligatorio (10–500 caracteres);
- administrador que la aprobó;
- fecha de creación y de expiración;
- revocación con actor y fecha.

Crear o revocar una excepción escribe en la bitácora inmutable
(`retencion.excepcion_creada`, `retencion.excepcion_revocada`). Una excepción no
puede durar más de 10 años ni quedar sin vencimiento.

## 3. API de administración

Todas requieren sesión y `administracion:acceder`:

| Método | Ruta | Uso |
|---|---|---|
| GET | `/api/administracion/retencion/politicas` | Listar plazos aprobados |
| PUT | `/api/administracion/retencion/politicas/{tipo}` | Aprobar nuevo plazo |
| GET | `/api/administracion/retencion/excepciones` | Listar excepciones |
| POST | `/api/administracion/retencion/excepciones` | Crear excepción auditada |
| DELETE | `/api/administracion/retencion/excepciones/{id}` | Revocar excepción |
| POST | `/api/administracion/retencion/ejecutar` | Ejecutar el job y auditar |

Las respuestas de error siguen el contrato común (`codigo`, `mensaje`, `campos`).

## 4. Endurecimiento de acceso

### CSRF

`OrigenPermitido` ahora exige `Origin` o, en su defecto, `Referer` para todo
método que cambia estado. Una petición `POST`, `PUT`, `DELETE` o `PATCH` sin
ninguno de los dos se rechaza con `403 origen_no_permitido`, aunque la cookie de
sesión sea válida. La cookie de sesión mantiene `SameSite=Strict`, `HttpOnly` y
`Secure` cuando la configuración lo exige.

### Sesiones del flujo A

- la sesión del servidor debe existir y no estar vencida;
- una sesión vencida se elimina al detectarse;
- cerrar sesión elimina la fila de `sesiones`;
- cambiar la clave revoca todas las sesiones del usuario;
- desactivar un coordinador o coordinador general revoca sus sesiones;
- el middleware sigue comprobando `activo` en cada petición como segunda barrera.

## 5. Pruebas agregadas

- `application/retencion/servicio_test.go`: plazos, excepciones, auditoría,
  exclusión de excepciones vencidas/revocadas y borrado de archivos.
- `adapters/http/retencion/controlador_test.go`: permisos de administrador,
  alta de política, excepción auditada, ejecución y rechazo de JSON adicional.
- `adapters/http/acceso/middleware_csrf_test.go`: peticiones sin origen,
  origen ajeno, referer válido y mismo host.
- `application/acceso/sesion_endurecida_test.go`: sesión vencida eliminada,
  cambio de clave y desactivación.
- `migrations/migrations_test.go`: plazos iniciales y categorías de auditoría.

## 6. Defectos críticos antes del piloto

Los defectos que bloqueaban el piloto quedaron corregidos y sus pruebas están en
verde: F-01, F-04, F-05, F-06, F-08, F-09, F-10, F-11, F-12, F-13, F-14, F-17,
F-22, F-23, B-09, B-10, B-12, B-13, B-14, B-16, B-17, B-19 y los del flujo E
F-26 a F-30. La suite backend y frontend completa pasa sin fallos.

## 7. Operación

- `INCIDENT_EVIDENCE_DIR`, `RESERVA_ATTACHMENTS_DIR` y
  `TUTOR_DOCUMENTS_DIR` deben apuntar a los mismos directorios usados por sus
  flujos para que el job borre también los archivos.
- El job no toca la bitácora ni la auditoría: son inmutables por diseño.
- Una base ya migrada debe aplicar `022_retencion` antes de arrancar el job.
