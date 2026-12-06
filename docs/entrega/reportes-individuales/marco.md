# Reporte individual · Marco Antonio Zúñiga Peralta

**Rol:** dueño del flujo E (sesión: agenda, asistencia, minutos y reporte) y coordinador del equipo
desde el plan v0.4. **Revisa a:** Víctor · **Lo revisa:** Jhon · **Corte:** 06/12/2026

## Qué hice, por issue

| Issue | Sprint | Entrega | PR | Estado |
|---|---|---|---|---|
| E01 · Encaje institucional | S1 | Documento de límites del piloto: sin convenio no hay operación real ni promesa de crédito | #33 (PR del agente Copilot) | Cerrado |
| I05 · Sesión y asistencia base | S1 | Sesión de 60 min sobre una reserva; asistencia en la base, API y pantalla | #37, #45, #53 | Cerrado |
| I10 · Agenda, outbox y notificaciones | S2 | Agenda de tutor y escolar; outbox con reintento controlado; notificaciones internas y por correo | #48 | Cerrado |
| I11 · Asistencia y resultados completos | S2→S3 | Declaración de ambas partes, ausencia, resultado y plazos (ventanas de 24 h y 7 días) | #57 | Cerrado |
| I17 · Minutos verificados | S3 | Propuesta, aprobación sin autoaprobación, ajuste, disputa, resolución, anulación por cancelación y auditoría de solo inserción | #60 | Cerrado |
| I18 · Reporte y registro externo | S3 | CSV y PDF (escritor PDF propio, sin dependencias), seudónimos HMAC, constancia SHA-256 inmutable y aviso de RF-18 | #74 | Cerrado |
| E05 · Integración sesión → reporte | S3 | `TestE05RecorridoSesionAReporte` de punta a punta | #74 | Cerrado |
| Errores F-26 a F-30 | S3 | Cinco pruebas en rojo que demuestran defectos reales del flujo E, con su reproducción | #74 | Documentado |
| Patrón Strategy | S3 | `ExportadorReporte`: CSV y PDF intercambiables (abierto/cerrado) | #74 | Integrado |
| Swagger por sprint | S3 | Rutas del flujo E separadas por sprint en el contrato | #76 | Integrado |
| Estilo del frontend | S3 | Estilo institucional con Tailwind | #61 | Integrado |
| **I23 · Carga, respaldos y recuperación** | S4 | Medición de latencias; corrección de un N+1 (842 → 21.7 ms con 500 sesiones); respaldo y restauración probados con huella idéntica | rama `feature/i23-carga-respaldo-reporte` | Pendiente de revisión |
| **E07 · Entrega final** | S4 | SRS, matriz, guion, informe grupal y esta carpeta | rama `feature/e07-entrega-final` | En curso |

**Total en `main` al corte:** 11 PR integrados con mi cuenta (más el #33) y 53 commits (sin contar merges), contando los hechos con los dos nombres de autor que usé (`Marco Zuñiga` y `Marco Antonio Zúñiga Peralta`).

## Coordinación

- Plan v0.4: reparto para 3 personas, revisión circular y recortes declarados (I15, I23 por partes, E06 sintético).
- En el Sprint 3 junté en un solo PR (#74) varias ramas encadenadas que repetían el código (#68 a #72 y
  #75 se cerraron), y restauré pruebas borradas por error en otro PR (#66).
- Seguimiento del estado real en GitHub: issues abiertos sin código y pendientes de cierre (#21, #3, #9).

## Qué aprendí

- **Medir antes de optimizar:** con pocos datos el reporte parecía rápido, y el N+1 solo apareció con
  carga. Comparar el SHA-256 de la salida antes y después de optimizar dio una prueba objetiva de
  que el resultado no cambió.
- **Las pruebas en rojo a propósito** obligan a describir el defecto con precisión (pasos, esperado
  y obtenido), y además sirven de regresión cuando se corrige.
- **Clean Architecture por feature:** poner las reglas en el dominio hizo posible optimizar la
  persistencia de I23 sin tocar ninguna regla de negocio.
- **Ramas cortas desde `main`:** las ramas encadenadas del Sprint 3 costaron un día de limpieza.

## Qué falta de mi parte

- Revisión de I23 por Víctor e integración en `main`; cerrar #30.
- Cerrar E03 (#3) con la evidencia de PC2 o declararlo vencido.
- Confirmar el texto de los RNF con el SRS anterior y cerrar E07 con el corte final del 18/12.
- Revisar I19, I20 y E06 de Víctor.
