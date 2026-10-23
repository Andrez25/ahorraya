import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link } from 'react-router'
import { useCrearLista, useGuardarItem, useListas } from '../api/cuenta'
import type { Lista } from '../api/tipos'
import { mensajeDeError } from '../lib/errores'
import {
  CANTIDAD_MAXIMA,
  CANTIDAD_MINIMA,
  LONGITUD_MAXIMA_NOMBRE_LISTA,
  esCantidadValida,
  normalizarEspacios,
  validarNombreLista,
} from '../lib/validacion'
import Selector from './Selector'

interface Props {
  productoId: number
  alCerrar: () => void
}

interface Aviso {
  listaId: number
  nombre: string
}

const OPCION_LISTA_NUEVA = 'nueva'

function validarFormulario(cantidad: number, esNueva: boolean, nombreNueva: string): string | null {
  if (!esCantidadValida(cantidad)) return `La cantidad debe ser un número entre ${CANTIDAD_MINIMA} y ${CANTIDAD_MAXIMA}.`
  if (esNueva) return validarNombreLista(nombreNueva)
  return null
}

function opcionesDeListas(listas: Lista[]) {
  return [
    ...listas.map((lista) => ({ valor: String(lista.id), texto: lista.nombre })),
    { valor: OPCION_LISTA_NUEVA, texto: 'Lista nueva…' },
  ]
}

export default function PanelAgregarALista({ productoId, alCerrar }: Props) {
  const listas = useListas()
  const crear = useCrearLista()
  const guardar = useGuardarItem()

  const existentes = listas.data?.datos ?? []
  const [seleccion, setSeleccion] = useState('')
  const [nombreNueva, setNombreNueva] = useState('')
  const [cantidad, setCantidad] = useState(String(CANTIDAD_MINIMA))
  const [error, setError] = useState<string | null>(null)
  const [aviso, setAviso] = useState<Aviso | null>(null)

  const elegida = seleccion || (existentes[0] ? String(existentes[0].id) : OPCION_LISTA_NUEVA)
  const esNueva = elegida === OPCION_LISTA_NUEVA
  const estaOcupado = crear.isPending || guardar.isPending

  async function obtenerListaDestino(): Promise<Aviso> {
    if (!esNueva) {
      const listaId = Number(elegida)
      return { listaId, nombre: existentes.find((lista) => lista.id === listaId)?.nombre ?? '' }
    }

    const nueva = await crear.mutateAsync(normalizarEspacios(nombreNueva))
    setSeleccion(String(nueva.id))
    setNombreNueva('')
    return { listaId: nueva.id, nombre: nueva.nombre }
  }

  async function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    setError(null)
    setAviso(null)

    const unidades = Number(cantidad)
    const problema = validarFormulario(unidades, esNueva, nombreNueva)
    if (problema) {
      setError(problema)
      return
    }

    try {
      const destino = await obtenerListaDestino()
      await guardar.mutateAsync({ listaId: destino.listaId, productoId, cantidad: unidades })
      setAviso(destino)
    } catch (falla) {
      setError(mensajeDeError(falla, 'No pudimos agregar el producto a la lista.'))
    }
  }

  return (
    <form onSubmit={enviar} noValidate className="mt-3 rounded-[20px] bg-papel p-3">
      <div className="flex flex-wrap items-end gap-3">
        <Selector
          id={`lista-${productoId}`}
          etiqueta="Lista"
          valor={elegida}
          opciones={opcionesDeListas(existentes)}
          alCambiar={setSeleccion}
        />

        {esNueva && (
          <div>
            <label htmlFor={`nombre-lista-${productoId}`} className="mb-1 block text-sm font-semibold">
              Nombre de la lista
            </label>
            <input
              id={`nombre-lista-${productoId}`}
              value={nombreNueva}
              onChange={(evento) => setNombreNueva(evento.target.value)}
              maxLength={LONGITUD_MAXIMA_NOMBRE_LISTA}
              className="campo campo-chico"
            />
          </div>
        )}

        <div>
          <label htmlFor={`cantidad-${productoId}`} className="mb-1 block text-sm font-semibold">
            Cantidad
          </label>
          <input
            id={`cantidad-${productoId}`}
            type="number"
            min={CANTIDAD_MINIMA}
            max={CANTIDAD_MAXIMA}
            value={cantidad}
            onChange={(evento) => setCantidad(evento.target.value)}
            className="w-20 campo campo-chico"
          />
        </div>

        <button type="submit" disabled={estaOcupado || listas.isPending} className="boton boton-sm">
          {estaOcupado ? 'Agregando…' : 'Agregar'}
        </button>
        <button type="button" onClick={alCerrar} className="px-2 py-1.5 underline underline-offset-2">
          Cerrar
        </button>
      </div>

      {error && (
        <p className="mt-2 text-sm font-semibold text-alerta" role="alert">
          {error}
        </p>
      )}
      {aviso && (
        <p className="mt-2 text-sm font-semibold text-ahorro" role="status">
          Agregado a «{aviso.nombre}».{' '}
          <Link to={`/listas/${aviso.listaId}`} className="underline underline-offset-2">
            Ver la lista
          </Link>
        </p>
      )}
    </form>
  )
}
