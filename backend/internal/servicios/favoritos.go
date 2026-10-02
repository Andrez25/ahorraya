package servicios

import (
	"context"
	"errors"
	"fmt"

	"github.com/Andrez25/ahorraya/internal/modelos"
)

const maximoFavoritos = 200

var ErrLimiteFavoritos = fmt.Errorf("%w: alcanzaste el máximo de %d favoritos", ErrParametroInvalido, maximoFavoritos)

type AlmacenFavoritos interface {
	Listar(ctx context.Context, usuarioID int64, limite, desplazamiento int) ([]modelos.Favorito, int64, error)
	Existe(ctx context.Context, usuarioID, productoID int64) (bool, error)
	Contar(ctx context.Context, usuarioID int64) (int, error)
	Agregar(ctx context.Context, usuarioID, productoID int64) error
	Quitar(ctx context.Context, usuarioID, productoID int64) (bool, error)
}

type ServicioFavoritos struct {
	almacen AlmacenFavoritos
}

func NuevoServicioFavoritos(almacen AlmacenFavoritos) *ServicioFavoritos {
	return &ServicioFavoritos{almacen: almacen}
}

func (s *ServicioFavoritos) Listar(ctx context.Context, usuarioID int64, pagina, tamano int) ([]modelos.Favorito, modelos.Paginacion, error) {
	pagina, tamano = normalizarPaginacion(pagina, tamano)

	favoritos, total, err := s.almacen.Listar(ctx, usuarioID, tamano, (pagina-1)*tamano)
	if err != nil {
		return nil, modelos.Paginacion{}, err
	}

	for i := range favoritos {
		favoritos[i].MejorOferta = depurarMejorOferta(favoritos[i])
	}

	return favoritos, nuevaPaginacion(pagina, tamano, total), nil
}

func (s *ServicioFavoritos) Agregar(ctx context.Context, usuarioID, productoID int64) (bool, error) {
	if productoID < 1 {
		return false, fmt.Errorf("%w: producto_id no válido", ErrParametroInvalido)
	}

	existe, err := s.almacen.Existe(ctx, usuarioID, productoID)
	if err != nil {
		return false, err
	}
	if existe {
		return false, nil
	}

	total, err := s.almacen.Contar(ctx, usuarioID)
	if err != nil {
		return false, err
	}
	if total >= maximoFavoritos {
		return false, ErrLimiteFavoritos
	}

	if err := s.almacen.Agregar(ctx, usuarioID, productoID); err != nil {
		if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
			return false, fmt.Errorf("%w: el producto %d no existe", ErrNoEncontrado, productoID)
		}
		return false, err
	}
	return true, nil
}

func (s *ServicioFavoritos) Quitar(ctx context.Context, usuarioID, productoID int64) error {
	if productoID < 1 {
		return fmt.Errorf("%w: producto_id no válido", ErrParametroInvalido)
	}

	eliminado, err := s.almacen.Quitar(ctx, usuarioID, productoID)
	if err != nil {
		return err
	}
	if !eliminado {
		return fmt.Errorf("%w: el producto %d no está en tus favoritos", ErrNoEncontrado, productoID)
	}
	return nil
}

func depurarMejorOferta(favorito modelos.Favorito) *modelos.MejorOferta {
	oferta := favorito.MejorOferta
	if oferta == nil || oferta.ProductoID == favorito.ID || oferta.Precio >= favorito.Precio {
		return nil
	}
	oferta.Ahorro = favorito.Precio - oferta.Precio
	return oferta
}
