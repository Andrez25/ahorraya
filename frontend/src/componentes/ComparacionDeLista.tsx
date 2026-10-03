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
      <h2 className="text-2xl font-bold">¿Dónde comprar esta lista?</h2>

      {mejor ? (
        <div className="mt-4">
          <p className="text-tinta-suave">Comprando todo en una sola tienda, la más barata es</p>
          <p className="mt-1 inline-block bg-marcador px-3 py-1 text-3xl font-extrabold tabular-nums text-tinta">
            {mejor.nombre}: {pesos(mejor.total)}
          </p>
          {ahorro > 0 && <p className="mt-2 font-bold text-ahorro">Ahorras hasta {pesos(ahorro)} frente a la más cara.</p>}
        </div>
      ) : (
        <p className="mt-4 text-lg">
          Ninguna tienda tiene todos los productos de tu lista. Mira abajo qué le falta a cada una.
        </p>
      )}

      <ul className="mt-6 border-t border-dashed border-borde">
        {tiendas.map((tienda) => (
          <li key={tienda.codigo} className="flex items-end gap-3 border-b border-dashed border-borde py-3">
            <div className="min-w-0">
              <p className="font-semibold">{tienda.nombre}</p>
              <p className="text-sm text-tinta-suave">
                {tienda.completa
                  ? 'Tiene todos los productos'
                  : `No tiene ${tienda.faltantes.length} ${tienda.faltantes.length === 1 ? 'producto' : 'productos'}: ${tienda.faltantes.join(', ')}`}
              </p>
            </div>
            <span aria-hidden="true" className="mb-2 min-w-6 flex-1 border-b-2 border-dotted border-tinta-suave/40" />
            <p className="shrink-0 text-xl font-extrabold tabular-nums">{pesos(tienda.total)}</p>
          </li>
        ))}
      </ul>

      {hayDetalle && (
        <div className="mt-10">
          <h3 className="text-xl font-bold">Comprando cada producto donde sale más barato</h3>
          <p className="mt-2 text-lg font-extrabold tabular-nums">Total: {pesos(dividida.total)}</p>
          {dividida.ahorro_frente_mejor_tienda > 0 && mejor && (
            <p className="mt-1 font-bold text-ahorro">
              Ahorras {pesos(dividida.ahorro_frente_mejor_tienda)} más que comprando todo en {mejor.nombre}.
            </p>
          )}

          <ul className="mt-4 border-t border-dashed border-borde">
            {dividida.detalle.map((item) => (
              <li key={item.producto_id} className="flex items-end gap-3 border-b border-dashed border-borde py-3">
                <div className="min-w-0">
                  <p className="font-semibold">{item.nombre}</p>
                  <p className="text-sm text-tinta-suave">
                    {item.cantidad} × {pesos(item.precio_unitario)} en {item.tienda_nombre}
                  </p>
                </div>
                <span aria-hidden="true" className="mb-2 min-w-6 flex-1 border-b-2 border-dotted border-tinta-suave/40" />
                <p className="shrink-0 text-lg font-bold tabular-nums">{pesos(item.subtotal)}</p>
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
