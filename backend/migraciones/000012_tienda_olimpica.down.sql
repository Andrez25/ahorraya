DELETE FROM tiendas
WHERE codigo = 'olimpica'
  AND NOT EXISTS (SELECT 1 FROM productos p WHERE p.tienda_id = tiendas.id);