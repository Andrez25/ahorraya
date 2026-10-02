package modelos

import "time"

type Lista struct {
	ID            int64     `json:"id"`
	Nombre        string    `json:"nombre"`
	CantidadItems int64     `json:"cantidad_items"`
	CreadoEn      time.Time `json:"creado_en"`
	ActualizadoEn time.Time `json:"actualizado_en"`
}

type ItemLista struct {
	ProductoPrecio
	Cantidad int   `json:"cantidad"`
	Subtotal int64 `json:"subtotal"`
}

type DetalleLista struct {
	Lista Lista       `json:"lista"`
	Items []ItemLista `json:"items"`
}

type OfertaItem struct {
	ProductoID   int64
	TiendaCodigo string
	TiendaNombre string
	Precio       int64
}

type TotalTienda struct {
	Codigo           string   `json:"codigo"`
	Nombre           string   `json:"nombre"`
	Total            int64    `json:"total"`
	ItemsEncontrados int      `json:"items_encontrados"`
	Faltantes        []string `json:"faltantes"`
	Completa         bool     `json:"completa"`
}

type CompraItem struct {
	ProductoID     int64  `json:"producto_id"`
	Nombre         string `json:"nombre"`
	Cantidad       int    `json:"cantidad"`
	TiendaCodigo   string `json:"tienda_codigo"`
	TiendaNombre   string `json:"tienda_nombre"`
	PrecioUnitario int64  `json:"precio_unitario"`
	Subtotal       int64  `json:"subtotal"`
}

type CompraDividida struct {
	Total                   int64        `json:"total"`
	AhorroFrenteMejorTienda int64        `json:"ahorro_frente_mejor_tienda"`
	Detalle                 []CompraItem `json:"detalle"`
	SinPrecio               []string     `json:"sin_precio"`
}

type ComparacionLista struct {
	ListaID        int64          `json:"lista_id"`
	Nombre         string         `json:"nombre"`
	TotalItems     int            `json:"total_items"`
	MejorTienda    *TotalTienda   `json:"mejor_tienda"`
	AhorroMaximo   int64          `json:"ahorro_maximo"`
	Tiendas        []TotalTienda  `json:"tiendas"`
	CompraDividida CompraDividida `json:"compra_dividida"`
}
