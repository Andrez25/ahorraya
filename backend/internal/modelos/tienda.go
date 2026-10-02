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
