DROP INDEX IF EXISTS idx_productos_unidad_medida;
ALTER TABLE productos
    DROP COLUMN IF EXISTS unidad_medida,
    DROP COLUMN IF EXISTS cantidad;
