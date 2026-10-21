package pruebasbd

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Andrez25/ahorraya/migraciones"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const VariableEntorno = "URL_BASE_DATOS_PRUEBAS"

type BaseDePrueba struct {
	Pool   *pgxpool.Pool
	nombre string
	admin  string
}

func Ejecutar(m *testing.M, sufijo string, destino **BaseDePrueba) int {
	direccion := os.Getenv(VariableEntorno)
	if direccion == "" {
		return m.Run()
	}

	base, err := crear(direccion, sufijo)
	if err != nil {
		fmt.Fprintf(os.Stderr, "no se pudo preparar la base de datos de pruebas: %v\n", err)
		return 1
	}
	*destino = base

	codigo := m.Run()
	base.cerrar()
	return codigo
}

func Requerir(t *testing.T, base *BaseDePrueba) *pgxpool.Pool {
	t.Helper()
	if base == nil {
		t.Skipf("define %s para ejecutar las pruebas contra PostgreSQL", VariableEntorno)
	}
	return base.Pool
}

func crear(direccion, sufijo string) (*BaseDePrueba, error) {
	ctx, cancelar := context.WithTimeout(context.Background(), time.Minute)
	defer cancelar()

	destino, err := url.Parse(direccion)
	if err != nil {
		return nil, fmt.Errorf("%s inválida: %w", VariableEntorno, err)
	}
	nombre := strings.TrimPrefix(destino.Path, "/") + "_" + sufijo

	administracion := *destino
	administracion.Path = "/postgres"
	conexion, err := pgx.Connect(ctx, administracion.String())
	if err != nil {
		return nil, err
	}
	defer conexion.Close(ctx)

	identificador := pgx.Identifier{nombre}.Sanitize()
	if _, err := conexion.Exec(ctx, "DROP DATABASE IF EXISTS "+identificador+" WITH (FORCE)"); err != nil {
		return nil, err
	}
	if _, err := conexion.Exec(ctx, "CREATE DATABASE "+identificador); err != nil {
		return nil, err
	}

	destino.Path = "/" + nombre
	if err := migrar(destino.String()); err != nil {
		return nil, err
	}

	pool, err := pgxpool.New(ctx, destino.String())
	if err != nil {
		return nil, err
	}
	return &BaseDePrueba{Pool: pool, nombre: nombre, admin: administracion.String()}, nil
}

func migrar(direccion string) error {
	fuente, err := iofs.New(migraciones.Archivos, ".")
	if err != nil {
		return err
	}
	migrador, err := migrate.NewWithSourceInstance("iofs", fuente, "pgx5://"+strings.SplitN(direccion, "://", 2)[1])
	if err != nil {
		return err
	}
	defer migrador.Close()

	if err := migrador.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("aplicar migraciones: %w", err)
	}
	return nil
}

func (b *BaseDePrueba) cerrar() {
	b.Pool.Close()
	ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelar()

	conexion, err := pgx.Connect(ctx, b.admin)
	if err != nil {
		return
	}
	defer conexion.Close(ctx)
	_, _ = conexion.Exec(ctx, "DROP DATABASE IF EXISTS "+pgx.Identifier{b.nombre}.Sanitize()+" WITH (FORCE)")
}

func (b *BaseDePrueba) Vaciar(t *testing.T) {
	t.Helper()
	_, err := b.Pool.Exec(context.Background(), `
TRUNCATE usuarios, productos, precios, ejecuciones_scraping, terminos_busqueda, limites_peticiones
RESTART IDENTITY CASCADE;
UPDATE tiendas SET activa = TRUE`)
	if err != nil {
		t.Fatalf("vaciar la base de pruebas: %v", err)
	}
}

type Producto struct {
	Tienda string
	Sku    string
	EAN    string
	Nombre string
	Precio int64
}

func (b *BaseDePrueba) CrearProducto(t *testing.T, p Producto, dias ...int) int64 {
	t.Helper()
	ctx := context.Background()

	var id int64
	err := b.Pool.QueryRow(ctx, `
INSERT INTO productos (tienda_id, sku_externo, ean, nombre, url, cantidad, unidad_medida)
SELECT id, $2::text, NULLIF($3::text, ''), $4::text, url_base || '/' || $2::text, 1, 'kg' FROM tiendas WHERE codigo = $1
RETURNING id`, p.Tienda, p.Sku, p.EAN, p.Nombre).Scan(&id)
	if err != nil {
		t.Fatalf("crear producto %q: %v", p.Nombre, err)
	}

	if len(dias) == 0 {
		dias = []int{0}
	}
	for i, hace := range dias {
		precio := p.Precio + int64(i*100)
		if _, err := b.Pool.Exec(ctx, `
INSERT INTO precios (producto_id, precio, precio_lista, disponible, fecha_captura)
VALUES ($1, $2, $3, TRUE, CURRENT_DATE - $4::int)`, id, precio, precio+500, hace); err != nil {
			t.Fatalf("crear precio de %q: %v", p.Nombre, err)
		}
	}
	return id
}
