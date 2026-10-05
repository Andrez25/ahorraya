package repositorios

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	columnasUsuario   = `id, nombre, correo, contrasena_hash, rol, intentos_fallidos, bloqueado_hasta, creado_en`
	codigoDuplicadoPG = "23505"
)

type RepositorioUsuarios struct {
	pool *pgxpool.Pool
}

func NuevoRepositorioUsuarios(pool *pgxpool.Pool) *RepositorioUsuarios {
	return &RepositorioUsuarios{pool: pool}
}

func (r *RepositorioUsuarios) Crear(ctx context.Context, nombre, correo, contrasenaHash, politicaVersion string) (modelos.Usuario, error) {
	fila := r.pool.QueryRow(ctx,
		`INSERT INTO usuarios (nombre, correo, contrasena_hash, politica_version, politica_aceptada_en)
VALUES ($1, $2, $3, $4, now()) RETURNING `+columnasUsuario,
		nombre, correo, contrasenaHash, politicaVersion,
	)

	usuario, err := escanearUsuario(fila)
	var errPG *pgconn.PgError
	if errors.As(err, &errPG) && errPG.Code == codigoDuplicadoPG {
		return modelos.Usuario{}, modelos.ErrCorreoDuplicado
	}
	if err != nil {
		return modelos.Usuario{}, fmt.Errorf("crear usuario: %w", err)
	}
	return usuario, nil
}

func (r *RepositorioUsuarios) BuscarPorCorreo(ctx context.Context, correo string) (modelos.Usuario, error) {
	return escanearUsuario(r.pool.QueryRow(ctx,
		`SELECT `+columnasUsuario+` FROM usuarios WHERE LOWER(correo) = LOWER($1)`, correo))
}

func (r *RepositorioUsuarios) BuscarPorID(ctx context.Context, id int64) (modelos.Usuario, error) {
	return escanearUsuario(r.pool.QueryRow(ctx,
		`SELECT `+columnasUsuario+` FROM usuarios WHERE id = $1`, id))
}

func (r *RepositorioUsuarios) ActualizarNombre(ctx context.Context, id int64, nombre string) (modelos.Usuario, error) {
	return escanearUsuario(r.pool.QueryRow(ctx,
		`UPDATE usuarios SET nombre = $2, actualizado_en = NOW() WHERE id = $1 RETURNING `+columnasUsuario,
		id, nombre))
}

func (r *RepositorioUsuarios) ActualizarContrasena(ctx context.Context, id int64, contrasenaHash string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE usuarios SET contrasena_hash = $2, actualizado_en = NOW() WHERE id = $1`, id, contrasenaHash)
	if err != nil {
		return fmt.Errorf("actualizar contraseña: %w", err)
	}
	return nil
}

func (r *RepositorioUsuarios) RegistrarIntentoFallido(ctx context.Context, id int64, maximoIntentos int, bloqueo time.Duration) error {
	_, err := r.pool.Exec(ctx, `
UPDATE usuarios SET
    intentos_fallidos = CASE WHEN intentos_fallidos + 1 >= $2 THEN 0 ELSE intentos_fallidos + 1 END,
    bloqueado_hasta   = CASE WHEN intentos_fallidos + 1 >= $2 THEN NOW() + make_interval(secs => $3) ELSE bloqueado_hasta END,
    actualizado_en    = NOW()
WHERE id = $1`, id, maximoIntentos, bloqueo.Seconds())
	if err != nil {
		return fmt.Errorf("registrar intento fallido: %w", err)
	}
	return nil
}

func (r *RepositorioUsuarios) RegistrarAccesoExitoso(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, `
UPDATE usuarios SET intentos_fallidos = 0, bloqueado_hasta = NULL, ultimo_acceso = NOW()
WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("registrar acceso: %w", err)
	}
	return nil
}

