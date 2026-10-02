DELETE FROM tiendas WHERE codigo = 'd1' AND NOT EXISTS (SELECT 1 FROM productos p WHERE p.tienda_id = tiendas.id);
ALTER TABLE tiendas
    DROP COLUMN IF EXISTS categorias_excluidas,
    DROP COLUMN IF EXISTS plataforma;
