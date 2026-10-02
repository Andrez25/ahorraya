CREATE TABLE solicitudes_scraping (
    id              BIGSERIAL PRIMARY KEY,
    solicitado_por  BIGINT      REFERENCES usuarios (id) ON DELETE SET NULL,
    estado          VARCHAR(20) NOT NULL DEFAULT 'pendiente'
                    CHECK (estado IN ('pendiente', 'en_curso', 'completada', 'fallida')),
    mensaje         TEXT,
    creado_en       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    iniciado_en     TIMESTAMPTZ,
    finalizado_en   TIMESTAMPTZ
);

CREATE UNIQUE INDEX uq_solicitud_scraping_activa ON solicitudes_scraping ((TRUE))
    WHERE estado IN ('pendiente', 'en_curso');
