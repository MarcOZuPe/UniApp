# Modelo de datos · UniApp

Diagrama entidad-relación del núcleo. GitHub lo renderiza directamente.

```mermaid
erDiagram
    USUARIOS ||--o{ AUTORIZACIONES_APODERADO : "escolar"
    USUARIOS ||--o{ AUTORIZACIONES_APODERADO : "apoderado"
    USUARIOS ||--o| TUTOR_EXPEDIENTES : "tutor"
    USUARIOS ||--o{ RESERVAS : "escolar"
    USUARIOS ||--o{ RESERVAS : "tutor"
    SLOTS ||--o{ RESERVAS : "horario"
    RESERVAS ||--o{ RESERVA_HISTORIAL : "eventos"
    RESERVAS ||--o{ RESERVA_ADJUNTOS : "archivos"
    RESERVAS ||--o| SESION_SESIONES : "sesion"
    SESION_SESIONES ||--o{ SESION_MINUTOS : "minutos"

    USUARIOS {
        uuid id PK
        text email
        int rol_id FK
        int facultad_id FK
    }
    AUTORIZACIONES_APODERADO {
        uuid escolar_id FK
        uuid apoderado_id FK
        text estado
    }
    TUTOR_EXPEDIENTES {
        uuid tutor_id FK
        text estado
        date vence_en
    }
    SLOTS {
        uuid id PK
        uuid tutor_id FK
        int dia_semana
        time inicio
    }
    RESERVAS {
        uuid id PK
        uuid escolar_id FK
        uuid slot_id FK
        text estado
        text clave_idempotencia
    }
    RESERVA_HISTORIAL {
        uuid reserva_id FK
        text estado_nuevo
        uuid actor_id FK
    }
    RESERVA_ADJUNTOS {
        uuid reserva_id FK
        text estado
        text huella
    }
    SESION_SESIONES {
        uuid id PK
        uuid reserva_id FK
        timestamptz inicio
    }
    SESION_MINUTOS {
        uuid sesion_id FK
        text estado
        int minutos
    }
```

Cada flujo es dueño de sus tablas; solo `usuarios`, `roles` y `facultades` se comparten.
