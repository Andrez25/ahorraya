-- unaccent() es STABLE (depende del diccionario de búsqueda de texto), no IMMUTABLE,
-- así que Postgres no permite indexarla directamente. Se fija el diccionario a 'unaccent'
-- explícitamente para obtener una envoltura determinista que sí puede indexarse.
CREATE OR REPLACE FUNCTION unaccent_inmutable(text) RETURNS text AS $$
    SELECT unaccent('unaccent', $1)
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT;

CREATE INDEX idx_productos_nombre_unaccent_trgm
    ON productos USING GIN (unaccent_inmutable(nombre) gin_trgm_ops);
