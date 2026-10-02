package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Andrez25/ahorraya/internal/basedatos"
	"github.com/Andrez25/ahorraya/internal/config"
	"github.com/Andrez25/ahorraya/internal/medidas"
	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/Andrez25/ahorraya/internal/repositorios"
	"github.com/jackc/pgx/v5/pgxpool"
)

const tamanoLoteMedidas = 1000

func main() {
	promover := flag.String("promover", "", "correo del usuario que será administrador")
	degradar := flag.String("degradar", "", "correo del administrador que volverá a ser usuario normal")
	recalcular := flag.Bool("recalcular-medidas", false, "calcula la cantidad y unidad de medida de todos los productos")
	flag.Parse()

	if err := ejecutar(*promover, *degradar, *recalcular); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func ejecutar(promover, degradar string, recalcular bool) error {
	acciones := 0
	for _, activa := range []bool{promover != "", degradar != "", recalcular} {
		if activa {
			acciones++
		}
	}
	if acciones != 1 {
		return errors.New("usa solo una opción: -promover correo, -degradar correo o -recalcular-medidas")
	}

	cfg, err := config.Cargar()
	if err != nil {
		return err
	}

	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancelar()

	pool, err := basedatos.Conectar(ctx, cfg.URLBaseDatos, 2)
	if err != nil {
		return err
	}
	defer pool.Close()

	repositorio := repositorios.NuevoRepositorioAdmin(pool)
	if recalcular {
		return recalcularMedidas(ctx, repositorio)
	}
	return cambiarRol(ctx, pool, promover, degradar)
}

func cambiarRol(ctx context.Context, pool *pgxpool.Pool, promover, degradar string) error {
	correo, rol := promover, modelos.RolAdministrador
	if degradar != "" {
		correo, rol = degradar, modelos.RolUsuario
	}

	usuario, err := repositorios.NuevoRepositorioAdmin(pool).CambiarRolPorCorreo(ctx, correo, rol)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return fmt.Errorf("no existe un usuario con el correo %s", correo)
	}
	if err != nil {
		return err
	}

	fmt.Printf("listo: %s (%s) ahora tiene el rol %q\n", usuario.Nombre, usuario.Correo, usuario.Rol)
	return nil
}

func recalcularMedidas(ctx context.Context, repositorio *repositorios.RepositorioAdmin) error {
	productos, err := repositorio.NombresProductos(ctx)
	if err != nil {
		return err
	}

	var (
		ids        []int64
		cantidades []float64
		unidades   []string
		porUnidad  = map[string]int{}
	)

	guardar := func() error {
		if err := repositorio.GuardarMedidas(ctx, ids, cantidades, unidades); err != nil {
			return err
		}
		ids, cantidades, unidades = ids[:0], cantidades[:0], unidades[:0]
		return nil
	}

	for _, producto := range productos {
		medida, encontrada := medidas.Extraer(producto.Nombre)
		if !encontrada {
			continue
		}
		ids = append(ids, producto.ID)
		cantidades = append(cantidades, medida.Cantidad)
		unidades = append(unidades, medida.Unidad)
		porUnidad[medida.Unidad]++

		if len(ids) >= tamanoLoteMedidas {
			if err := guardar(); err != nil {
				return err
			}
		}
	}
	if err := guardar(); err != nil {
		return err
	}

	conMedida := porUnidad[medidas.Kilo] + porUnidad[medidas.Litro] + porUnidad[medidas.Unidad]
	porcentaje := 0.0
	if len(productos) > 0 {
		porcentaje = float64(conMedida) * 100 / float64(len(productos))
	}

	fmt.Printf("productos revisados: %d\n", len(productos))
	fmt.Printf("con medida: %d (%.1f%%) -> kilos: %d, litros: %d, unidades: %d\n",
		conMedida, porcentaje, porUnidad[medidas.Kilo], porUnidad[medidas.Litro], porUnidad[medidas.Unidad])
	fmt.Printf("sin medida en el nombre: %d\n", len(productos)-conMedida)
	return nil
}
