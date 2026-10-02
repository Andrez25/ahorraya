package modelos

type Tienda struct {
	ID             int16
	Codigo         string
	Nombre         string
	URLBase        string
	CategoriaRaiz  string
	PausaMs        int32
	LimiteBusqueda int32
}

type ResultadoLimpieza struct {
	Precios     int64
	Productos   int64
	Ejecuciones int64
}
