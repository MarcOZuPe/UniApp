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

Estado medido: backend 198 aprobadas y 46 fallidas; frontend 68 y 45. Los fallos son las pruebas de error documentadas. Cobertura: 55.8 % en backend y 71.4 % en frontend.

## En local

```powershell
powershell -ExecutionPolicy Bypass -File scripts\levantar-local.ps1
```

Aplicación en http://localhost:5173, API en :8080 y Swagger en :8081. Detalle en `docs/levantar-local.md`.

## Defectos abiertos, declarados

| Código | Qué es | Estado |
|---|---|---|
| F-01 | carrera entre confirmar el correo y la limpieza de cuentas | Abierto, con prueba en rojo |
| F-32 | un tutor con expediente pendiente publica disponibilidad | Abierto, sin prueba |
| B-20 | un ETag débil no produce 304 | Abierto |

## Pull requests del sprint

#57, #61, #62, #73, #74, #76, #77, #78, #79 y #80 (diagrama de datos).