import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link } from 'react-router'
import { useGuardarAlerta } from '../api/cuenta'
import { leerPrecioObjetivo } from '../lib/alertas'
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
  const [errorPrecio, setErrorPrecio] = useState<string | null>(null)

  function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    guardar.reset()

    const leido = leerPrecioObjetivo(objetivo, precio)
    setErrorPrecio(leido.error)
    if (leido.error) return

    guardar.mutate({ productoId, precioObjetivo: leido.precio })
  }

  const error = errorPrecio ?? (guardar.isError ? mensajeDeError(guardar.error, 'No pudimos crear la alerta.') : null)

  return (
    <form onSubmit={enviar} noValidate className="mt-3 rounded-[20px] bg-papel p-3">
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
            className="w-48 campo campo-chico"
          />
        </div>
        <button
          type="submit"
          disabled={guardar.isPending}
          className="boton boton-sm"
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
      {guardar.isSuccess && (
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
