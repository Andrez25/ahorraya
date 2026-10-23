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

	if err := validarPrecioObjetivo(precioObjetivo, precioActual); err != nil {
		return false, err
	}
	if err := s.verificarCupoAlertas(ctx, usuarioID); err != nil {
		return false, err
	}

	return s.almacen.Guardar(ctx, usuarioID, productoID, precioObjetivo, precioActual)
}

func (s *ServicioAlertas) verificarCupoAlertas(ctx context.Context, usuarioID int64) error {
	total, err := s.almacen.Contar(ctx, usuarioID)
	if err != nil {
		return err
	}
	if total >= maximoAlertas {
		return ErrLimiteAlertas
	}
	return nil
}

func validarPrecioObjetivo(precioObjetivo *int64, precioActual int64) error {
	if precioObjetivo == nil {
		return nil
	}
	if *precioObjetivo < 1 {
		return fmt.Errorf("%w: el precio objetivo debe ser mayor que cero", ErrParametroInvalido)
	}
	if *precioObjetivo >= precioActual {
		return fmt.Errorf("%w: el precio objetivo debe ser menor al precio actual (%s)",
			ErrParametroInvalido, correo.FormatearPesos(precioActual))
	}
	return nil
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
	for _, alertasUsuario := range agruparPorUsuario(disparadas) {
		enviado, err := s.notificarUsuario(ctx, alertasUsuario)
		if err != nil {
			return err
		}
		if enviado {
			enviados++
		} else {
			fallidos++
		}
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

func (s *ServicioAlertas) notificarUsuario(ctx context.Context, alertas []modelos.AlertaDisparada) (bool, error) {
	destinatario := alertas[0]

	mensaje, err := correo.AlertaPrecios(destinatario.NombreUsuario, productosDeAlertas(alertas))
	if err != nil {
		return false, err
	}
	mensaje.Para = destinatario.Correo

	if err := s.enviador.Enviar(ctx, mensaje); err != nil {
		s.registro.Error("no se pudo enviar la alerta de precio", "usuario_id", destinatario.UsuarioID, "error", err)
		return false, nil
	}
	return true, s.almacen.MarcarNotificadas(ctx, idsDeAlertas(alertas), preciosActualesDeAlertas(alertas))
}

func productosDeAlertas(alertas []modelos.AlertaDisparada) []correo.ProductoAlerta {
	productos := make([]correo.ProductoAlerta, 0, len(alertas))
	for _, alerta := range alertas {
		productos = append(productos, correo.ProductoAlerta{
			Nombre:         alerta.ProductoNombre,
			Tienda:         alerta.TiendaNombre,
			URL:            alerta.URL,
			PrecioAnterior: alerta.PrecioReferencia,
			PrecioActual:   alerta.PrecioActual,
		})
	}
	return productos
}

func idsDeAlertas(alertas []modelos.AlertaDisparada) []int64 {
	ids := make([]int64, 0, len(alertas))
	for _, alerta := range alertas {
		ids = append(ids, alerta.AlertaID)
	}
	return ids
}

func preciosActualesDeAlertas(alertas []modelos.AlertaDisparada) []int64 {
	precios := make([]int64, 0, len(alertas))
	for _, alerta := range alertas {
		precios = append(precios, alerta.PrecioActual)
	}
	return precios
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
