CREATE TABLE tokens_recuperacion (
    id          BIGSERIAL PRIMARY KEY,
    usuario_id  BIGINT      NOT NULL REFERENCES usuarios (id) ON DELETE CASCADE,
    token_hash  CHAR(64)    NOT NULL UNIQUE,
    expira_en   TIMESTAMPTZ NOT NULL,
    usado_en    TIMESTAMPTZ,
    creado_en   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tokens_recuperacion_usuario ON tokens_recuperacion (usuario_id, creado_en DESC);

CREATE TABLE alertas_precio (
    id                   BIGSERIAL PRIMARY KEY,
    usuario_id           BIGINT      NOT NULL REFERENCES usuarios (id) ON DELETE CASCADE,
    producto_id          BIGINT      NOT NULL REFERENCES productos (id) ON DELETE CASCADE,
    precio_objetivo      BIGINT      CHECK (precio_objetivo > 0),
    precio_referencia    BIGINT      NOT NULL,
    activa               BOOLEAN     NOT NULL DEFAULT TRUE,
    ultima_notificacion  TIMESTAMPTZ,
    creado_en            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_alertas_usuario_producto UNIQUE (usuario_id, producto_id)
);

CREATE INDEX idx_alertas_producto ON alertas_precio (producto_id) WHERE activa;
