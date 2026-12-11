# Evidencia I23 (generada por scripts/probar-i23-docker.sh)

## Carga y latencia del reporte

```
sembrar: 500 sesiones nuevas (de 500 pedidas) en 16.435s
```

Ambiente: go1.22.12 linux/amd64, 12 CPU visibles, PostgreSQL 16.16, fecha 2026-12-06T20:00:43Z
Datos: usuarios=0 reservas=0 sesion_sesiones=500 sesion_asistencias=950 sesion_minutos=450 sesion_minutos_auditoria=800 sesion_reportes=0

Periodo 2030-03-01 a 2030-03-31 (todos los tutores) · 30 reportes por fila · 3 de calentamiento · constancia: true

| Formato | Concurrencia | Filas | Tamaño | Generar p50 | Exportar p50 | Constancia p50 | Total p50 | Total p95 | Total máx | Reportes/s |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| CSV | 1 | 500 | 108.5 KiB | 14.9 ms | 0.4 ms | 6.3 ms | 21.7 ms | 26.7 ms | 40.5 ms | 45.3 |
| CSV | 4 | 500 | 108.5 KiB | 25.3 ms | 0.7 ms | 8.3 ms | 36.3 ms | 69.2 ms | 75.7 ms | 99.3 |
| PDF | 1 | 500 | 351.6 KiB | 15.2 ms | 5.2 ms | 6.6 ms | 27.6 ms | 33.3 ms | 33.8 ms | 35.9 |
| PDF | 4 | 500 | 351.6 KiB | 26.3 ms | 6.8 ms | 11.0 ms | 45.6 ms | 88.5 ms | 88.7 ms | 79.5 |

## Respaldo y restauración

```
respaldo: respaldos/uniapp-20261206-150048.dump (132541 bytes) en 482 ms
tablas tras borrar: 0
restaurar: respaldos/uniapp-20261206-150048.dump restaurado en 3661 ms
```

- Huellas antes y después de restaurar: **IDÉNTICAS** (huella-500-antes.txt, huella-500-despues.txt).
- Constancias inmutables tras restaurar: sí (el trigger rechaza el UPDATE).
