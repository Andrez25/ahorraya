package medidas

import "testing"

func TestExtraer(t *testing.T) {
	casos := []struct {
		nombre   string
		cantidad float64
		unidad   string
	}{
		{"Arroz Diana 500 G", 0.5, Kilo},
		{"ARROZ DIANA 500 GR", 0.5, Kilo},
		{"Arroz Diana blanco x5kg", 5, Kilo},
		{"Arroz Sonora x5kg", 5, Kilo},
		{"Arroz Flor Huila 10 Kg ARROZ FLOR HUILA 10 KG", 10, Kilo},
		{"Arroz Premium Albar 1000 Grs", 1, Kilo},
		{"Arroz Estándar Albar 2500 G", 2.5, Kilo},
		{"Arroz Mi Arroz 454 G", 0.454, Kilo},
		{"Arroz Castellano Premium sushi x500g", 0.5, Kilo},
		{"ARROZ CASTELLANO SUSHI 500G", 0.5, Kilo},
		{"Arroz SONORA blanco (5000  gr)", 5, Kilo},
		{"Arroz EKONO blanco (454  gr)", 0.454, Kilo},
		{"Panela redonda 1 libra", 0.5, Kilo},
		{"Café molido 2,5 kg", 2.5, Kilo},
		{"Azúcar 1.000 g", 1, Kilo},
		{"Aceite de girasol 3000 ml", 3, Litro},
		{"Aceite vegetal 1 L", 1, Litro},
		{"Gaseosa 1,5 Lt", 1.5, Litro},
		{"Leche entera bolsa 1100 ml x 6", 6.6, Litro},
		{"Leche deslactosada 6 x 1100 ml", 6.6, Litro},
		{"Atún en aceite 160 g x 3 und", 0.48, Kilo},
		{"Soplado arroz Susi x 6 und", 6, Unidad},
		{"Huevos AA x 30 und", 30, Unidad},
		{"Papel higiénico x 12 rollos", 12, Unidad},
		{"Shampoo anticaspa 400 ml", 0.4, Litro},
		{"Crema dental 75 ML x 3", 0.225, Litro},
		{"Arroz Roa 10 x2.5kg", 2.5, Kilo},
		{"Arroz Mi Arroz Paca Económica 11,35 Kg x25 Unds ARROZ MI ARROZ ECON PACA 25un 11.35KG", 11.35, Kilo},
		{"ARROZ MI ARROZ MINI BULTO 10 KG", 10, Kilo},
		{"Arroz Máxima Blanco x5000grs", 5, Kilo},
		{"Aceite 2 x 3 L", 3, Litro},
	}

	for _, caso := range casos {
		medida, ok := Extraer(caso.nombre)
		if !ok {
			t.Errorf("%q: no se encontró medida", caso.nombre)
			continue
		}
		if medida.Unidad != caso.unidad || medida.Cantidad != caso.cantidad {
			t.Errorf("%q: se esperaba %v %s, se obtuvo %v %s", caso.nombre, caso.cantidad, caso.unidad, medida.Cantidad, medida.Unidad)
		}
	}
}

func TestSinMedida(t *testing.T) {
	for _, nombre := range []string{
		"Kit #3 Donación - Alimentos",
		"Crema dental 3 en 1",
		"Detergente en polvo",
		"Chocolate de mesa",
		"Arroz Max 2026",
		"Galletas 99999 kg",
	} {
		if medida, ok := Extraer(nombre); ok {
			t.Errorf("%q: no debería tener medida, se obtuvo %v %s", nombre, medida.Cantidad, medida.Unidad)
		}
	}
}
