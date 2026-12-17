# Manual de usuario · Flujo E: sesión, asistencia, minutos y reporte

**Responsable:** Marco Zúñiga · **Issues:** I05, I10, I11, I17, I18 · **Versión:** diciembre 2026

Este manual explica qué hace cada rol desde que una tutoría está reservada hasta que sus minutos
aparecen en el reporte. Todas las horas se muestran en **hora de Lima (UTC−05:00)**.

> Ambiente de prueba con datos sintéticos. Cuentas de demostración (con `SEED_SYNTHETIC=true`):
> `tutor.prueba@uni.edu.pe`, `escolar.prueba@example.test` y `coord.prueba@example.test`.
> Cómo levantar la aplicación: [`docs/levantar-local.md`](../levantar-local.md).

## Resumen del recorrido

| Paso | Quién | Dónde | Qué hace |
|---|---|---|---|
| 1 | Escolar y tutor | **Mi agenda** / **Notificaciones** | Ven la tutoría confirmada y sus recordatorios |
| 2 | Escolar y tutor | **Detalle de tutoría** | Cada uno declara su asistencia (o el escolar reporta su ausencia) |
| 3 | Tutor | **Detalle de tutoría** | Registra el resultado de la tutoría |
| 4 | Tutor | **Detalle de tutoría → Minutos** | Propone los minutos realmente dictados (1 a 60) |
| 5 | Escolar o tutor | **Detalle de tutoría → Minutos** | Si no está de acuerdo, abre una disputa con un motivo |
| 6 | Coordinación | **Verificar minutos** | Aprueba, ajusta o resuelve la disputa |
| 7 | Coordinación | **Reporte de minutos** | Descarga el reporte CSV o PDF de un periodo |

## 1. Agenda y notificaciones (escolar y tutor)

- En el menú, **Mi agenda** lista las próximas tutorías y las pasadas. Desde ahí se abre el
  **Detalle de tutoría** de cada sesión.
- **Notificaciones** (*Mis notificaciones*) muestra las confirmaciones y los recordatorios de tus
  tutorías, hasta las últimas 100. Si no hay ninguna, aparece *"Aún no tienes notificaciones."*

![Agenda del escolar](../evidencia-equipo/D01-escolar-agenda.png)
![Notificaciones del escolar](../evidencia-equipo/D03-escolar-notificaciones.png)

## 2. Declarar asistencia o reportar ausencia (escolar y tutor)

En **Detalle de tutoría**, el bloque *Información de la tutoría* muestra la reserva, el tutor, el
escolar, el inicio, el fin y la duración (60 minutos). En *Asistencias*:

1. Pulsa **Declarar mi asistencia**. Verás *"Tu asistencia fue declarada correctamente."* y tu estado
   pasa a *Declarada*.
2. El escolar que no pudo asistir pulsa **Reportar mi ausencia**.

Reglas:
- Cada persona declara **solo su propia** asistencia o ausencia; no se pueden marcar las dos para la
  misma sesión.
- Los botones solo se activan dentro del plazo de la sesión; fuera de él la pantalla lo indica.

## 3. Registrar el resultado (tutor)

En *Resultado de la tutoría* el tutor describe lo ocurrido (de 1 a 2 000 caracteres) y pulsa
**Registrar resultado**. Se registra **una sola vez** y no acredita minutos por sí mismo.

## 4. Proponer los minutos (tutor)

En la sección *Minutos* del detalle, el tutor escribe los **minutos realmente dictados** (entero de
1 a 60) y pulsa **Proponer minutos**. Aparece *"Minutos propuestos. Coordinación los revisará."*

Solo se pueden proponer si:
- la sesión ya **terminó** (antes aparece *"Podrás proponer los minutos cuando termine la sesión."*);
- **tutor y escolar declararon asistencia**; si el escolar reportó su ausencia, no se puede;
- se está dentro del plazo de 7 días después del fin de la sesión.

> **Nada suma al total hasta que coordinación lo verifica.** Los minutos propuestos, en disputa o de
> una reserva cancelada suman 0.

## 5. Disputar los minutos (escolar o tutor)

Si el escolar no está de acuerdo con lo propuesto o lo verificado, o el tutor con un verificado menor
al que propuso, escribe el **Motivo de la disputa** y pulsa **Disputar minutos**. Aparece *"Disputa registrada. Los
minutos quedan congelados."* Mientras dure la disputa, la sesión suma 0.

La resolución de coordinación es final: después de ella ya no aparece **Disputar minutos** para nadie.

## 6. Verificar los minutos (coordinación)

En el menú de coordinación, **Verificar minutos** abre la *Revisión de minutos*: una bandeja con los
registros propuestos y en disputa. Para cada uno:

| Acción | Cuándo | Resultado |
|---|---|---|
| **Aprobar N min** | Los minutos propuestos son correctos | Pasan a verificados y suman al total |
| **Ajustar minutos** | Hay que corregir el valor | Se indica *Ajustar a* y un motivo, que queda en la auditoría |
| **Resolver la disputa** | El registro está en disputa | Se fijan los *Minutos finales* (0 a 60) con un motivo; la resolución es final |

- Quien coordina **no puede verificar** una sesión en la que participó.
- Cada acción guarda quién, cuándo, el valor anterior, el nuevo y el motivo (auditoría inmutable).
- Si la reserva fue cancelada, el registro queda **anulado** y suma 0.

![Revisión de minutos](../evidencia-equipo/E01-coordinador-minutos.png)

## 7. Descargar el reporte de minutos (coordinación)

En **Reporte de minutos**:

1. Elige el **Periodo**, de hasta 31 días (las fechas se interpretan en hora de Lima y el día de fin se incluye).
2. Opcional: escribe el **ID del tutor**; vacío incluye a todos los tutores.
3. Pulsa **Descargar CSV** o **Descargar PDF**.

El reporte:
- lleva el aviso **"Sin validez oficial"** (no hay convenio con la UNI para reconocer horas);
- muestra al escolar **seudonimizado** (`ESC-…`), nunca su identificador real;
- deja una **constancia de descarga** con la huella **SHA-256** del archivo, visible en *Constancias
  de descarga* (formato, filas, fecha de generación y huella).

![Reporte de minutos](../evidencia-equipo/E02-coordinador-reportes.png)

## Mensajes frecuentes

| Mensaje | Qué significa | Qué hacer |
|---|---|---|
| *Podrás proponer los minutos cuando termine la sesión.* | La sesión aún no termina | Esperar a la hora de fin |
| *Solo se pueden proponer si tutor y escolar declararon asistencia.* | Falta una declaración o hubo ausencia | Pedir al escolar que declare su asistencia |
| *Disputa registrada. Los minutos quedan congelados.* | Hay una disputa abierta | Coordinación debe resolverla |
| *la reserva de la sesion esta cancelada; sus minutos suman cero* | La reserva de esa tutoría se canceló | Nada: sus minutos quedan *Anulado por cancelación (suma 0)* |
| *No hay minutos pendientes de revisión.* | La bandeja de coordinación está vacía | Nada que hacer |
| *Aún no se ha descargado ningún reporte.* | No hay constancias todavía | Descargar un reporte |
| *Sesión no disponible* | La sesión no existe o no eres participante | Volver al inicio y abrirla desde la agenda |
