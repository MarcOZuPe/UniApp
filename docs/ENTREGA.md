# Entrega del Sprint 3

Resumen para quien revisa el repositorio. El detalle técnico está en `docs/` y en el informe del sprint.

## Qué incluye esta entrega

| Pieza | Dónde |
|---|---|
| Evidencia por rol, caso de uso e historia | `docs/evidencia-equipo/` (28 capturas + `MATRIZ.md`) |
| Evidencia de errores de interfaz | `docs/evidencia-errores/` |
| Evidencia de I16 (cancelar y reprogramar) | `docs/flujo-d/evidencia-i16/` |
| Diagrama entidad-relación | `docs/modelo-datos.md` (Mermaid, PR #80) |
| Cómo levantar en local | `docs/levantar-local.md` y `scripts/levantar-local.ps1` |
| Retención y endurecimiento I19 | `docs/flujo-a/i19-retencion-endurecimiento.md` |
| Tutor y accesibilidad I20 | `docs/flujo-b/i20-tutor-accesibilidad.md` |
| Clasificar fallos esperados vs reales | `scripts/clasificar-fallos.sh` y `scripts/clasificar-fallos-frontend.sh` |

## Cómo verificar

```bash
# suite completa (Docker, sin instalar Go ni Node)
./scripts/probar-tests-docker.sh

# cobertura
./scripts/cobertura-docker.sh

# separar fallos documentados (B-xx, F-xx) de fallos reales
./scripts/clasificar-fallos.sh
./scripts/clasificar-fallos-frontend.sh
```

Estado medido 2026-12-12: backend `go test ./...` sin fallos; frontend 124/124 tests aprobados. La cobertura se recalcula con `./scripts/cobertura-docker.sh`.

## En local

```powershell
powershell -ExecutionPolicy Bypass -File scripts\levantar-local.ps1
```

Aplicación en http://localhost:5173, API en :8080 y Swagger en :8081. Detalle en `docs/levantar-local.md`.

## Defectos abiertos, declarados

| Código | Qué es | Estado |
|---|---|---|
| F-32 | un tutor con expediente pendiente publica disponibilidad | Abierto, sin prueba |

Los defectos F-01, B-20 y el resto de la lista F-xx/B-xx/D-01/AD-xx quedaron corregidos y sus pruebas en verde antes de I19.

## Pull requests del sprint

#57, #61, #62, #73, #74, #76, #77, #78, #79 y #80 (diagrama de datos).