import { Link } from 'react-router'
import type { GrupoComparado as Grupo } from '../api/tipos'
import { pesos, rutaHistorial, textoMedida, tituloProducto } from '../lib/formato'
import AccionesProducto from './AccionesProducto'

interface Props {
  grupo: Grupo
}

export default function GrupoComparado({ grupo }: Props) {
  const nombre = tituloProducto(grupo.nombre)
  const masBarata = grupo.ofertas[0]
  const porcentaje = grupo.precio_maximo > 0 ? Math.round((grupo.ahorro * 100) / grupo.precio_maximo) : 0
  const primera = grupo.ofertas[0]
  const medida = primera?.unidad_medida && primera.cantidad ? textoMedida(primera.cantidad, primera.unidad_medida) : null

  return (
    <li className="border-b border-dashed border-borde py-6">
      <h2 className="text-xl font-bold leading-snug">{nombre}</h2>
      {medida && <p className="mt-1 text-sm text-tinta-suave">{medida}</p>}

      <ul className="mt-4">
        {grupo.ofertas.map((oferta, indice) => (
          <li key={oferta.producto_id} className="flex items-end gap-3 py-2">
            <div className="min-w-0">
              <a
                href={oferta.url}
                target="_blank"
                rel="noopener noreferrer"
                className="font-semibold hover:underline"
              >
                {oferta.tienda_nombre}
              </a>
              <p className="text-sm text-tinta-suave">
                {!oferta.disponible ? 'Agotado · ' : ''}
                <Link
                  to={rutaHistorial(oferta.producto_id, nombre, oferta.tienda_nombre)}
                  className="underline underline-offset-2 hover:text-tinta"
                >
                  Ver historial
                </Link>
              </p>
              <AccionesProducto productoId={oferta.producto_id} precio={oferta.precio} />
            </div>

            <span
              aria-hidden="true"
              className="mb-2 min-w-6 flex-1 border-b-2 border-dotted border-tinta-suave/40"
            />

            <p
              className={`shrink-0 text-2xl font-extrabold tabular-nums ${indice === 0 && grupo.ahorro > 0 ? 'bg-marcador px-3 py-1' : ''}`}
            >
              {pesos(oferta.precio)}
            </p>
          </li>
        ))}
      </ul>

      {grupo.ahorro > 0 && masBarata && (
        <p className="mt-3 font-bold text-ahorro">
          Compra en {masBarata.tienda_nombre} y ahorras {pesos(grupo.ahorro)} ({porcentaje} % menos)
        </p>
      )}
      {grupo.ahorro === 0 && <p className="mt-3 text-tinta-suave">Cuesta lo mismo en todas las tiendas.</p>}
    </li>
  )
}
