-- I19: plazos de retencion aprobados y excepciones auditables.
CREATE TABLE retencion_politicas (
    tipo           TEXT PRIMARY KEY CHECK (tipo IN (
                       'evidencias_incidente', 'adjuntos_reserva',
                       'documentos_tutor', 'sesiones_expiradas'
                   )),
    plazo_dias     INTEGER NOT NULL CHECK (plazo_dias BETWEEN 1 AND 3650),
    aprobada_por   TEXT NOT NULL CHECK (length(trim(aprobada_por)) > 0),
    aprobada_en    TIMESTAMPTZ NOT NULL,
    actualizada_en TIMESTAMPTZ NOT NULL
);

CREATE TABLE retencion_excepciones (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tipo          TEXT NOT NULL REFERENCES retencion_politicas(tipo),
    referencia_id TEXT NOT NULL CHECK (length(trim(referencia_id)) > 0),
    motivo        TEXT NOT NULL CHECK (char_length(trim(motivo)) BETWEEN 10 AND 500),
    aprobada_por  TEXT NOT NULL CHECK (length(trim(aprobada_por)) > 0),
    creada_en     TIMESTAMPTZ NOT NULL,
    expira_en     TIMESTAMPTZ NOT NULL,
    revocada_en   TIMESTAMPTZ,
    revocada_por  TEXT,
    CONSTRAINT retencion_excepcion_vigencia CHECK (expira_en > creada_en),
    CONSTRAINT retencion_excepcion_revocacion CHECK (
        (revocada_en IS NULL AND COALESCE(revocada_por, '') = '')
        OR (revocada_en IS NOT NULL AND length(trim(revocada_por)) > 0)
    )
);

CREATE INDEX retencion_excepciones_tipo_idx
    ON retencion_excepciones (tipo, expira_en)
    WHERE revocada_en IS NULL;

INSERT INTO retencion_politicas (tipo, plazo_dias, aprobada_por, aprobada_en, actualizada_en)
VALUES
    ('evidencias_incidente', 365, 'aprobacion-inicial-i19', now(), now()),
    ('adjuntos_reserva', 180, 'aprobacion-inicial-i19', now(), now()),
    ('documentos_tutor', 365, 'aprobacion-inicial-i19', now(), now()),
    ('sesiones_expiradas', 30, 'aprobacion-inicial-i19', now(), now());

-- La bitacora gana la categoria de retencion y el actor de sistema para el job.
ALTER TABLE logs_sistema DROP CONSTRAINT logs_sistema_categoria_check;
ALTER TABLE logs_sistema ADD CONSTRAINT logs_sistema_categoria_check
    CHECK (categoria IN ('seguridad', 'administracion', 'sistema', 'retencion'));

ALTER TABLE logs_sistema DROP CONSTRAINT logs_sistema_actor_rol_check;
ALTER TABLE logs_sistema ADD CONSTRAINT logs_sistema_actor_rol_check
    CHECK (actor_rol IN (
        'escolar', 'apoderado', 'tutor', 'coordinador',
        'coordinador_general', 'administrador', 'sistema'
    ));
