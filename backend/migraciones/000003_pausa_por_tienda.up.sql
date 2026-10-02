ALTER TABLE tiendas ADD COLUMN pausa_ms INTEGER NOT NULL DEFAULT 0 CHECK (pausa_ms >= 0);

UPDATE tiendas SET pausa_ms = 5000 WHERE codigo = 'exito';
