CREATE TABLE favoritos (
    usuario_id   BIGINT      NOT NULL REFERENCES usuarios (id) ON DELETE CASCADE,
    producto_id  BIGINT      NOT NULL REFERENCES productos (id) ON DELETE CASCADE,
    creado_en    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (usuario_id, producto_id)
);

CREATE INDEX idx_favoritos_producto ON favoritos (producto_id);
