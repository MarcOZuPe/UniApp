-- En bases antiguas la sesión demo I05 podía quedar apuntando a la reserva de
-- una tutoría sintética I13, impidiendo crear su sesión por la restricción
-- UNIQUE(reserva_id). Se elimina solo ese caso concreto; la semilla I13 la recrea.
DO $$
DECLARE
    sesiones text[];
BEGIN
    SELECT array_agg(s.id) INTO sesiones
    FROM sesion_sesiones s
    JOIN reservas r ON r.id = s.reserva_id
    WHERE s.id = '00000000-0000-0000-0000-000000000105'
      AND r.slot_id IN ('slot-i13-demo', 'slot-i13-demo-2');

    IF sesiones IS NOT NULL THEN
        DELETE FROM sesion_minutos_auditoria WHERE sesion_id = ANY(sesiones);
        DELETE FROM sesion_minutos WHERE sesion_id = ANY(sesiones);
        DELETE FROM sesion_resultados WHERE sesion_id = ANY(sesiones);
        DELETE FROM sesion_ausencias WHERE sesion_id = ANY(sesiones);
        DELETE FROM sesion_asistencias WHERE sesion_id = ANY(sesiones);
        DELETE FROM sesion_sesiones WHERE id = ANY(sesiones);
    END IF;
END $$;
