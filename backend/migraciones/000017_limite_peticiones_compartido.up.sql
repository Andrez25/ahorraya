-- Cubeta de tokens (token bucket) compartida entre todas las réplicas de la API,
-- para que el límite de peticiones por IP sea efectivo al escalar horizontalmente.
CREATE UNLOGGED TABLE limites_peticiones (
    clave        TEXT PRIMARY KEY,
    tokens       DOUBLE PRECISION NOT NULL,
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);

CREATE OR REPLACE FUNCTION limitar_peticion(p_clave TEXT, p_tasa DOUBLE PRECISION, p_capacidad DOUBLE PRECISION)
RETURNS TABLE(permitido BOOLEAN, restantes DOUBLE PRECISION) AS $$
DECLARE
    v_tokens DOUBLE PRECISION;
BEGIN
    INSERT INTO limites_peticiones AS lp (clave, tokens, actualizado_en)
    VALUES (p_clave, p_capacidad, clock_timestamp())
    ON CONFLICT (clave) DO UPDATE SET
        tokens = LEAST(p_capacidad, lp.tokens + EXTRACT(EPOCH FROM (clock_timestamp() - lp.actualizado_en)) * p_tasa),
        actualizado_en = clock_timestamp()
    RETURNING lp.tokens INTO v_tokens;

    IF v_tokens >= 1 THEN
        UPDATE limites_peticiones SET tokens = tokens - 1 WHERE clave = p_clave;
        RETURN QUERY SELECT TRUE, v_tokens - 1;
    ELSE
        RETURN QUERY SELECT FALSE, v_tokens;
    END IF;
END;
$$ LANGUAGE plpgsql;
