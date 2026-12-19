-- I08: cada bloque de disponibilidad del tutor indica el curso que dictará.
-- Los slots legados quedan con curso_id NULL y no se publican en la oferta real.
ALTER TABLE slots ADD COLUMN curso_id BIGINT REFERENCES catalogo_cursos(id);

CREATE INDEX slots_curso_idx ON slots (curso_id);
