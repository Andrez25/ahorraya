package servicios

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/Andrez25/ahorraya/internal/correo"
	"github.com/Andrez25/ahorraya/internal/modelos"
)

const maximoAlertas = 50

var ErrLimiteAlertas = fmt.Errorf("%w: alcanzaste el máximo de %d alertas", ErrParametroInvalido, maximoAlertas)

type AlmacenAlertas interface {
	Listar(ctx context.Context, usuarioID int64) ([]modelos.Alerta, error)
	Contar(ctx context.Context, usuarioID int64) (int, error)
	PrecioActual(ctx context.Context, productoID int64) (int64, error)
	Guardar(ctx context.Context, usuarioID, productoID int64, precioObjetivo *int64, precioReferencia int64) (bool, error)
	Quitar(ctx context.Context, usuarioID, productoID int64) (bool, error)
	Disparadas(ctx context.Context) ([]modelos.AlertaDisparada, error)
	MarcarNotificadas(ctx context.Context, ids, precios []int64) error
	ActualizarReferenciasAlza(ctx context.Context) (int64, error)
}

type ServicioAlertas struct {
	almacen  AlmacenAlertas
	enviador correo.Enviador
	registro *slog.Logger
}

func NuevoServicioAlertas(almacen AlmacenAlertas, enviador correo.Enviador, registro *slog.Logger) *ServicioAlertas {
	return &ServicioAlertas{almacen: almacen, enviador: enviador, registro: registro}
}

func (s *ServicioAlertas) Listar(ctx context.Context, usuarioID int64) ([]modelos.Alerta, error) {
	return s.almacen.Listar(ctx, usuarioID)
}

func (s *ServicioAlertas) Guardar(ctx context.Context, usuarioID, productoID int64, precioObjetivo *int64) (bool, error) {
	if productoID < 1 {
		return false, fmt.Errorf("%w: producto_id no válido", ErrParametroInvalido)
	}

	precioActual, err := s.almacen.PrecioActual(ctx, productoID)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return false, fmt.Errorf("%w: el producto %d no existe", ErrNoEncontrado, productoID)
	}
	if err != nil {
		return false, err
	}

	if precioObjetivo != nil {
		if *precioObjetivo < 1 {
			return false, fmt.Errorf("%w: el precio objetivo debe ser mayor que cero", ErrParametroInvalido)
		}
		if *precioObjetivo >= precioActual {
			return false, fmt.Errorf("%w: el precio objetivo debe ser menor al precio actual (%s)",
				ErrParametroInvalido, correo.FormatearPesos(precioActual))
		}
	}

	total, err := s.almacen.Contar(ctx, usuarioID)
	if err != nil {
		return false, err
	}
	if total >= maximoAlertas {
		return false, ErrLimiteAlertas
	}

	return s.almacen.Guardar(ctx, usuarioID, productoID, precioObjetivo, precioActual)
}

func (s *ServicioAlertas) Quitar(ctx context.Context, usuarioID, productoID int64) error {
	eliminada, err := s.almacen.Quitar(ctx, usuarioID, productoID)
	if err != nil {
		return err
	}
	if !eliminada {
		return fmt.Errorf("%w: no tienes una alerta para el producto %d", ErrNoEncontrado, productoID)
	}
	return nil
}

func (s *ServicioAlertas) NotificarBajadas(ctx context.Context) error {
	disparadas, err := s.almacen.Disparadas(ctx)
	if err != nil {
		return err
	}

	enviados, fallidos := 0, 0
	for _, grupo := range agruparPorUsuario(disparadas) {
		productos := make([]correo.ProductoAlerta, 0, len(grupo))
		ids := make([]int64, 0, len(grupo))
		precios := make([]int64, 0, len(grupo))
		for _, alerta := range grupo {
			productos = append(productos, correo.ProductoAlerta{
				Nombre:         alerta.ProductoNombre,
				Tienda:         alerta.TiendaNombre,
				URL:            alerta.URL,
				PrecioAnterior: alerta.PrecioReferencia,
				PrecioActual:   alerta.PrecioActual,
			})
			ids = append(ids, alerta.AlertaID)
			precios = append(precios, alerta.PrecioActual)
		}

		mensaje, err := correo.AlertaPrecios(grupo[0].NombreUsuario, productos)
		if err != nil {
			return err
		}
		mensaje.Para = grupo[0].Correo

		if err := s.enviador.Enviar(ctx, mensaje); err != nil {
			fallidos++
			s.registro.Error("no se pudo enviar la alerta de precio", "usuario_id", grupo[0].UsuarioID, "error", err)
			continue
		}
		if err := s.almacen.MarcarNotificadas(ctx, ids, precios); err != nil {
			return err
		}
		enviados++
	}

	actualizadas, err := s.almacen.ActualizarReferenciasAlza(ctx)
	if err != nil {
		return err
	}

	s.registro.Info("alertas de precio revisadas",
		"productos_que_bajaron", len(disparadas),
		"correos_enviados", enviados,
		"correos_fallidos", fallidos,
		"referencias_actualizadas_por_alza", actualizadas,
	)
	return nil
}

func agruparPorUsuario(disparadas []modelos.AlertaDisparada) [][]modelos.AlertaDisparada {
	grupos := make([][]modelos.AlertaDisparada, 0)
	indice := make(map[int64]int)

	for _, alerta := range disparadas {
		posicion, existe := indice[alerta.UsuarioID]
		if !existe {
			posicion = len(grupos)
			indice[alerta.UsuarioID] = posicion
			grupos = append(grupos, nil)
		}
		grupos[posicion] = append(grupos[posicion], alerta)
	}
	return grupos
}
