package servicios

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/Andrez25/ahorraya/internal/modelos"
)

const (
	maximoListas        = 20
	maximoItemsPorLista = 100
	cantidadMinima      = 1
	cantidadMaxima      = 99
	longitudMaximaLista = 100
)

var (
	ErrLimiteListas = fmt.Errorf("%w: alcanzaste el máximo de %d listas", ErrParametroInvalido, maximoListas)
	ErrLimiteItems  = fmt.Errorf("%w: una lista puede tener máximo %d productos", ErrParametroInvalido, maximoItemsPorLista)
)

type AlmacenListas interface {
	Contar(ctx context.Context, usuarioID int64) (int, error)
	Crear(ctx context.Context, usuarioID int64, nombre string) (modelos.Lista, error)
	Listar(ctx context.Context, usuarioID int64) ([]modelos.Lista, error)
	Obtener(ctx context.Context, listaID, usuarioID int64) (modelos.Lista, error)
	Renombrar(ctx context.Context, listaID, usuarioID int64, nombre string) (modelos.Lista, error)
	Eliminar(ctx context.Context, listaID, usuarioID int64) (bool, error)
	Items(ctx context.Context, listaID int64) ([]modelos.ItemLista, error)
	ContarItems(ctx context.Context, listaID int64) (int, error)
	ExisteItem(ctx context.Context, listaID, productoID int64) (bool, error)
	GuardarItem(ctx context.Context, listaID, productoID int64, cantidad int) error
	QuitarItem(ctx context.Context, listaID, productoID int64) (bool, error)
	Ofertas(ctx context.Context, listaID int64) ([]modelos.OfertaItem, error)
}

type ServicioListas struct {
	almacen AlmacenListas
}

func NuevoServicioListas(almacen AlmacenListas) *ServicioListas {
	return &ServicioListas{almacen: almacen}
}

func (s *ServicioListas) Listar(ctx context.Context, usuarioID int64) ([]modelos.Lista, error) {
	return s.almacen.Listar(ctx, usuarioID)
}

func (s *ServicioListas) Crear(ctx context.Context, usuarioID int64, nombre string) (modelos.Lista, error) {
	nombre, err := validarNombreLista(nombre)
	if err != nil {
		return modelos.Lista{}, err
	}

	total, err := s.almacen.Contar(ctx, usuarioID)
	if err != nil {
		return modelos.Lista{}, err
	}
	if total >= maximoListas {
		return modelos.Lista{}, ErrLimiteListas
	}

	return s.almacen.Crear(ctx, usuarioID, nombre)
}

func (s *ServicioListas) Detalle(ctx context.Context, usuarioID, listaID int64) (modelos.DetalleLista, error) {
	lista, err := s.obtenerPropia(ctx, usuarioID, listaID)
	if err != nil {
		return modelos.DetalleLista{}, err
	}

	items, err := s.almacen.Items(ctx, listaID)
	if err != nil {
		return modelos.DetalleLista{}, err
	}

	return modelos.DetalleLista{Lista: lista, Items: items}, nil
}

func (s *ServicioListas) Renombrar(ctx context.Context, usuarioID, listaID int64, nombre string) (modelos.Lista, error) {
	nombre, err := validarNombreLista(nombre)
	if err != nil {
		return modelos.Lista{}, err
	}

	lista, err := s.almacen.Renombrar(ctx, listaID, usuarioID, nombre)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return modelos.Lista{}, errListaNoEncontrada(listaID)
	}
	return lista, err
}

func (s *ServicioListas) Eliminar(ctx context.Context, usuarioID, listaID int64) error {
	eliminada, err := s.almacen.Eliminar(ctx, listaID, usuarioID)
	if err != nil {
		return err
	}
	if !eliminada {
		return errListaNoEncontrada(listaID)
	}
	return nil
}

func (s *ServicioListas) GuardarItem(ctx context.Context, usuarioID, listaID, productoID int64, cantidad int) (bool, error) {
	if err := validarItem(productoID, cantidad); err != nil {
		return false, err
	}
	if _, err := s.obtenerPropia(ctx, usuarioID, listaID); err != nil {
		return false, err
	}

	existe, err := s.almacen.ExisteItem(ctx, listaID, productoID)
	if err != nil {
		return false, err
	}
	if !existe {
		if err := s.verificarCupoItems(ctx, listaID); err != nil {
			return false, err
		}
	}

	err = s.almacen.GuardarItem(ctx, listaID, productoID, cantidad)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return false, fmt.Errorf("%w: el producto %d no existe", ErrNoEncontrado, productoID)
	}
	if err != nil {
		return false, err
	}
	return !existe, nil
}

