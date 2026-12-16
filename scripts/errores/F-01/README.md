# F-01 · Confirmación pierde la cuenta en carrera con la limpieza

## Aplicar

```bash
./scripts/errores/F-01/apply.sh
```

## Revertir

```bash
./scripts/errores/F-01/revert.sh
```

## Qué hace

La limpieza de cuentas sin confirmar corre cada segundo y `ConfirmarCorreo` espera
3 segundos entre consumir el token y marcar el correo. El token crudo se guarda en
`/tmp/repro-F-01-token-<email>.txt` y en `/tmp/repro-F-01-ultimo-token.txt` para que
puedas abrir el enlace sin depender del correo.

Reproducción:
1. `docker compose up -d --build`.
2. Registra una cuenta nueva en `/registro` y no la confirmes.
3. Lee el token dentro del contenedor: `docker compose exec backend cat /tmp/repro-F-01-ultimo-token.txt`
   (o `docker compose logs backend | grep repro-F-01`).
4. Abre `/confirmar?token=...`, espera ~1 s y pulsa “Confirmar mi correo”.
5. La interfaz muestra éxito, pero la limpieza ya borró la cuenta. Intenta ingresar:
   la cuenta ya no existe.

## Después de aplicar

```bash
docker compose up -d --build
```

El frontend no se modifica: la página se comporta como está diseñada, incluyendo los
mensajes de éxito o error que ya existen en el código.