func (r *RepositorioUsuarios) CrearSesion(ctx context.Context, sesion modelos.NuevaSesion) error {
	_, err := r.pool.Exec(ctx, `
INSERT INTO sesiones (usuario_id, token_hash, expira_en, agente, ip)
VALUES ($1, $2, $3, $4, $5)`,
		sesion.UsuarioID, sesion.TokenHash, sesion.ExpiraEn, sesion.Agente, sesion.IP)
	if err != nil {
		return fmt.Errorf("crear sesión: %w", err)
	}
	return nil
}

func (r *RepositorioUsuarios) BuscarSesionPorHash(ctx context.Context, tokenHash string) (modelos.Sesion, error) {
	var sesion modelos.Sesion
	err := r.pool.QueryRow(ctx,
		`SELECT id, usuario_id, expira_en, revocado_en, motivo_revocacion FROM sesiones WHERE token_hash = $1`, tokenHash,
	).Scan(&sesion.ID, &sesion.UsuarioID, &sesion.ExpiraEn, &sesion.RevocadoEn, &sesion.Motivo)
	if errors.Is(err, pgx.ErrNoRows) {
		return sesion, modelos.ErrRegistroNoEncontrado
	}
	if err != nil {
		return sesion, fmt.Errorf("buscar sesión: %w", err)
	}
	return sesion, nil
}

func (r *RepositorioUsuarios) RotarSesion(ctx context.Context, idAnterior int64, nueva modelos.NuevaSesion) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		resultado, err := tx.Exec(ctx,
			`UPDATE sesiones SET revocado_en = NOW(), motivo_revocacion = $2 WHERE id = $1 AND revocado_en IS NULL`,
			idAnterior, modelos.MotivoRotada)
		if err != nil {
			return fmt.Errorf("revocar sesión anterior: %w", err)
		}
		if resultado.RowsAffected() != 1 {
			return modelos.ErrSesionYaRevocada
		}

		_, err = tx.Exec(ctx, `
INSERT INTO sesiones (usuario_id, token_hash, expira_en, agente, ip)
VALUES ($1, $2, $3, $4, $5)`,
			nueva.UsuarioID, nueva.TokenHash, nueva.ExpiraEn, nueva.Agente, nueva.IP)
		if err != nil {
			return fmt.Errorf("crear sesión nueva: %w", err)
		}
		return nil
	})
}

func (r *RepositorioUsuarios) RevocarSesion(ctx context.Context, id int64, motivo string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE sesiones SET revocado_en = NOW(), motivo_revocacion = $2 WHERE id = $1 AND revocado_en IS NULL`, id, motivo)
	if err != nil {
		return fmt.Errorf("revocar sesión: %w", err)
	}
	return nil
}

func (r *RepositorioUsuarios) RevocarSesionesUsuario(ctx context.Context, usuarioID int64, motivo string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE sesiones SET revocado_en = NOW(), motivo_revocacion = $2 WHERE usuario_id = $1 AND revocado_en IS NULL`,
		usuarioID, motivo)
	if err != nil {
		return fmt.Errorf("revocar sesiones del usuario: %w", err)
	}
	return nil
}

func escanearUsuario(fila pgx.Row) (modelos.Usuario, error) {
	var usuario modelos.Usuario
	err := fila.Scan(
		&usuario.ID, &usuario.Nombre, &usuario.Correo, &usuario.ContrasenaHash, &usuario.Rol,
		&usuario.IntentosFallidos, &usuario.BloqueadoHasta, &usuario.CreadoEn,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return usuario, modelos.ErrRegistroNoEncontrado
	}
	return usuario, err
}

func (r *RepositorioUsuarios) ContarAdministradores(ctx context.Context) (int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM usuarios WHERE rol = 'administrador'`).Scan(&total); err != nil {
		return 0, fmt.Errorf("contar administradores: %w", err)
	}
	return total, nil
}

func (r *RepositorioUsuarios) Eliminar(ctx context.Context, id int64) error {
	etiqueta, err := r.pool.Exec(ctx, `DELETE FROM usuarios WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("eliminar usuario: %w", err)
	}
	if etiqueta.RowsAffected() == 0 {
		return modelos.ErrRegistroNoEncontrado
	}
	return nil
}
