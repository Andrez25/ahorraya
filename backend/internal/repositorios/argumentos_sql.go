package repositorios

import (
	"fmt"
	"strings"
)

type argumentosSQL struct {
	valores []any
}

func (a *argumentosSQL) agregar(valor any) string {
	a.valores = append(a.valores, valor)
	return fmt.Sprintf("$%d", len(a.valores))
}

func clausulaNombrePorPalabra(patrones []string, argumentos *argumentosSQL) string {
	condiciones := make([]string, len(patrones))
	for i, patron := range patrones {
		condiciones[i] = "unaccent_inmutable(p.nombre) ILIKE " + argumentos.agregar(patron)
	}
	return strings.Join(condiciones, " AND ")
}
