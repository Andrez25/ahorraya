UPDATE tiendas SET url_base = 'https://www.tiendasjumbo.co' WHERE codigo = 'jumbo';
ALTER TABLE tiendas DROP COLUMN IF EXISTS categoria_raiz;
DROP TABLE IF EXISTS terminos_busqueda;
