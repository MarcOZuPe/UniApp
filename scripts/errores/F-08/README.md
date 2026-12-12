# F-08 · Lockout en memoria acumula fallos caducados

## Aplicar

```bash
./scripts/errores/F-08/apply.sh
```

## Revertir

```bash
./scripts/errores/F-08/revert.sh
```

## Qué hace

Reduce el máximo a 3 fallos y la ventana a 5 segundos para observar el bug sin
esperar 24 horas. Tras 2 fallos, espera 6 segundos y falla una vez más: la cuenta
queda bloqueada porque los fallos viejos no expiraron.

Reproducción:
1. `docker compose up -d --build`.
2. En `/ingreso`, falla 2 veces con una cuenta.
3. Espera 6 s.
4. Falla una vez más y vuelve a intentar: aparece “demasiados intentos”.

## Después de aplicar

```bash
docker compose up -d --build
```

El frontend no se modifica: la página se comporta como está diseñada, incluyendo los
mensajes de éxito o error que ya existen en el código.
