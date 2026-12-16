# F-13 · Token de recuperación consumido antes de actualizar la clave

## Aplicar

```bash
./scripts/errores/F-13/apply.sh
```

## Revertir

```bash
./scripts/errores/F-13/revert.sh
```

## Qué hace

Hace que, después de consumir el token de recuperación, la actualización de la clave
falle de forma simulada. El token queda usado y la contraseña anterior sigue vigente.
El token crudo se guarda en `/tmp/repro-F-13-token.txt`.

Reproducción:
1. `docker compose up -d --build`.
2. Pide recuperación para `escolar.prueba@example.test`.
3. Lee el token dentro del contenedor: `docker compose exec backend cat /tmp/repro-F-13-token.txt`
   (o `docker compose logs backend | grep repro-F-13`) y abre `/restablecer?token=...`.
4. Envía una clave nueva: falla. Reintenta el mismo enlace: “token inválido” y la
   clave anterior sigue funcionando.

## Después de aplicar

```bash
docker compose up -d --build
```

El frontend no se modifica: la página se comporta como está diseñada, incluyendo los
mensajes de éxito o error que ya existen en el código.
