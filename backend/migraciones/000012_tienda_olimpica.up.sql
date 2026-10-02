INSERT INTO tiendas (codigo, nombre, url_base, plataforma, categoria_raiz, pausa_ms, limite_busqueda)
VALUES ('olimpica', 'Olímpica', 'https://www.olimpica.com', 'vtex', 'Supermercado', 3000, 50)
ON CONFLICT (codigo) DO NOTHING;