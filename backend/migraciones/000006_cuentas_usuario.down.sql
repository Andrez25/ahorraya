DROP TABLE IF EXISTS sesiones;
ALTER TABLE usuarios
    DROP COLUMN IF EXISTS ultimo_acceso,
    DROP COLUMN IF EXISTS bloqueado_hasta,
    DROP COLUMN IF EXISTS intentos_fallidos;
