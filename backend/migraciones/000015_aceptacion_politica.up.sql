ALTER TABLE usuarios
    ADD COLUMN politica_version     VARCHAR(20),
    ADD COLUMN politica_aceptada_en TIMESTAMPTZ;
