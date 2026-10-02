package scraping

import "context"

type ProductoExtraido struct {
	SkuExterno  string
	EAN         string
	Nombre      string
	Marca       string
	Categoria   string
	URL         string
	ImagenURL   string
	Precio      int64
	PrecioLista int64
	Disponible  bool
	Cantidad    float64
	Unidad      string
}

type Proveedor interface {
	Codigo() string
	Buscar(ctx context.Context, termino string, limite int) ([]ProductoExtraido, error)
}
