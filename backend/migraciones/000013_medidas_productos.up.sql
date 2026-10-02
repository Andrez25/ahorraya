ALTER TABLE productos
    ADD COLUMN cantidad      DOUBLE PRECISION CHECK (cantidad > 0),
    ADD COLUMN unidad_medida VARCHAR(5)       CHECK (unidad_medida IN ('kg', 'l', 'und'));

CREATE INDEX idx_productos_unidad_medida ON productos (unidad_medida) WHERE unidad_medida IS NOT NULL;
