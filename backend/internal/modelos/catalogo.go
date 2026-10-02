package modelos

import "time"

type ProductoPrecio struct {
	ID           int64   `json:"id"`
	Nombre       string  `json:"nombre"`
	Marca        *string `json:"marca"`
	EAN          *string `json:"ean"`
	URL          string  `json:"url"`
	ImagenURL    *string `json:"imagen_url"`
	TiendaCodigo string  `json:"tienda_codigo"`
	TiendaNombre string  `json:"tienda_nombre"`
	Precio       int64   `json:"precio"`
	PrecioLista  *int64  `json:"precio_lista"`
	Disponible   bool    `json:"disponible"`
	Fecha        string  `json:"fecha"`

	Cantidad        *float64 `json:"cantidad"`
	UnidadMedida    *string  `json:"unidad_medida"`
	PrecioPorUnidad *int64   `json:"precio_por_unidad"`
}

type Oferta struct {
	ProductoID   int64  `json:"producto_id"`
	TiendaCodigo string `json:"tienda_codigo"`
	TiendaNombre string `json:"tienda_nombre"`
	Nombre       string `json:"nombre"`
	Precio       int64  `json:"precio"`
	PrecioLista  *int64 `json:"precio_lista"`
	Disponible   bool   `json:"disponible"`
	URL          string `json:"url"`
	Fecha        string `json:"fecha"`

	Cantidad        *float64 `json:"cantidad"`
	UnidadMedida    *string  `json:"unidad_medida"`
	PrecioPorUnidad *int64   `json:"precio_por_unidad"`
}

type GrupoComparacion struct {
	EAN          string   `json:"ean"`
	Nombre       string   `json:"nombre"`
	ImagenURL    *string  `json:"imagen_url"`
	PrecioMinimo int64    `json:"precio_minimo"`
	PrecioMaximo int64    `json:"precio_maximo"`
	Ahorro       int64    `json:"ahorro"`
	Tiendas      int64    `json:"tiendas"`
	Ofertas      []Oferta `json:"ofertas"`
}

type PuntoHistorial struct {
	Fecha       string `json:"fecha"`
	Precio      int64  `json:"precio"`
	PrecioLista *int64 `json:"precio_lista"`
	Disponible  bool   `json:"disponible"`
}

type ResumenTienda struct {
	Codigo              string     `json:"codigo"`
	Nombre              string     `json:"nombre"`
	URLBase             string     `json:"url_base"`
	Productos           int64      `json:"productos"`
	UltimaActualizacion *time.Time `json:"ultima_actualizacion"`
}

type Paginacion struct {
	Pagina       int   `json:"pagina"`
	Tamano       int   `json:"tamano"`
	Total        int64 `json:"total"`
	TotalPaginas int   `json:"total_paginas"`
}

type FiltroBusqueda struct {
	Patrones       []string
	Tienda         string
	Unidad         string
	Orden          string
	Limite         int
	Desplazamiento int
}

type FiltroComparacion struct {
	Patrones       []string
	MinimoTiendas  int
	Limite         int
	Desplazamiento int
}
