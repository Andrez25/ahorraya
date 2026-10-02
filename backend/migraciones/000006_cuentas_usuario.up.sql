ALTER TABLE usuarios
    ADD COLUMN intentos_fallidos INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN bloqueado_hasta   TIMESTAMPTZ,
    ADD COLUMN ultimo_acceso     TIMESTAMPTZ;

CREATE TABLE sesiones (
    id           BIGSERIAL PRIMARY KEY,
    usuario_id   BIGINT       NOT NULL REFERENCES usuarios (id) ON DELETE CASCADE,
    token_hash   CHAR(64)     NOT NULL UNIQUE,
    agente       VARCHAR(255),
    ip           VARCHAR(45),
    expira_en    TIMESTAMPTZ  NOT NULL,
    revocado_en  TIMESTAMPTZ,
    motivo_revocacion VARCHAR(30),
    creado_en    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_sesiones_usuario_activas ON sesiones (usuario_id) WHERE revocado_en IS NULL;
