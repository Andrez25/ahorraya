ALTER TABLE usuarios
    DROP COLUMN IF EXISTS politica_aceptada_en,
    DROP COLUMN IF EXISTS politica_version;
