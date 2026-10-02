package modelos

import "time"

type MejorOferta struct {
	ProductoID   int64  `json:"producto_id"`
	TiendaCodigo string `json:"tienda_codigo"`
	TiendaNombre string `json:"tienda_nombre"`
	Precio       int64  `json:"precio"`
	Ahorro       int64  `json:"ahorro"`
}

type Favorito struct {
	ProductoPrecio
	AgregadoEn  time.Time    `json:"agregado_en"`
	MejorOferta *MejorOferta `json:"mejor_oferta"`
}
