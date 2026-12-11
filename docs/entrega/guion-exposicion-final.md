# Guion de la exposición final (E07)

**Equipo:** Víctor Cadillo, Jhon Lorenzo y Marco Zúñiga · **Duración objetivo:** 20 minutos + preguntas
**Coordina:** Marco · **Demo:** Docker Compose local con datos sintéticos (sin internet si es posible)

Regla del equipo: **no se muestra nada que no corra en la demo o en la evidencia.** Lo que no se
terminó se dice como pendiente o como recorte, con el motivo.

## Estructura y tiempos

| # | Bloque | Quién | Min | Qué mostrar |
|---|---|---|---:|---|
| 1 | Problema, alcance y límites | Marco | 2 | Tutorías solidarias UNI → escolares. Sin convenio con la UNI (E01): todo es demo sintética. |
| 2 | Cómo trabajamos | Marco | 2 | Flujos verticales, salida de 2 integrantes (v0.4), revisión circular, CI y hooks, Clean por feature (ADR 0002). |
| 3 | Flujos A y B: acceso, apoderados, incidentes, tutor y panel | Víctor | 4 | Registro → vínculo con apoderado → autorización; expediente y revisión; incidente confidencial; panel. |
| 4 | Flujos C y D: oferta y reserva | Jhon | 4 | Disponibilidad y cupo → reserva con 48 h y adjuntos → cancelar y reprogramar con historial. |
| 5 | Flujo E: sesión → minutos → reporte | Marco | 4 | Asistencia → propuesta → aprobación o disputa → reporte CSV/PDF con constancia. |
| 6 | Calidad: pruebas, defectos y carga | Los tres (1 min c/u) | 3 | Pruebas en verde y F-xx en rojo a propósito; I22 (Jhon), I23 (Marco), I19/I20 (Víctor). |
| 7 | Cierre: qué falta y qué aprendimos | Marco | 1 | Matriz de trazabilidad: implementado, parcial y recortado. |

## Recorrido de la demo (un solo hilo de punta a punta)

Cuentas sembradas (`SEED_SYNTHETIC=true`, clave `Dev-Passw0rd!2026`): `coord.prueba@example.test`,
`tutor.prueba@uni.edu.pe`, `escolar.prueba@example.test`.

1. **Coordinación** aprueba al tutor (flujo B).
2. **Tutor** publica su disponibilidad (flujo C).
3. **Escolar** reserva un horario a más de 48 h (flujo D) y aparece en la **agenda** de ambos con la notificación (I10).
4. Se usa una sesión ya terminada de los datos de demo: los dos **declaran asistencia** y el tutor **propone 45 min** (I11, I17).
5. **Coordinación** aprueba → el total del tutor suma 45; se muestra una **disputa** que congela el registro.
6. **Coordinación** descarga el **reporte CSV/PDF** y enseña la constancia con su SHA-256 (I18).
7. **Cancelar** una reserva y volver a generar el reporte: esa sesión aparece anulada y suma 0 (I16 + I17).

Plan B si la demo falla: capturas en `presentacion/evidencia/` y el recorrido automático
`TestE05RecorridoSesionAReporte` en vivo (`go test -run E05`, en Docker).

## Bloque 6 · datos que se pueden citar (medidos)

- **I23:** reporte de 500 sesiones: p50 de 842 ms → **21.7 ms** tras quitar el N+1, con un SHA-256
  idéntico antes y después. El respaldo se restauró tras borrar la base y dio la misma huella.
  Fuente: `docs/flujo-e/i23-carga-respaldo.md`.
- **SonarQube:** Quality Gate aprobado con 0 bugs, 0 vulnerabilidades y 0 code smells; cobertura de
  60.4 %. Fuente: `docs/cobertura-y-sonar.md` (#85).
- **I22, I19 e I20:** issues abiertos al 11/12 (#29, #26 y #27), sin medición todavía. No se citan
  metas sin medir.

## Preguntas probables

| Pregunta | Respuesta corta | Quién |
|---|---|---|
| ¿Por qué no se conecta con la UNI? | No hay convenio (E01). Simular la conexión sería engañoso; el reporte lo dice en cada página (RF-18). | Marco |
| ¿Cómo evitan la doble reserva? | Reserva transaccional con bloqueo y pruebas de carreras (I09). | Jhon |
| ¿Qué pasa si se cae la base? | Respaldo con `pg_dump` y restauración probada con huella idéntica (I23). Falta programarlo en el servidor. | Marco |
| ¿Por qué hay pruebas en rojo? | Son defectos reales documentados (F-xx/B-xx); el CI las excluye y pasan a verde cuando se corrigen. | Víctor |
| ¿Por qué Clean y no MVC, como decía el plan? | ADR 0002: las reglas quedan en el dominio, sin depender de HTTP ni de SQL; un test de arquitectura lo hace cumplir. | Víctor |
| ¿Qué no llegaron a hacer? | Búsqueda por curso y semana (I08) y apelaciones (I15), recortadas al quedar 3 personas; la retención (I19) se declara si no se termina. | Jhon / Víctor |

## Antes del día de la exposición

- [ ] `main` con I22, I23, I19 e I20 integrados (o declarados como pendientes).
- [ ] `docker compose up -d --build` en la laptop que se usará, con los datos de demo cargados.
- [ ] Matriz y SRS con el corte final (`docs/entrega/`).
- [ ] Ensayo con cronómetro: cada bloque dentro de su tiempo.