func (s *ServicioListas) verificarCupoItems(ctx context.Context, listaID int64) error {
	total, err := s.almacen.ContarItems(ctx, listaID)
	if err != nil {
		return err
	}
	if total >= maximoItemsPorLista {
		return ErrLimiteItems
	}
	return nil
}

func (s *ServicioListas) QuitarItem(ctx context.Context, usuarioID, listaID, productoID int64) error {
	if _, err := s.obtenerPropia(ctx, usuarioID, listaID); err != nil {
		return err
	}

	eliminado, err := s.almacen.QuitarItem(ctx, listaID, productoID)
	if err != nil {
		return err
	}
	if !eliminado {
		return fmt.Errorf("%w: el producto %d no está en esta lista", ErrNoEncontrado, productoID)
	}
	return nil
}

func (s *ServicioListas) Comparar(ctx context.Context, usuarioID, listaID int64) (modelos.ComparacionLista, error) {
	lista, err := s.obtenerPropia(ctx, usuarioID, listaID)
	if err != nil {
		return modelos.ComparacionLista{}, err
	}

	items, err := s.almacen.Items(ctx, listaID)
	if err != nil {
		return modelos.ComparacionLista{}, err
	}

	ofertas, err := s.almacen.Ofertas(ctx, listaID)
	if err != nil {
		return modelos.ComparacionLista{}, err
	}

	comparacion := calcularComparacion(items, ofertas)
	comparacion.ListaID = lista.ID
	comparacion.Nombre = lista.Nombre
	return comparacion, nil
}

func (s *ServicioListas) obtenerPropia(ctx context.Context, usuarioID, listaID int64) (modelos.Lista, error) {
	if listaID < 1 {
		return modelos.Lista{}, fmt.Errorf("%w: id de lista no válido", ErrParametroInvalido)
	}

	lista, err := s.almacen.Obtener(ctx, listaID, usuarioID)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return modelos.Lista{}, errListaNoEncontrada(listaID)
	}
	return lista, err
}

type claveOferta struct {
	productoID int64
	tienda     string
}

type indiceOfertas struct {
	precios       map[claveOferta]int64
	nombresTienda map[string]string
	ordenTiendas  []string
}

func calcularComparacion(items []modelos.ItemLista, ofertas []modelos.OfertaItem) modelos.ComparacionLista {
	indice := indexarOfertas(ofertas)
	tiendas := calcularTotalesPorTienda(items, indice)
	ordenarTiendas(tiendas)

	resultado := modelos.ComparacionLista{
		TotalItems:     len(items),
		Tiendas:        tiendas,
		CompraDividida: calcularCompraDividida(items, indice),
	}
	completarAhorros(&resultado)
	return resultado
}

func indexarOfertas(ofertas []modelos.OfertaItem) indiceOfertas {
	indice := indiceOfertas{
		precios:       make(map[claveOferta]int64, len(ofertas)),
		nombresTienda: make(map[string]string),
		ordenTiendas:  make([]string, 0),
	}

	for _, oferta := range ofertas {
		clave := claveOferta{oferta.ProductoID, oferta.TiendaCodigo}
		if actual, existe := indice.precios[clave]; !existe || oferta.Precio < actual {
			indice.precios[clave] = oferta.Precio
		}
		if _, existe := indice.nombresTienda[oferta.TiendaCodigo]; !existe {
			indice.nombresTienda[oferta.TiendaCodigo] = oferta.TiendaNombre
			indice.ordenTiendas = append(indice.ordenTiendas, oferta.TiendaCodigo)
		}
	}
	return indice
}

func (i indiceOfertas) precio(productoID int64, tienda string) (int64, bool) {
	precio, existe := i.precios[claveOferta{productoID, tienda}]
	return precio, existe
}

func (i indiceOfertas) mejorOferta(productoID int64) (tienda string, precio int64, existe bool) {
	for _, codigo := range i.ordenTiendas {
		precioTienda, tieneOferta := i.precio(productoID, codigo)
		if tieneOferta && (!existe || precioTienda < precio) {
			tienda, precio, existe = codigo, precioTienda, true
		}
	}
	return tienda, precio, existe
}

