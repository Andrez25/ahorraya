import { useState } from 'react'
import { useNavigate } from 'react-router'
import { useEliminarLista } from '../../api/cuenta'
import { mensajeDeError } from '../../lib/errores'
import AvisoError from '../AvisoError'

interface Props {
  listaId: number
}

export default function EliminarLista({ listaId }: Props) {
  const eliminar = useEliminarLista()
  const navegar = useNavigate()
  const [confirmando, setConfirmando] = useState(false)

  function borrar() {
    eliminar.mutate(listaId, {
      onSuccess: () => void navegar('/listas', { replace: true }),
      onError: () => setConfirmando(false),
    })
  }

  return (
    <div className="mt-8">
      {confirmando ? (
        <div className="flex flex-wrap items-center gap-3" role="alert">
          <p className="font-semibold text-alerta">¿Eliminar esta lista y todos sus productos?</p>
          <button type="button" onClick={borrar} disabled={eliminar.isPending} className="boton-peligro-lleno">
            {eliminar.isPending ? 'Eliminando…' : 'Sí, eliminar'}
          </button>
          <button type="button" onClick={() => setConfirmando(false)} className="underline underline-offset-2">
            Cancelar
          </button>
        </div>
      ) : (
        <button type="button" onClick={() => setConfirmando(true)} className="underline underline-offset-4 hover:text-alerta">
          Eliminar esta lista
        </button>
      )}
      {eliminar.isError && (
        <div className="mt-3 max-w-xl">
          <AvisoError titulo="No pudimos eliminar la lista" mensaje={mensajeDeError(eliminar.error, 'Inténtalo de nuevo.')} />
        </div>
      )}
    </div>
  )
}
