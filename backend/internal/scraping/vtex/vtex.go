package vtex

import (
	"context"
	"fmt"
	"math"
	"net/url"
	"strings"

	"github.com/Andrez25/ahorraya/internal/medidas"
	"github.com/Andrez25/ahorraya/internal/scraping"
)

const (
	tamanoPagina  = 50
	maximoResults = 2500
)

type Proveedor struct {
	codigo    string
	urlBase   string
	raices    []string
	excluidas []string
	cliente   *scraping.ClienteHTTP
}

func Nuevo(codigo, urlBase, categoriasRaiz, categoriasExcluidas string, cliente *scraping.ClienteHTTP) *Proveedor {
	return &Proveedor{
		codigo:    codigo,
		urlBase:   strings.TrimRight(urlBase, "/"),
		raices:    prefijosCategoria(categoriasRaiz),
		excluidas: prefijosCategoria(categoriasExcluidas),
		cliente:   cliente,
	}
}

func (p *Proveedor) Codigo() string {
	return p.codigo
}

func (p *Proveedor) Buscar(ctx context.Context, termino string, limite int) ([]scraping.ProductoExtraido, error) {
	limite = min(limite, maximoResults)
	resultado := make([]scraping.ProductoExtraido, 0, limite)

	for desde := 0; desde < limite; desde += tamanoPagina {
		hasta := min(desde+tamanoPagina, limite) - 1

		var pagina []productoVTEX
		if err := p.cliente.ObtenerJSON(ctx, p.construirDireccion(termino, desde, hasta), &pagina); err != nil {
			return resultado, fmt.Errorf("búsqueda %q en %s: %w", termino, p.codigo, err)
		}

		for _, producto := range pagina {
			if p.perteneceACategoria(producto.Categories) {
				resultado = append(resultado, producto.convertir(p.urlBase)...)
			}
		}

		if len(pagina) < hasta-desde+1 {
			break
		}
	}

	return resultado, nil
}

func (p *Proveedor) perteneceACategoria(categorias []string) bool {
	normalizadas := make([]string, 0, len(categorias))
	for _, categoria := range categorias {
		normalizada := strings.ToLower(categoria)
		for _, excluida := range p.excluidas {
			if strings.HasPrefix(normalizada, excluida) {
				return false
			}
		}
		normalizadas = append(normalizadas, normalizada)
	}

	if len(p.raices) == 0 {
		return true
	}
	for _, categoria := range normalizadas {
		for _, raiz := range p.raices {
			if strings.HasPrefix(categoria, raiz) {
				return true
			}
		}
	}
	return false
}

func prefijosCategoria(lista string) []string {
	prefijos := make([]string, 0)
	for _, parte := range strings.Split(lista, ",") {
		limpia := strings.Trim(strings.TrimSpace(parte), "/")
		if limpia != "" {
			prefijos = append(prefijos, "/"+strings.ToLower(limpia)+"/")
		}
	}
	return prefijos
}

func (p *Proveedor) construirDireccion(termino string, desde, hasta int) string {
	return fmt.Sprintf("%s/api/catalog_system/pub/products/search?ft=%s&_from=%d&_to=%d",
		p.urlBase, url.PathEscape(termino), desde, hasta)
}

type productoVTEX struct {
	ProductName string     `json:"productName"`
	Brand       string     `json:"brand"`
	LinkText    string     `json:"linkText"`
	Link        string     `json:"link"`
	Categories  []string   `json:"categories"`
	Items       []itemVTEX `json:"items"`
}

type itemVTEX struct {
	ItemID       string         `json:"itemId"`
	NameComplete string         `json:"nameComplete"`
	EAN          string         `json:"ean"`
	Images       []imagenVTEX   `json:"images"`
	Sellers      []vendedorVTEX `json:"sellers"`
}

type imagenVTEX struct {
	ImageURL string `json:"imageUrl"`
}

type vendedorVTEX struct {
	SellerDefault   bool       `json:"sellerDefault"`
	CommertialOffer ofertaVTEX `json:"commertialOffer"`
}

type ofertaVTEX struct {
	Price       float64 `json:"Price"`
	ListPrice   float64 `json:"ListPrice"`
	IsAvailable bool    `json:"IsAvailable"`
}

func (p productoVTEX) convertir(urlBase string) []scraping.ProductoExtraido {
	extraidos := make([]scraping.ProductoExtraido, 0, len(p.Items))
	enlace := p.enlace(urlBase)

	for _, item := range p.Items {
		vendedor, existe := item.vendedorPrincipal()
		if !existe || vendedor.CommertialOffer.Price <= 0 || item.ItemID == "" {
			continue
		}
		extraidos = append(extraidos, p.convertirItem(item, vendedor, enlace))
	}

	return extraidos
}

func (p productoVTEX) enlace(urlBase string) string {
	if p.Link == "" && p.LinkText != "" {
		return urlBase + "/" + p.LinkText + "/p"
	}
	return p.Link
}

func (p productoVTEX) convertirItem(item itemVTEX, vendedor vendedorVTEX, enlace string) scraping.ProductoExtraido {
	nombre := strings.TrimSpace(item.NameComplete)
	if nombre == "" {
		nombre = strings.TrimSpace(p.ProductName)
	}

	extraido := scraping.ProductoExtraido{
		SkuExterno:  item.ItemID,
		EAN:         strings.TrimSpace(item.EAN),
		Nombre:      nombre,
		Marca:       strings.TrimSpace(p.Brand),
		Categoria:   categoriaPrincipal(p.Categories),
		URL:         enlace,
		Precio:      aPesos(vendedor.CommertialOffer.Price),
		PrecioLista: aPesos(vendedor.CommertialOffer.ListPrice),
		Disponible:  vendedor.CommertialOffer.IsAvailable,
	}
	if len(item.Images) > 0 {
		extraido.ImagenURL = item.Images[0].ImageURL
	}
	if medida, encontrada := medidas.Extraer(nombre); encontrada {
		extraido.Cantidad = medida.Cantidad
		extraido.Unidad = medida.Unidad
	}
	return extraido
}

func (i itemVTEX) vendedorPrincipal() (vendedorVTEX, bool) {
	for _, vendedor := range i.Sellers {
		if vendedor.SellerDefault {
			return vendedor, true
		}
	}
	if len(i.Sellers) > 0 {
		return i.Sellers[0], true
	}
	return vendedorVTEX{}, false
}

func categoriaPrincipal(categorias []string) string {
	if len(categorias) == 0 {
		return ""
	}
	return strings.Trim(categorias[0], "/")
}

func aPesos(valor float64) int64 {
	return int64(math.Round(valor))
}
