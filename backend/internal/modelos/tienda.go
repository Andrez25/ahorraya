package modelos

type Tienda struct {
	ID             int16
	Codigo         string
	Nombre         string
	URLBase        string
	CategoriaRaiz  string
	PausaMs        int32
	LimiteBusqueda int32
	Excluidas      string
	Plataforma     string
}

type ResultadoLimpieza struct {
	Precios     int64
	Productos   int64
	Ejecuciones int64
}
