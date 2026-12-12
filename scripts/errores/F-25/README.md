# F-25 · Doble submit en el registro

## Aplicar

```bash
./scripts/errores/F-25/apply.sh
```

## Revertir

```bash
./scripts/errores/F-25/revert.sh
```

## Qué hace

Añade 2 segundos de espera en el handler de registro. La pantalla `/registro` no
bloquea el segundo clic al inicio del handler, así que se envían dos
`POST /api/auth/registro`.

Reproducción:
1. `docker compose up -d --build`.
2. Abre `/registro` en una ventana de incógnito y completa los datos con un correo
   real y no registrado.
3. Haz doble clic en “Crear cuenta”.
4. En DevTools → Network deben aparecer dos peticiones a `/api/auth/registro`.
   Una puede responder 201 y la otra 409 por correo ya registrado.

## Después de aplicar

```bash
docker compose up -d --build
```

El frontend no se modifica: la página se comporta como está diseñada, incluyendo los
mensajes de éxito o error que ya existen en el código.
