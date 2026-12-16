ALTER TABLE logs_sistema DROP CONSTRAINT logs_sistema_actor_rol_check;
ALTER TABLE logs_sistema ADD CONSTRAINT logs_sistema_actor_rol_check
    CHECK (actor_rol IN (
        'escolar', 'apoderado', 'tutor', 'coordinador',
        'coordinador_general', 'administrador'
    ));

ALTER TABLE logs_sistema DROP CONSTRAINT logs_sistema_categoria_check;
ALTER TABLE logs_sistema ADD CONSTRAINT logs_sistema_categoria_check
    CHECK (categoria IN ('seguridad', 'administracion', 'sistema'));

DROP TABLE IF EXISTS retencion_excepciones;
DROP TABLE IF EXISTS retencion_politicas;
