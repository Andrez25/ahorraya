ALTER TABLE tiendas ADD COLUMN limite_busqueda INTEGER NOT NULL DEFAULT 0 CHECK (limite_busqueda >= 0);

UPDATE tiendas SET limite_busqueda = 50 WHERE codigo = 'exito';
