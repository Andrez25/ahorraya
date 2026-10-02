ALTER TABLE tiendas
    ADD COLUMN plataforma           VARCHAR(30),
    ADD COLUMN categorias_excluidas VARCHAR(255);

UPDATE tiendas SET plataforma = 'vtex' WHERE codigo IN ('exito', 'jumbo');

INSERT INTO tiendas (codigo, nombre, url_base, plataforma, categorias_excluidas, pausa_ms, limite_busqueda)
VALUES ('d1', 'D1', 'https://www.d1.com.co', 'vtex', 'Donaciones,Extraordinarios', 3000, 50)
ON CONFLICT (codigo) DO NOTHING;
