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
	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/Andrez25/ahorraya/internal/repositorios"
)

const (
	tiempoMaximoTarea = 5 * time.Minute
	conexionesMaximas = 2
)

var errAccionUnica = errors.New("usa solo una opción: -promover correo, -degradar correo o -recalcular-medidas")

type opciones struct {
	promover   string
	degradar   string
	recalcular bool
}

func main() {
	var elegidas opciones
	flag.StringVar(&elegidas.promover, "promover", "", "correo del usuario que será administrador")
	flag.StringVar(&elegidas.degradar, "degradar", "", "correo del administrador que volverá a ser usuario normal")
	flag.BoolVar(&elegidas.recalcular, "recalcular-medidas", false, "calcula la cantidad y unidad de medida de todos los productos")
	flag.Parse()

	if err := ejecutar(elegidas); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func ejecutar(elegidas opciones) error {
	if elegidas.cantidadAcciones() != 1 {
		return errAccionUnica
	}

	cfg, err := config.Cargar()
	if err != nil {
		return err
	}

	ctx, cancelar := context.WithTimeout(context.Background(), tiempoMaximoTarea)
	defer cancelar()

	pool, err := basedatos.Conectar(ctx, cfg.URLBaseDatos, conexionesMaximas)
	if err != nil {
		return err
	}
	defer pool.Close()

	repositorio := repositorios.NuevoRepositorioAdmin(pool)
	if elegidas.recalcular {
		return recalcularMedidas(ctx, repositorio)
	}
	return cambiarRol(ctx, repositorio, elegidas)
}

func (o opciones) cantidadAcciones() int {
	cantidad := 0
	for _, activa := range []bool{o.promover != "", o.degradar != "", o.recalcular} {
		if activa {
			cantidad++
		}
	}
	return cantidad
}

func cambiarRol(ctx context.Context, repositorio *repositorios.RepositorioAdmin, elegidas opciones) error {
	correo, rol := elegidas.promover, modelos.RolAdministrador
	if elegidas.degradar != "" {
		correo, rol = elegidas.degradar, modelos.RolUsuario
	}

	usuario, err := repositorio.CambiarRolPorCorreo(ctx, correo, rol)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return fmt.Errorf("no existe un usuario con el correo %s", correo)
	}
	if err != nil {
		return err
	}

	fmt.Printf("listo: %s (%s) ahora tiene el rol %q\n", usuario.Nombre, usuario.Correo, usuario.Rol)
	return nil
}
