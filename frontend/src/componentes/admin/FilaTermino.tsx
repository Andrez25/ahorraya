import { useState } from 'react'
import { useCambiarEstadoTermino, useEliminarTermino } from '../../api/admin'
import type { TerminoBusqueda } from '../../api/tipos'
import { mensajeDeError } from '../../lib/errores'

interface Props {
  termino: TerminoBusqueda
}

export default function FilaTermino({ termino }: Props) {
  const cambiar = useCambiarEstadoTermino()
  const eliminar = useEliminarTermino()
  const [confirmando, setConfirmando] = useState(false)
  const estaOcupado = cambiar.isPending || eliminar.isPending

  return (
    <li className="tarjeta-fila">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className={`text-lg font-semibold ${termino.activo ? '' : 'text-tinta-suave line-through'}`}>{termino.termino}</p>

        <div className="flex flex-wrap items-center gap-4">
          <label className="flex items-center gap-2 text-sm font-semibold">
            <input
              type="checkbox"
              checked={termino.activo}
              disabled={estaOcupado}
              onChange={(evento) => cambiar.mutate({ id: termino.id, activo: evento.target.checked })}
              className="h-5 w-5 accent-tinta"
            />
            Activo
          </label>

          {confirmando ? (
            <span className="flex items-center gap-3" role="alert">
              <span className="text-sm font-semibold text-alerta">¿Eliminar?</span>
              <button
                type="button"
                disabled={estaOcupado}
                onClick={() => eliminar.mutate(termino.id)}
                className="text-sm boton-peligro-lleno"
              >
                Sí
              </button>
              <button type="button" onClick={() => setConfirmando(false)} className="text-sm underline underline-offset-2">
                No
              </button>
            </span>
          ) : (
            <button
              type="button"
              disabled={estaOcupado}
              onClick={() => setConfirmando(true)}
              className="text-sm underline underline-offset-2 hover:text-alerta"
            >
              Eliminar
            </button>
          )}
        </div>
      </div>
      {(cambiar.isError || eliminar.isError) && (
        <p className="mt-1 text-sm font-semibold text-alerta" role="alert">
          {mensajeDeError(cambiar.error ?? eliminar.error, 'No pudimos actualizar el término.')}
        </p>
      )}
    </li>
  )
}
