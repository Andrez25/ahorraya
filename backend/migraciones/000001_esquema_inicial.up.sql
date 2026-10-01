CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE tiendas (
    id          SMALLSERIAL PRIMARY KEY,
    codigo      VARCHAR(30)  NOT NULL UNIQUE,
    nombre      VARCHAR(100) NOT NULL,
    url_base    VARCHAR(255) NOT NULL,
    activa      BOOLEAN      NOT NULL DEFAULT TRUE,
    creado_en   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE productos (
    id              BIGSERIAL PRIMARY KEY,
    tienda_id       SMALLINT     NOT NULL REFERENCES tiendas (id) ON DELETE RESTRICT,
    sku_externo     VARCHAR(100) NOT NULL,
    ean             VARCHAR(20),
    nombre          VARCHAR(300) NOT NULL,
    marca           VARCHAR(120),
    categoria       VARCHAR(200),
    url             VARCHAR(500) NOT NULL,
    imagen_url      VARCHAR(500),
    activo          BOOLEAN      NOT NULL DEFAULT TRUE,
    creado_en       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    actualizado_en  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_productos_tienda_sku UNIQUE (tienda_id, sku_externo)
);

CREATE INDEX idx_productos_ean ON productos (ean) WHERE ean IS NOT NULL;
CREATE INDEX idx_productos_nombre_trgm ON productos USING GIN (nombre gin_trgm_ops);

CREATE TABLE precios (
    id             BIGSERIAL PRIMARY KEY,
    producto_id    BIGINT      NOT NULL REFERENCES productos (id) ON DELETE CASCADE,
    precio         BIGINT      NOT NULL CHECK (precio >= 0),
    precio_lista   BIGINT      CHECK (precio_lista >= 0),
    disponible     BOOLEAN     NOT NULL DEFAULT TRUE,
    fecha_captura  DATE        NOT NULL,
    capturado_en   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_precios_producto_fecha UNIQUE (producto_id, fecha_captura)
);

CREATE INDEX idx_precios_fecha ON precios (fecha_captura);

CREATE TABLE ejecuciones_scraping (
    id                    BIGSERIAL PRIMARY KEY,
    tienda_id             SMALLINT    NOT NULL REFERENCES tiendas (id),
    estado                VARCHAR(20) NOT NULL CHECK (estado IN ('en_curso', 'exitosa', 'fallida')),
    productos_procesados  INTEGER     NOT NULL DEFAULT 0,
    mensaje_error         TEXT,
    iniciado_en           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finalizado_en         TIMESTAMPTZ
);

CREATE INDEX idx_ejecuciones_tienda_fecha ON ejecuciones_scraping (tienda_id, iniciado_en DESC);

CREATE TABLE usuarios (
    id               BIGSERIAL PRIMARY KEY,
    nombre           VARCHAR(120) NOT NULL,
    correo           VARCHAR(255) NOT NULL,
    contrasena_hash  VARCHAR(255) NOT NULL,
    rol              VARCHAR(20)  NOT NULL DEFAULT 'usuario' CHECK (rol IN ('usuario', 'administrador')),
    creado_en        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    actualizado_en   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX uq_usuarios_correo ON usuarios (LOWER(correo));

INSERT INTO tiendas (codigo, nombre, url_base) VALUES
    ('exito',   'Éxito',   'https://www.exito.com'),
    ('jumbo',   'Jumbo',   'https://www.tiendasjumbo.co'),
    ('alkosto', 'Alkosto', 'https://www.alkosto.com');
