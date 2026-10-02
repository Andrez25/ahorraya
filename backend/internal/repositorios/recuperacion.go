package repositorios

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/jackc/pgx/v5"
)

func (r *RepositorioUsuarios) UltimaSolicitudRecuperacion(ctx context.Context, usuarioID int64) (*time.Time, error) {
	var ultima *time.Time
	err := r.pool.QueryRow(ctx,
		`SELECT MAX(creado_en) FROM tokens_recuperacion WHERE usuario_id = $1`, usuarioID,
	).Scan(&ultima)
	if err != nil {
		return nil, fmt.Errorf("consultar última solicitud de recuperación: %w", err)
	}
	return ultima, nil
}

func (r *RepositorioUsuarios) CrearTokenRecuperacion(ctx context.Context, usuarioID int64, tokenHash string, expiraEn time.Time) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`UPDATE tokens_recuperacion SET usado_en = NOW() WHERE usuario_id = $1 AND usado_en IS NULL`,
			usuarioID); err != nil {
			return fmt.Errorf("invalidar enlaces anteriores: %w", err)
		}

		if _, err := tx.Exec(ctx,
			`INSERT INTO tokens_recuperacion (usuario_id, token_hash, expira_en) VALUES ($1, $2, $3)`,
			usuarioID, tokenHash, expiraEn); err != nil {
			return fmt.Errorf("crear enlace de recuperación: %w", err)
		}
		return nil
	})
}

func (r *RepositorioUsuarios) RestablecerContrasena(ctx context.Context, tokenHash, contrasenaHash string) (int64, error) {
	var usuarioID int64

	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
UPDATE tokens_recuperacion SET usado_en = NOW()
WHERE token_hash = $1 AND usado_en IS NULL AND expira_en > NOW()
RETURNING usuario_id`, tokenHash).Scan(&usuarioID)
		if errors.Is(err, pgx.ErrNoRows) {
			return modelos.ErrRegistroNoEncontrado
		}
		if err != nil {
			return fmt.Errorf("usar enlace de recuperación: %w", err)
		}

		if _, err := tx.Exec(ctx, `
UPDATE usuarios SET contrasena_hash = $2, intentos_fallidos = 0, bloqueado_hasta = NULL, actualizado_en = NOW()
WHERE id = $1`, usuarioID, contrasenaHash); err != nil {
			return fmt.Errorf("actualizar contraseña: %w", err)
		}

		if _, err := tx.Exec(ctx, `
UPDATE sesiones SET revocado_en = NOW(), motivo_revocacion = $2
WHERE usuario_id = $1 AND revocado_en IS NULL`, usuarioID, modelos.MotivoCambioContrasena); err != nil {
			return fmt.Errorf("cerrar sesiones: %w", err)
		}
		return nil
	})

	return usuarioID, err
}
