# Evidencia I23 (generada por scripts/probar-i23-docker.sh)

## Carga y latencia del reporte

```
sembrar: 2000 sesiones nuevas (de 2000 pedidas) en 25.133s
```

Ambiente: go1.22.12 linux/amd64, 12 CPU visibles, PostgreSQL 16.16, fecha 2026-12-06T20:01:51Z
Datos: usuarios=0 reservas=0 sesion_sesiones=2000 sesion_asistencias=3800 sesion_minutos=1800 sesion_minutos_auditoria=3200 sesion_reportes=0

Periodo 2030-03-01 a 2030-03-31 (todos los tutores) · 30 reportes por fila · 3 de calentamiento · constancia: true

| Formato | Concurrencia | Filas | Tamaño | Generar p50 | Exportar p50 | Constancia p50 | Total p50 | Total p95 | Total máx | Reportes/s |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| CSV | 1 | 2000 | 426.5 KiB | 52.1 ms | 2.0 ms | 1.9 ms | 56.0 ms | 69.7 ms | 81.5 ms | 17.5 |
| CSV | 4 | 2000 | 426.5 KiB | 61.6 ms | 2.7 ms | 2.1 ms | 66.5 ms | 98.1 ms | 99.7 ms | 54.3 |
| PDF | 1 | 2000 | 1375.6 KiB | 42.3 ms | 21.6 ms | 2.6 ms | 68.4 ms | 78.5 ms | 83.5 ms | 14.2 |
| PDF | 4 | 2000 | 1375.6 KiB | 59.8 ms | 26.2 ms | 2.8 ms | 92.8 ms | 109.9 ms | 113.1 ms | 41.7 |

## Respaldo y restauración

```
respaldo: respaldos/uniapp-20261206-150158.dump (197975 bytes) en 581 ms
tablas tras borrar: 0
restaurar: respaldos/uniapp-20261206-150158.dump restaurado en 1404 ms
```

- Huellas antes y después de restaurar: **IDÉNTICAS** (huella-2000-antes.txt, huella-2000-despues.txt).
- Constancias inmutables tras restaurar: sí (el trigger rechaza el UPDATE).
