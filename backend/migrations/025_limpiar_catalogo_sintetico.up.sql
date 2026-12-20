-- Elimina el fixture sintetico que versiones anteriores sembraban desde la
-- migracion 008. En desarrollo la API lo recrea solo con SEED_SYNTHETIC=true.
DELETE FROM catalogo_importaciones
WHERE fuente = 'sintetico: fixture inicial I07';
