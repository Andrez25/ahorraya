package servicios

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Andrez25/ahorraya/internal/modelos"
)

var (
	ErrParametroInvalido = errors.New("parámetro inválido")
	ErrNoEncontrado      = errors.New("recurso no encontrado")
)

const (
	longitudMinimaBusqueda  = 2
	longitudMaximaBusqueda  = 100
	maximoPalabras          = 6
	tamanoPorDefecto        = 20
	tamanoMaximo            = 50
	paginaMaxima            = 500
	diasHistorialPorDefecto = 30
	diasHistorialMaximo     = 365
	minimoTiendasPorDefecto = 2
	minimoTiendasMaximo     = 10
	longitudMaximaTienda    = 30
)

var (
	ordenesValidos     = map[string]bool{"": true, "precio_asc": true, "precio_desc": true, "nombre": true, "precio_unidad": true}
	unidadesValidas    = map[string]bool{"": true, "kg": true, "l": true, "und": true}
	reemplazoTildes    = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")
	reemplazoComodines = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)
)

type AlmacenCatalogo interface {
	BuscarProductos(ctx context.Context, filtro modelos.FiltroBusqueda) ([]modelos.ProductoPrecio, int64, error)
	CompararProductos(ctx context.Context, filtro modelos.FiltroComparacion) ([]modelos.GrupoComparacion, int64, error)
	ExisteProducto(ctx context.Context, id int64) (bool, error)
	Historial(ctx context.Context, id int64, dias int) ([]modelos.PuntoHistorial, error)
	ResumenTiendas(ctx context.Context) ([]modelos.ResumenTienda, error)
}

type ParametrosBusqueda struct {
	Consulta string
	Tienda   string
	Unidad   string
	Orden    string
	Pagina   int
	Tamano   int
}

type ParametrosComparacion struct {
	Consulta      string
	MinimoTiendas int
	Pagina        int
	Tamano        int
}

type ServicioCatalogo struct {
	almacen AlmacenCatalogo
}

func NuevoServicioCatalogo(almacen AlmacenCatalogo) *ServicioCatalogo {
	return &ServicioCatalogo{almacen: almacen}
}

func (s *ServicioCatalogo) Buscar(ctx context.Context, parametros ParametrosBusqueda) ([]modelos.ProductoPrecio, modelos.Paginacion, error) {
	patrones, err := construirPatrones(parametros.Consulta)
	if err != nil {
		return nil, modelos.Paginacion{}, err
	}
	if !ordenesValidos[parametros.Orden] {
		return nil, modelos.Paginacion{}, fmt.Errorf("%w: orden debe ser precio_asc, precio_desc, precio_unidad o nombre", ErrParametroInvalido)
	}
	unidad := normalizarCodigo(parametros.Unidad)
	if !unidadesValidas[unidad] {
		return nil, modelos.Paginacion{}, fmt.Errorf("%w: unidad debe ser kg, l o und", ErrParametroInvalido)
	}
	tienda := normalizarCodigo(parametros.Tienda)
	if len(tienda) > longitudMaximaTienda {
		return nil, modelos.Paginacion{}, fmt.Errorf("%w: tienda no válida", ErrParametroInvalido)
	}

	pagina, tamano := normalizarPaginacion(parametros.Pagina, parametros.Tamano)
	productos, total, err := s.almacen.BuscarProductos(ctx, modelos.FiltroBusqueda{
		Patrones:       patrones,
		Tienda:         tienda,
		Unidad:         unidad,
		Orden:          parametros.Orden,
		Limite:         tamano,
		Desplazamiento: (pagina - 1) * tamano,
	})
	if err != nil {
		return nil, modelos.Paginacion{}, err
	}

	return productos, nuevaPaginacion(pagina, tamano, total), nil
}

