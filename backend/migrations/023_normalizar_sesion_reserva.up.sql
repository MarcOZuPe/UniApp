-- Normaliza bases creadas con la versión antigua de 005_sesion.up.sql, donde
-- sesion_sesiones.reserva_id era TEXT y podía contener identificadores demo sin
-- reserva asociada. Las bases nuevas ya tienen reserva_id UUID y no se tocan.
DO $$
DECLARE
    tipo text;
    sesiones_invalidas text[];
BEGIN
    SELECT data_type INTO tipo
    FROM information_schema.columns
    WHERE table_schema = current_schema()
      AND table_name = 'sesion_sesiones'
      AND column_name = 'reserva_id';

    IF tipo IS NULL OR tipo <> 'text' THEN
        RETURN;
    END IF;

    SELECT array_agg(s.id) INTO sesiones_invalidas
    FROM sesion_sesiones s
    WHERE NOT EXISTS (
        SELECT 1
        FROM reservas r
        WHERE r.id::text = s.reserva_id
    );

    IF sesiones_invalidas IS NOT NULL THEN
        DELETE FROM sesion_minutos_auditoria WHERE sesion_id = ANY(sesiones_invalidas);
        DELETE FROM sesion_minutos WHERE sesion_id = ANY(sesiones_invalidas);
        DELETE FROM sesion_resultados WHERE sesion_id = ANY(sesiones_invalidas);
        DELETE FROM sesion_ausencias WHERE sesion_id = ANY(sesiones_invalidas);
        DELETE FROM sesion_asistencias WHERE sesion_id = ANY(sesiones_invalidas);
        DELETE FROM sesion_sesiones WHERE id = ANY(sesiones_invalidas);
    END IF;

    ALTER TABLE sesion_sesiones DROP CONSTRAINT IF EXISTS chk_sesion_identificadores;
    ALTER TABLE sesion_sesiones
        ALTER COLUMN reserva_id TYPE UUID USING reserva_id::uuid;
    ALTER TABLE sesion_sesiones
        ADD CONSTRAINT chk_sesion_identificadores CHECK (
            length(trim(id)) > 0
            AND reserva_id IS NOT NULL
            AND length(trim(tutor_id)) > 0
            AND length(trim(escolar_id)) > 0
        );

    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conrelid = 'sesion_sesiones'::regclass
          AND contype = 'f'
          AND conname = 'sesion_sesiones_reserva_id_fkey'
    ) THEN
        ALTER TABLE sesion_sesiones
            ADD CONSTRAINT sesion_sesiones_reserva_id_fkey
            FOREIGN KEY (reserva_id) REFERENCES reservas(id);
    END IF;
END $$;
