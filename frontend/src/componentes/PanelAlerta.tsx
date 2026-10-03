import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link } from 'react-router'
import { useGuardarAlerta } from '../api/cuenta'
import { mensajeDeError } from '../lib/errores'
import { pesos } from '../lib/formato'

interface Props {
  productoId: number
  precio: number
  alCerrar: () => void
}

export default function PanelAlerta({ productoId, precio, alCerrar }: Props) {
  const guardar = useGuardarAlerta()
  const [objetivo, setObjetivo] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [listo, setListo] = useState(false)

  async function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    setError(null)
    setListo(false)

    const texto = objetivo.trim()
    let precioObjetivo: number | null = null
    if (texto !== '') {
      precioObjetivo = Number(texto)
      if (!Number.isInteger(precioObjetivo) || precioObjetivo < 1) {
        setError('Escribe el precio en pesos, solo con números.')
        return
      }
      if (precioObjetivo >= precio) {
        setError(`El precio que busques debe ser menor al actual (${pesos(precio)}).`)
        return
      }
    }

    try {
      await guardar.mutateAsync({ productoId, precioObjetivo })
      setListo(true)
    } catch (falla) {
      setError(mensajeDeError(falla, 'No pudimos crear la alerta.'))
    }
  }

  return (
    <form onSubmit={enviar} noValidate className="mt-3 border-2 border-dashed border-borde p-3">
      <div className="flex flex-wrap items-end gap-3">
        <div>
          <label htmlFor={`objetivo-${productoId}`} className="mb-1 block text-sm font-semibold">
            Avisarme cuando llegue a (opcional)
          </label>
          <input
            id={`objetivo-${productoId}`}
            inputMode="numeric"
            value={objetivo}
            onChange={(evento) => setObjetivo(evento.target.value)}
            placeholder={`Menos de ${pesos(precio)}`}
            className="w-48 border-2 border-tinta bg-transparent px-2 py-1"
          />
        </div>
        <button
          type="submit"
          disabled={guardar.isPending}
          className="bg-tinta px-4 py-1.5 font-bold text-papel hover:bg-tinta/90 disabled:opacity-60"
        >
          {guardar.isPending ? 'Guardando…' : 'Crear alerta'}
        </button>
        <button type="button" onClick={alCerrar} className="px-2 py-1.5 underline underline-offset-2">
          Cerrar
        </button>
      </div>
      <p className="mt-2 text-sm text-tinta-suave">
        Si lo dejas vacío, te avisamos cuando baje de precio. Recibirás un correo.
      </p>

      {error && (
        <p className="mt-2 text-sm font-semibold text-alerta" role="alert">
          {error}
        </p>
      )}
      {listo && (
        <p className="mt-2 text-sm font-semibold text-ahorro" role="status">
          Alerta activada.{' '}
          <Link to="/alertas" className="underline underline-offset-2">
            Ver mis alertas
          </Link>
        </p>
      )}
    </form>
  )
}