func calcularTotalesPorTienda(items []modelos.ItemLista, indice indiceOfertas) []modelos.TotalTienda {
	tiendas := make([]modelos.TotalTienda, 0, len(indice.ordenTiendas))
	for _, codigo := range indice.ordenTiendas {
		tiendas = append(tiendas, calcularTotalTienda(items, indice, codigo))
	}
	return tiendas
}

func calcularTotalTienda(items []modelos.ItemLista, indice indiceOfertas, codigo string) modelos.TotalTienda {
	total := modelos.TotalTienda{Codigo: codigo, Nombre: indice.nombresTienda[codigo], Faltantes: []string{}}
	for _, item := range items {
		precio, existe := indice.precio(item.ID, codigo)
		if !existe {
			total.Faltantes = append(total.Faltantes, item.Nombre)
			continue
		}
		total.Total += precio * int64(item.Cantidad)
		total.ItemsEncontrados++
	}
	total.Completa = len(total.Faltantes) == 0 && len(items) > 0
	return total
}

func ordenarTiendas(tiendas []modelos.TotalTienda) {
	sort.SliceStable(tiendas, func(i, j int) bool {
		a, b := tiendas[i], tiendas[j]
		if a.Completa != b.Completa {
			return a.Completa
		}
		if a.ItemsEncontrados != b.ItemsEncontrados {
			return a.ItemsEncontrados > b.ItemsEncontrados
		}
		return a.Total < b.Total
	})
}

func calcularCompraDividida(items []modelos.ItemLista, indice indiceOfertas) modelos.CompraDividida {
	dividida := modelos.CompraDividida{Detalle: []modelos.CompraItem{}, SinPrecio: []string{}}
	for _, item := range items {
		tienda, precio, existe := indice.mejorOferta(item.ID)
		if !existe {
			dividida.SinPrecio = append(dividida.SinPrecio, item.Nombre)
			continue
		}

		subtotal := precio * int64(item.Cantidad)
		dividida.Total += subtotal
		dividida.Detalle = append(dividida.Detalle, modelos.CompraItem{
			ProductoID:     item.ID,
			Nombre:         item.Nombre,
			Cantidad:       item.Cantidad,
			TiendaCodigo:   tienda,
			TiendaNombre:   indice.nombresTienda[tienda],
			PrecioUnitario: precio,
			Subtotal:       subtotal,
		})
	}
	return dividida
}

func completarAhorros(resultado *modelos.ComparacionLista) {
	completas := filtrarTiendasCompletas(resultado.Tiendas)
	if len(completas) == 0 {
		return
	}

	mejor := completas[0]
	resultado.MejorTienda = &mejor
	resultado.AhorroMaximo = completas[len(completas)-1].Total - mejor.Total
	if len(resultado.CompraDividida.SinPrecio) == 0 {
		resultado.CompraDividida.AhorroFrenteMejorTienda = mejor.Total - resultado.CompraDividida.Total
	}
}

func filtrarTiendasCompletas(tiendas []modelos.TotalTienda) []modelos.TotalTienda {
	completas := make([]modelos.TotalTienda, 0, len(tiendas))
	for _, tienda := range tiendas {
		if tienda.Completa {
			completas = append(completas, tienda)
		}
	}
	return completas
}

func validarItem(productoID int64, cantidad int) error {
	if productoID < 1 {
		return fmt.Errorf("%w: producto_id no válido", ErrParametroInvalido)
	}
	if cantidad < cantidadMinima || cantidad > cantidadMaxima {
		return fmt.Errorf("%w: la cantidad debe estar entre %d y %d", ErrParametroInvalido, cantidadMinima, cantidadMaxima)
	}
	return nil
}

func validarNombreLista(nombre string) (string, error) {
	nombre = strings.Join(strings.Fields(nombre), " ")
	longitud := utf8.RuneCountInString(nombre)
	if longitud < 1 || longitud > longitudMaximaLista {
		return "", fmt.Errorf("%w: el nombre de la lista debe tener entre 1 y %d caracteres", ErrParametroInvalido, longitudMaximaLista)
	}
	return nombre, nil
}

func errListaNoEncontrada(listaID int64) error {
	return fmt.Errorf("%w: la lista %d no existe", ErrNoEncontrado, listaID)
}
