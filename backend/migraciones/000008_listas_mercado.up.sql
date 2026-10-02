CREATE TABLE listas (
    id              BIGSERIAL PRIMARY KEY,
    usuario_id      BIGINT       NOT NULL REFERENCES usuarios (id) ON DELETE CASCADE,
    nombre          VARCHAR(100) NOT NULL,
    creado_en       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    actualizado_en  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_listas_usuario ON listas (usuario_id);

CREATE TABLE items_lista (
    lista_id     BIGINT      NOT NULL REFERENCES listas (id) ON DELETE CASCADE,
    producto_id  BIGINT      NOT NULL REFERENCES productos (id) ON DELETE CASCADE,
    cantidad     INTEGER     NOT NULL CHECK (cantidad BETWEEN 1 AND 99),
    creado_en    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (lista_id, producto_id)
);

CREATE INDEX idx_items_lista_producto ON items_lista (producto_id);
