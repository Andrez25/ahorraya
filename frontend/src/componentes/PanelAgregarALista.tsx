import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link } from 'react-router'
import { useCrearLista, useGuardarItem, useListas } from '../api/cuenta'
import { mensajeDeError } from '../lib/errores'

interface Props {
  productoId: number
  alCerrar: () => void
}

interface Aviso {
  listaId: number
  nombre: string
}

export default function PanelAgregarALista({ productoId, alCerrar }: Props) {
  const listas = useListas()
  const crear = useCrearLista()
  const guardar = useGuardarItem()

  const existentes = listas.data?.datos ?? []
  const [seleccion, setSeleccion] = useState('')
  const [nombreNueva, setNombreNueva] = useState('')
  const [cantidad, setCantidad] = useState('1')
  const [error, setError] = useState<string | null>(null)
  const [aviso, setAviso] = useState<Aviso | null>(null)

  const elegida = seleccion || (existentes[0] ? String(existentes[0].id) : 'nueva')
  const esNueva = elegida === 'nueva'

  async function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    setError(null)
    setAviso(null)

    const unidades = Number(cantidad)
    if (!Number.isInteger(unidades) || unidades < 1 || unidades > 99) {
      setError('La cantidad debe ser un número entre 1 y 99.')
      return
    }

    const nombre = nombreNueva.trim().replace(/\s+/g, ' ')
    if (esNueva && (nombre.length < 1 || nombre.length > 100)) {
      setError('Escribe un nombre para la lista nueva (máximo 100 caracteres).')
      return
    }

    try {
      let listaId = Number(elegida)
      let nombreLista = existentes.find((lista) => lista.id === listaId)?.nombre ?? ''
      if (esNueva) {
        const nueva = await crear.mutateAsync(nombre)
        listaId = nueva.id
        nombreLista = nueva.nombre
        setSeleccion(String(nueva.id))
        setNombreNueva('')
      }
      await guardar.mutateAsync({ listaId, productoId, cantidad: unidades })
      setAviso({ listaId, nombre: nombreLista })
    } catch (falla) {
      setError(mensajeDeError(falla, 'No pudimos agregar el producto a la lista.'))
    }
  }

  const ocupado = crear.isPending || guardar.isPending

  return (
    <form onSubmit={enviar} noValidate className="mt-3 border-2 border-dashed border-borde p-3">
      <div className="flex flex-wrap items-end gap-3">
        <div>
          <label htmlFor={`lista-${productoId}`} className="mb-1 block text-sm font-semibold">
            Lista
          </label>
          <select
            id={`lista-${productoId}`}
            value={elegida}
            onChange={(evento) => setSeleccion(evento.target.value)}
            className="border-2 border-tinta bg-transparent px-2 py-1"
          >
            {existentes.map((lista) => (
              <option key={lista.id} value={lista.id}>
                {lista.nombre}
              </option>
            ))}
            <option value="nueva">Lista nueva…</option>
          </select>
        </div>

        {esNueva && (
          <div>
            <label htmlFor={`nombre-lista-${productoId}`} className="mb-1 block text-sm font-semibold">
              Nombre de la lista
            </label>
            <input
              id={`nombre-lista-${productoId}`}
              value={nombreNueva}
              onChange={(evento) => setNombreNueva(evento.target.value)}
              maxLength={100}
              className="border-2 border-tinta bg-transparent px-2 py-1"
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
            min={1}
            max={99}
            value={cantidad}
            onChange={(evento) => setCantidad(evento.target.value)}
            className="w-20 border-2 border-tinta bg-transparent px-2 py-1"
          />
        </div>

        <button
          type="submit"
          disabled={ocupado}
          className="bg-tinta px-4 py-1.5 font-bold text-papel hover:bg-tinta/90 disabled:opacity-60"
        >
          {ocupado ? 'Agregando…' : 'Agregar'}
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