func (s *ServicioCatalogo) Comparar(ctx context.Context, parametros ParametrosComparacion) ([]modelos.GrupoComparacion, modelos.Paginacion, error) {
	patrones, err := construirPatrones(parametros.Consulta)
	if err != nil {
		return nil, modelos.Paginacion{}, err
	}

	minimoTiendas := parametros.MinimoTiendas
	if minimoTiendas == 0 {
		minimoTiendas = minimoTiendasPorDefecto
	}
	if minimoTiendas < 1 || minimoTiendas > minimoTiendasMaximo {
		return nil, modelos.Paginacion{}, fmt.Errorf("%w: minimo_tiendas debe estar entre 1 y %d", ErrParametroInvalido, minimoTiendasMaximo)
	}

	pagina, tamano := normalizarPaginacion(parametros.Pagina, parametros.Tamano)
	grupos, total, err := s.almacen.CompararProductos(ctx, modelos.FiltroComparacion{
		Patrones:       patrones,
		MinimoTiendas:  minimoTiendas,
		Limite:         tamano,
		Desplazamiento: (pagina - 1) * tamano,
	})
	if err != nil {
		return nil, modelos.Paginacion{}, err
	}

	for i := range grupos {
		grupos[i].Ahorro = grupos[i].PrecioMaximo - grupos[i].PrecioMinimo
	}

	return grupos, nuevaPaginacion(pagina, tamano, total), nil
}

func (s *ServicioCatalogo) Historial(ctx context.Context, id int64, dias int) ([]modelos.PuntoHistorial, error) {
	if id < 1 {
		return nil, fmt.Errorf("%w: id de producto no válido", ErrParametroInvalido)
	}
	if dias == 0 {
		dias = diasHistorialPorDefecto
	}
	if dias < 1 || dias > diasHistorialMaximo {
		return nil, fmt.Errorf("%w: dias debe estar entre 1 y %d", ErrParametroInvalido, diasHistorialMaximo)
	}

	existe, err := s.almacen.ExisteProducto(ctx, id)
	if err != nil {
		return nil, err
	}
	if !existe {
		return nil, fmt.Errorf("%w: el producto %d no existe", ErrNoEncontrado, id)
	}

	return s.almacen.Historial(ctx, id, dias)
}

func (s *ServicioCatalogo) Tiendas(ctx context.Context) ([]modelos.ResumenTienda, error) {
	return s.almacen.ResumenTiendas(ctx)
}

func construirPatrones(consulta string) ([]string, error) {
	consulta = strings.TrimSpace(consulta)
	longitud := utf8.RuneCountInString(consulta)
	if longitud < longitudMinimaBusqueda || longitud > longitudMaximaBusqueda {
		return nil, fmt.Errorf("%w: la búsqueda debe tener entre %d y %d caracteres",
			ErrParametroInvalido, longitudMinimaBusqueda, longitudMaximaBusqueda)
	}

	palabras := strings.Fields(reemplazoTildes.Replace(strings.ToLower(consulta)))
	if len(palabras) > maximoPalabras {
		palabras = palabras[:maximoPalabras]
	}

	patrones := make([]string, 0, len(palabras))
	for _, palabra := range palabras {
		patrones = append(patrones, "%"+reemplazoComodines.Replace(palabra)+"%")
	}
	return patrones, nil
}

func normalizarPaginacion(pagina, tamano int) (int, int) {
	pagina = max(1, min(pagina, paginaMaxima))
	if tamano < 1 {
		tamano = tamanoPorDefecto
	}
	return pagina, min(tamano, tamanoMaximo)
}

func nuevaPaginacion(pagina, tamano int, total int64) modelos.Paginacion {
	return modelos.Paginacion{
		Pagina:       pagina,
		Tamano:       tamano,
		Total:        total,
		TotalPaginas: int((total + int64(tamano) - 1) / int64(tamano)),
	}
}

func normalizarCodigo(codigo string) string {
	return strings.ToLower(strings.TrimSpace(codigo))
}
