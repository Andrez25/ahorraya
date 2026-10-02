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

func main() {
	promover := flag.String("promover", "", "correo del usuario que será administrador")
	degradar := flag.String("degradar", "", "correo del administrador que volverá a ser usuario normal")
	flag.Parse()

	if err := ejecutar(*promover, *degradar); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func ejecutar(promover, degradar string) error {
	correo, rol := promover, modelos.RolAdministrador
	if degradar != "" {
		correo, rol = degradar, modelos.RolUsuario
	}
	if correo == "" || (promover != "" && degradar != "") {
		return errors.New("usa -promover correo@ejemplo.com o -degradar correo@ejemplo.com (solo uno)")
	}

	cfg, err := config.Cargar()
	if err != nil {
		return err
	}

	ctx, cancelar := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelar()

	pool, err := basedatos.Conectar(ctx, cfg.URLBaseDatos, 2)
	if err != nil {
		return err
	}
	defer pool.Close()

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
