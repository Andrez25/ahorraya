CREATE TABLE terminos_busqueda (
    id         SERIAL PRIMARY KEY,
    termino    VARCHAR(100) NOT NULL UNIQUE,
    activo     BOOLEAN      NOT NULL DEFAULT TRUE,
    creado_en  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

INSERT INTO terminos_busqueda (termino) VALUES
    ('arroz'), ('aceite'), ('leche'), ('huevos'), ('azucar'),
    ('cafe'), ('panela'), ('pasta'), ('atun'), ('frijol'),
    ('lenteja'), ('harina'), ('chocolate'), ('mantequilla'), ('queso'),
    ('papel higienico'), ('detergente'), ('jabon'), ('shampoo'), ('crema dental');

ALTER TABLE tiendas ADD COLUMN categoria_raiz VARCHAR(100);

UPDATE tiendas SET categoria_raiz = 'Mercado' WHERE codigo = 'exito';
UPDATE tiendas SET url_base = 'https://www.jumbocolombia.com', categoria_raiz = 'Supermercado' WHERE codigo = 'jumbo';
