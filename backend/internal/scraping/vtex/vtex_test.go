package vtex

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Andrez25/ahorraya/internal/scraping"
)

const respuestaPrueba = `[
 {"productName":"Kit Donación","categories":["/Donaciones/Kits/","/Donaciones/"],"items":[{"itemId":"1","sellers":[{"commertialOffer":{"Price":14650}}]}]},
 {"productName":"Arroz Diana","categories":["/Despensa/Granos/","/Despensa/"],"items":[{"itemId":"2","ean":"7702511000014","sellers":[{"sellerDefault":true,"commertialOffer":{"Price":1990,"IsAvailable":true}}]}]},
 {"productName":"Olla arrocera","categories":["/Extraordinarios/Hogar/"],"items":[{"itemId":"3","sellers":[{"commertialOffer":{"Price":89900}}]}]},
 {"productName":"Leche","categories":["/Lácteos y huevos/"],"items":[{"itemId":"4","sellers":[{"commertialOffer":{"Price":3900}}]}]}
]`

func servidorPrueba(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("ft") == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write([]byte(respuestaPrueba))
	}))
}

func skus(t *testing.T, proveedor *Proveedor) []string {
	t.Helper()
	productos, err := proveedor.Buscar(context.Background(), "arroz diana", 10)
	if err != nil {
		t.Fatal(err)
	}
	resultado := make([]string, 0, len(productos))
	for _, producto := range productos {
		resultado = append(resultado, producto.SkuExterno)
	}
	return resultado
}

func TestCategoriasExcluidas(t *testing.T) {
	servidor := servidorPrueba(t)
	defer servidor.Close()

	proveedor := Nuevo("d1", servidor.URL, "", "Donaciones, Extraordinarios", scraping.NuevoClienteHTTP("prueba", time.Millisecond))
	obtenidos := skus(t, proveedor)
	if len(obtenidos) != 2 || obtenidos[0] != "2" || obtenidos[1] != "4" {
		t.Fatalf("se esperaban solo el arroz y la leche, se obtuvo %v", obtenidos)
	}
}

func TestVariasCategoriasRaiz(t *testing.T) {
	servidor := servidorPrueba(t)
	defer servidor.Close()

	proveedor := Nuevo("d1", servidor.URL, "Despensa,Lácteos y huevos", "", scraping.NuevoClienteHTTP("prueba", time.Millisecond))
	if obtenidos := skus(t, proveedor); len(obtenidos) != 2 {
		t.Fatalf("se esperaban 2 productos de las categorías permitidas, se obtuvo %v", obtenidos)
	}
}

func TestSinFiltros(t *testing.T) {
	servidor := servidorPrueba(t)
	defer servidor.Close()

	proveedor := Nuevo("d1", servidor.URL, "", "", scraping.NuevoClienteHTTP("prueba", time.Millisecond))
	if obtenidos := skus(t, proveedor); len(obtenidos) != 4 {
		t.Fatalf("sin filtros deben pasar los 4 productos, se obtuvo %v", obtenidos)
	}
}

func TestDatosConvertidos(t *testing.T) {
	servidor := servidorPrueba(t)
	defer servidor.Close()

	proveedor := Nuevo("d1", servidor.URL, "Despensa", "", scraping.NuevoClienteHTTP("prueba", time.Millisecond))
	productos, err := proveedor.Buscar(context.Background(), "arroz", 10)
	if err != nil || len(productos) != 1 {
		t.Fatalf("se esperaba 1 producto: %v %v", productos, err)
	}
	arroz := productos[0]
	if arroz.EAN != "7702511000014" || arroz.Precio != 1990 || !arroz.Disponible || arroz.Categoria != "Despensa/Granos" {
		t.Fatalf("conversión inesperada: %+v", arroz)
	}
}
