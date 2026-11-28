UPDATE tiendas SET activa = FALSE WHERE codigo IN ('exito', 'olimpica', 'alkosto');

DELETE FROM productos
WHERE tienda_id IN (SELECT id FROM tiendas WHERE codigo IN ('exito', 'olimpica', 'alkosto'));
