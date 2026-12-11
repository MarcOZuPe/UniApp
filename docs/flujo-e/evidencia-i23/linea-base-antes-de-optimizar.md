# Evidencia I23 · LÍNEA BASE (código de main en eafcc51, antes de la lectura por lotes)

## Carga y latencia del reporte

```
sembrar: 500 sesiones nuevas (de 500 pedidas) en 28.193s
```

Ambiente: go1.22.12 linux/amd64, 12 CPU visibles, PostgreSQL 16.16, fecha 2026-12-06T19:54:19Z
Datos: usuarios=0 reservas=0 sesion_sesiones=500 sesion_asistencias=950 sesion_minutos=450 sesion_minutos_auditoria=800 sesion_reportes=0

Periodo 2030-03-01 a 2030-03-31 (todos los tutores) · 30 reportes por fila · 3 de calentamiento · constancia: true

| Formato | Concurrencia | Filas | Tamaño | Generar p50 | Exportar p50 | Constancia p50 | Total p50 | Total p95 | Total máx | Reportes/s |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| CSV | 1 | 500 | 108.5 KiB | 828.8 ms | 0.5 ms | 7.9 ms | 842.5 ms | 1469.8 ms | 2135.0 ms | 1.1 |
| CSV | 4 | 500 | 108.5 KiB | 1443.4 ms | 0.9 ms | 6.7 ms | 1453.1 ms | 2260.3 ms | 2267.0 ms | 2.5 |
| PDF | 1 | 500 | 351.6 KiB | 1263.5 ms | 10.1 ms | 11.9 ms | 1364.8 ms | 1992.7 ms | 2165.6 ms | 0.7 |
| PDF | 4 | 500 | 351.6 KiB | 1300.1 ms | 11.2 ms | 3.6 ms | 1316.7 ms | 1806.8 ms | 1838.6 ms | 2.8 |

## Respaldo y restauración

```
respaldo: respaldos/uniapp-20261206-145602.dump (132538 bytes) en 706 ms
tablas tras borrar: 0
restaurar: respaldos/uniapp-20261206-145602.dump restaurado en 1769 ms
```

- Huellas antes y después de restaurar: **IDÉNTICAS** (huella-500-antes.txt, huella-500-despues.txt).
- Constancias inmutables tras restaurar: sí (el trigger rechaza el UPDATE).
