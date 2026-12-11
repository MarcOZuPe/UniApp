# Levantar UniApp en local

La VPS no está disponible; el proyecto corre en la máquina:

| Pieza | Dónde | Puerto |
|---|---|---|
| PostgreSQL 16 | contenedor Docker uniapp-db-local | 5432 |
| API Go | proceso local (migraciones al arrancar) | 8080 |
| Swagger | proceso local | 8081 |
| Frontend React | Vite | 5173 |

## Camino rápido

```powershell
powershell -ExecutionPolicy Bypass -File scripts\levantar-local.ps1
```

Abre dos ventanas: la API y el frontend. La base queda en Docker.

## Paso a paso

```powershell
# 1. base de datos
docker run -d --name uniapp-db-local -e POSTGRES_USER=uniapp -e POSTGRES_PASSWORD=uniapp_local_pwd -e POSTGRES_DB=uniapp -p 5432:5432 postgres:16

# 2. API (ventana 1)
powershell -ExecutionPolicy Bypass -File scripts\local-api.ps1

# 3. frontend (ventana 2)
powershell -ExecutionPolicy Bypass -File scripts\local-web.ps1
```

## Cuentas de prueba

Clave para todas: Dev-Passw0rd!2026

| Cuenta | Rol |
|---|---|
| escolar.prueba@example.test | escolar sin autorización |
| escolar2.prueba@example.test | escolar autorizado |
| apoderado.prueba@example.test | apoderado |
| tutor.prueba@uni.edu.pe | tutor |
| coord.prueba@example.test | coordinación de facultad |
| coord.general.prueba@example.test | coordinación general |
| admin@uni.edu.pe | administración |

## Comprobar

```powershell
Invoke-WebRequest http://localhost:8080/api/salud          # {"estado":"ok"}
Invoke-WebRequest http://localhost:5173/ -UseBasicParsing  # 200
```

## Apagar

```powershell
docker stop uniapp-db-local
```

Cierra las dos ventanas de API y frontend.

## Notas

- Las migraciones 001–021 se aplican solas al arrancar la API.
- Los datos sintéticos se siembran con SEED_SYNTHETIC=true.
- El correo no sale: se registra en el log de la API.
- Los adjuntos quedan en backend/data, fuera de la base.