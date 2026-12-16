# I20 · Endurecimiento del flujo de tutor y accesibilidad

**Fecha:** 2026-12-12
**Alcance:** permisos y privacidad de documentos del tutor; navegación con teclado y
accesibilidad de las pantallas de coordinación.

## 1. Privacidad de documentos del tutor

Un documento de `tutor_documentos` contiene la constancia privada que respalda el
expediente. El acceso queda limitado a:

| Solicitante | Acceso | Regla |
|---|---|---|
| Tutor propietario | Sí | `propietarioID == usuarioID` |
| Coordinación de la misma facultad | Sí | `facultad` no vacía e igual a la del expediente |
| Coordinación de otra facultad | No | `403 sin_permiso` |
| Coordinación sin facultad | No | se rechaza antes de consultar la facultad del tutor |
| Escolar, apoderado o administrador | No | no son propietarios ni coordinación del expediente |
| Otro tutor | No | no es propietario |

Además:

- `GET /api/tutor/perfiles` y `GET /api/tutor/perfiles/{id}` devuelven el perfil
  público **sin documentos**, sin motivo de rechazo y sin datos de revisión.
- La descarga privada responde con `Cache-Control: private, no-store`,
  `Pragma: no-cache`, `X-Content-Type-Options: nosniff` y
  `Cross-Origin-Resource-Policy: same-origin`.
- `GET /api/tutor/revision` y `/revision/aprobados` exigen una facultad concreta;
  una coordinación sin facultad ya no recibe la lista completa.
- Revisar un expediente sin facultad devuelve `403`, no una revisión global.

### Pruebas

- `backend/internal/application/tutor/privacidad_test.go`: matriz de descarga,
  revisión sin facultad y perfil público sin datos privados.
- `backend/internal/adapters/http/tutor/controlador_privacidad_test.go`: permisos
  HTTP reales con sesiones de tutor propietario, otro tutor, escolar, apoderado,
  coordinación de la misma/otra facultad, coordinación sin facultad y administrador.

## 2. Navegación con teclado

- Enlace **“Saltar al contenido”** como primer elemento de la aplicación; apunta a
  `#contenido-principal`, que tiene `tabindex="-1"` para recibir foco.
- Estilos `:focus-visible` globales para enlaces, botones, campos y controles.
- Todos los controles de las pantallas revisadas son elementos nativos
  (`a`, `button`, `input`, `select`, `textarea`), por lo que participan del orden
  natural de tabulación.
- La tabla de constancias del reporte conserva una región desplazable con
  `tabindex="0"` y nombre accesible (WCAG 2.1.1).

## 3. Accesibilidad de pantallas de coordinación

Pantallas revisadas:

- `Coordinacion.jsx`
- `GestionarCoordinadores.jsx`
- `Administracion.jsx`
- `RevisarTutores.jsx`
- `TutoresAprobados.jsx`
- `RevisionMinutos.jsx`
- `ReporteMinutos.jsx`
- `GestionarCatalogo.jsx`

Cambios aplicados:

- un único `main` y un único `h1` con texto en cada pantalla;
- `aria-labelledby` en el `main` y en cada expediente;
- etiquetas asociadas con `htmlFor`/`id`;
- errores con `aria-invalid` y `aria-describedby` en revisión de tutores y
  gestión de coordinadores;
- mensajes de éxito con `role="status"` y errores con `role="alert"`;
- estados de carga con `role="status"` y `aria-busy` donde aplica;
- textos de botones y enlaces siempre presentes.

### Pruebas

`frontend/src/presentation/pages/coordinacionAccesibilidad.test.jsx` comprueba:

- landmark `main` y un solo `h1` en cada pantalla de coordinación;
- enlace de salto y destino enfocable;
- asociación de errores con sus campos en revisión de tutores y coordinadores.

## 4. Verificación

```bash
cd backend && go test ./...
cd frontend && npm test
```

Resultado de la iteración: backend sin fallos, frontend **124/124 tests**.
