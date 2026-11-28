import { useState } from 'react'
import { Link } from 'react-router'
import { useComparacionLista, useGuardarItem, useLista, useListas } from '../../api/cuenta'
import type { ItemLista } from '../../api/tipos'
import { useSesion } from '../../auth/useSesion'
import { mensajeDeError } from '../../lib/errores'
import { pesos, tituloProducto } from '../../lib/formato'
import { CANTIDAD_MAXIMA, CANTIDAD_MINIMA, esCantidadValida } from '../../lib/validacion'
import Selector from '../Selector'

const MAXIMO_ITEMS_VISIBLES = 6

function Encabezado({ nombre }: { nombre?: string }) {
  return (
    <h2 className="text-xl font-bold">
      Mi lista{nombre ? <span className="font-semibold text-tinta-suave"> · {nombre}</span> : null}
    </h2>
  )
}

function FilaResumen({ listaId, item }: { listaId: number; item: ItemLista }) {
  const guardar = useGuardarItem()
  const nombre = tituloProducto(item.nombre)

  function cambiar(cantidad: number) {
    if (!esCantidadValida(cantidad)) return
    guardar.mutate({ listaId, productoId: item.id, cantidad })
  }

  return (
    <li className="flex items-center gap-3 border-t border-borde py-3 first:border-t-0">
      <div className="min-w-0 flex-1">
        <p className="truncate font-semibold" title={nombre}>
          {nombre}
        </p>
        <p className="text-sm text-tinta-suave">
          {item.tienda_nombre} · {pesos(item.precio)}
        </p>
      </div>
      <div className="flex items-center gap-1.5" role="group" aria-label={`Cantidad de ${nombre}`}>
        <button
          type="button"
          className="boton-mini"
          aria-label={`Restar uno de ${nombre}`}
          disabled={guardar.isPending || item.cantidad <= CANTIDAD_MINIMA}
          onClick={() => cambiar(item.cantidad - 1)}
        >
          −
        </button>
        <span className="w-7 text-center text-lg font-bold tabular-nums" aria-live="polite">
          {item.cantidad}
        </span>
        <button
          type="button"
          className="boton-mini"
          aria-label={`Sumar uno de ${nombre}`}
          disabled={guardar.isPending || item.cantidad >= CANTIDAD_MAXIMA}
          onClick={() => cambiar(item.cantidad + 1)}
        >
          +
        </button>
      </div>
    </li>
  )
}

function ContenidoLista({ listaId }: { listaId: number }) {
  const detalle = useLista(listaId)
  const items = detalle.data?.datos.items ?? []
  const comparacion = useComparacionLista(listaId, items.length > 0)
  const datos = comparacion.data?.datos
  const visibles = items.slice(0, MAXIMO_ITEMS_VISIBLES)
  const ocultos = items.length - visibles.length

  if (detalle.isPending) {
    return (
      <p className="mt-4 text-tinta-suave" role="status">
        Cargando tu lista…
      </p>
    )
  }
  if (detalle.isError) {
    return <p className="mt-4 font-semibold text-alerta">{mensajeDeError(detalle.error, 'No pudimos abrir la lista.')}</p>
  }
  if (items.length === 0) {
    return (
      <p className="mt-4 text-tinta-suave">
        Tu lista está vacía. Usa «Agregar a lista» en un producto y aparecerá aquí.
      </p>
    )
  }

  const dividida = datos?.compra_dividida
  const usarDividida = dividida && dividida.detalle.length > 0 && dividida.total > 0
  const totalMejor = usarDividida ? dividida.total : datos?.mejor_tienda?.total
  const ahorro = usarDividida ? dividida.ahorro_frente_mejor_tienda + (datos?.ahorro_maximo ?? 0) : datos?.ahorro_maximo

  return (
    <>
      <ul className="mt-3">
        {visibles.map((item) => (
          <FilaResumen key={item.id} listaId={listaId} item={item} />
        ))}
      </ul>
      {ocultos > 0 && (
        <p className="text-sm text-tinta-suave">
          y {ocultos} {ocultos === 1 ? 'producto más' : 'productos más'}
        </p>
      )}

      {totalMejor !== undefined && (
        <div className="tarjeta-destacada mt-4 px-5 py-5 sm:px-5">
          <p className="text-sm font-semibold text-sobre-destacado-suave">
            Mejor opción ·{' '}
            {usarDividida ? 'Cada producto donde sale más barato' : `Todo en ${datos?.mejor_tienda?.nombre ?? ''}`}
          </p>
          <p className="mt-1 text-3xl font-bold tabular-nums">{pesos(totalMejor)}</p>
          {ahorro !== undefined && ahorro > 0 && <p className="pildora-ahorro mt-3">Ahorras {pesos(ahorro)}</p>}
        </div>
      )}
      {comparacion.isPending && (
        <p className="mt-4 text-sm text-tinta-suave" role="status">
          Calculando la mejor opción…
        </p>
      )}

      <Link to={`/listas/${listaId}`} className="boton-marcador mt-4 w-full">
        Ver dónde comprar mi lista
      </Link>
    </>
  )
}

export default function PanelMiLista() {
  const { estado } = useSesion()
  const listas = useListas()
  const [seleccion, setSeleccion] = useState('')
  const existentes = listas.data?.datos ?? []

  if (estado === 'cargando') return null

  if (estado !== 'autenticado') {
    return (
      <div className="tarjeta px-6 py-6">
        <Encabezado />
        <p className="mt-2 text-tinta-suave">
          Entra a tu cuenta para armar tu lista de mercado y ver en qué supermercado te sale más barata.
        </p>
        <Link to="/ingresar" className="boton-marcador mt-4 w-full">
          Entrar a mi cuenta
        </Link>
      </div>
    )
  }

  const elegida = existentes.find((lista) => String(lista.id) === seleccion) ?? existentes[0]

  return (
    <div className="tarjeta px-6 py-6">
      <Encabezado nombre={elegida?.nombre} />
      {existentes.length > 1 && elegida && (
        <div className="mt-3">
          <Selector
            id="lista-lateral"
            etiqueta="Cambiar de lista"
            valor={String(elegida.id)}
            opciones={existentes.map((lista) => ({ valor: String(lista.id), texto: lista.nombre }))}
            alCambiar={setSeleccion}
          />
        </div>
      )}
      {listas.isPending && (
        <p className="mt-4 text-tinta-suave" role="status">
          Cargando tus listas…
        </p>
      )}
      {listas.isSuccess && !elegida && (
        <>
          <p className="mt-2 text-tinta-suave">Aún no tienes listas. Crea una para empezar a sumar productos.</p>
          <Link to="/listas" className="boton-marcador mt-4 w-full">
            Crear mi lista
          </Link>
        </>
      )}
      {elegida && <ContenidoLista key={elegida.id} listaId={elegida.id} />}
    </div>
  )
}
