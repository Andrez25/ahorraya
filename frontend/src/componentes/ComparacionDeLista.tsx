import type { ComparacionLista } from '../api/tipos'
import { pesos } from '../lib/formato'

interface Props {
  comparacion: ComparacionLista
}

export default function ComparacionDeLista({ comparacion }: Props) {
  const { mejor_tienda: mejor, tiendas, compra_dividida: dividida, ahorro_maximo: ahorro } = comparacion
  const hayDetalle = dividida.detalle.length > 0

  return (
    <div className="mt-10">
      <h2 className="text-2xl font-bold sm:text-3xl">¿Dónde comprar esta lista?</h2>

      {mejor ? (
        <div className="tarjeta-destacada mt-5">
          <p className="text-sm font-semibold uppercase tracking-wider text-sobre-destacado-suave">Te recomendamos comprar todo en</p>
          <p className="mt-1 text-3xl font-bold sm:text-4xl">
            {mejor.nombre} · <span className="tabular-nums">{pesos(mejor.total)}</span>
          </p>
          {ahorro > 0 && <p className="pildora-ahorro mt-4 text-lg">Ahorras hasta {pesos(ahorro)} frente a la más cara</p>}
        </div>
      ) : (
        <p className="mt-4 text-lg">
          Ninguna tienda tiene todos los productos de tu lista. Mira abajo qué le falta a cada una.
        </p>
      )}

      <ul className="mt-6 lista-tarjetas">
        {tiendas.map((tienda) => (
          <li
            key={tienda.codigo}
            className={`flex items-center justify-between gap-3 tarjeta-fila ${mejor?.codigo === tienda.codigo ? 'border-ahorro' : ''}`}
          >
            <div className="min-w-0">
              <p className="text-lg font-semibold">{tienda.nombre}</p>
              <p className="text-sm text-tinta-suave">
                {tienda.completa
                  ? 'Tiene todos los productos'
                  : `No tiene ${tienda.faltantes.length} ${tienda.faltantes.length === 1 ? 'producto' : 'productos'}: ${tienda.faltantes.join(', ')}`}
              </p>
            </div>
            <p className="shrink-0 text-xl font-bold tabular-nums">{pesos(tienda.total)}</p>
          </li>
        ))}
      </ul>

      {hayDetalle && (
        <div className="mt-10">
          <h3 className="text-xl font-bold">Comprando cada producto donde sale más barato</h3>
          <p className="mt-2 text-lg font-semibold tabular-nums">Total: {pesos(dividida.total)}</p>
          {dividida.ahorro_frente_mejor_tienda > 0 && mejor && (
            <p className="mt-1 font-semibold text-ahorro">
              Ahorras {pesos(dividida.ahorro_frente_mejor_tienda)} más que comprando todo en {mejor.nombre}.
            </p>
          )}

          <ul className="mt-4 lista-tarjetas">
            {dividida.detalle.map((item) => (
              <li key={item.producto_id} className="flex items-center justify-between gap-3 tarjeta-fila">
                <div className="min-w-0">
                  <p className="font-semibold">{item.nombre}</p>
                  <p className="text-sm text-tinta-suave">
                    {item.cantidad} × {pesos(item.precio_unitario)} en {item.tienda_nombre}
                  </p>
                </div>
                <p className="shrink-0 text-lg font-semibold tabular-nums">{pesos(item.subtotal)}</p>
              </li>
            ))}
          </ul>

          {dividida.sin_precio.length > 0 && (
            <p className="mt-3 text-sm text-tinta-suave">Sin precio disponible: {dividida.sin_precio.join(', ')}.</p>
          )}
        </div>
      )}
    </div>
  )
}
