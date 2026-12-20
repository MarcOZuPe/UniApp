# Entrega final (E07) · UniApp

**Responsable:** Marco (integrador, plan v0.4) · **Revisor:** Víctor · **Issue:** #25
**Estado:** borrador actualizado al 11/12/2026. Se cierra con el corte del 18/12/2026, cuando estén integrados
los issues del Sprint 4 (I19 a I23 y E06), de los que depende.

| Documento | Contenido |
|---|---|
| [`srs-final.md`](srs-final.md) | Requisitos funcionales y no funcionales, con el estado real al corte |
| [`matriz-trazabilidad.md`](matriz-trazabilidad.md) | Requisito → issue → prueba de aceptación → prueba en el código → estado |
| [`guion-exposicion-final.md`](guion-exposicion-final.md) | Bloques, tiempos, recorrido de la demo y preguntas probables |
| [`informe-grupal.md`](informe-grupal.md) | Organización, sprints, números del repositorio, pendientes y lecciones |
| [`reportes-individuales/`](reportes-individuales/) | Marco (completo); Víctor y Jhon (con sus datos de GitHub, los completan ellos); integrantes retirados |
| [`documentos/`](documentos/) | Manual de usuario (PDF y Word), manual de instalación, matriz de trazabilidad, casos de uso e historias, casos de prueba y de éxito, requisitos RF y RNF, pruebas de estrés y análisis de Sonar con cobertura |

## Cómo levantar la demo

```bash
cp .env.example .env            # valores de desarrollo
docker compose up -d --build    # front :5173 · API :8080 · Swagger :8081/swagger/
```

Cuentas sintéticas (con `SEED_SYNTHETIC=true`): `coord.prueba@example.test`,
`tutor.prueba@uni.edu.pe` y `escolar.prueba@example.test`, con clave `Dev-Passw0rd!2026`.

## Lista de cierre

- [ ] I19, I20, I21, I22 e I23 integrados en `main`, o declarados en la matriz.
- [ ] E06: demo sintética con la limitación explícita (Víctor).
- [ ] Texto de RNF-01 a RNF-08 confirmado con el SRS anterior (`srs-final.md`, §5).
- [ ] Matriz y conteos actualizados con la suite del corte final.
- [ ] Reportes de Víctor y Jhon completados por ellos.
- [ ] Ensayo de la exposición con cronómetro.
- [ ] Issues #3 (E03), #9 (E04), #12 (I08), #20 (I15) y #21 (I16) cerrados o declarados.
