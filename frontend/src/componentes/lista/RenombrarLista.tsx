import { useState } from 'react'
import type { FormEvent } from 'react'
import { useRenombrarLista } from '../../api/cuenta'
import { mensajeDeError } from '../../lib/errores'
import { LONGITUD_MAXIMA_NOMBRE_LISTA, normalizarEspacios, validarNombreLista } from '../../lib/validacion'
import AvisoError from '../AvisoError'
import Campo from '../Campo'

interface Props {
  listaId: number
  nombreGuardado: string
}

export default function RenombrarLista({ listaId, nombreGuardado }: Props) {
  const renombrar = useRenombrarLista(listaId)
  const [nombreEditado, setNombreEditado] = useState<string | null>(null)
  const [errorNombre, setErrorNombre] = useState<string | null>(null)
  const nombre = nombreEditado ?? nombreGuardado

  function guardar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()

    const problema = validarNombreLista(nombre)
    setErrorNombre(problema)
    if (problema) return

    renombrar.mutate(normalizarEspacios(nombre), { onSuccess: () => setNombreEditado(null) })
  }

  return (
    <>
      <form
        onSubmit={guardar}
        noValidate
        className="mt-14 flex max-w-xl flex-col gap-3 border-t border-borde pt-8 sm:flex-row sm:items-end"
      >
        <div className="flex-1">
          <Campo
            id="nombre-lista"
            etiqueta="Nombre de la lista"
            valor={nombre}
            alCambiar={setNombreEditado}
            error={errorNombre}
            maxLength={LONGITUD_MAXIMA_NOMBRE_LISTA}
          />
        </div>
        <button type="submit" disabled={renombrar.isPending} className="boton-secundario">
          {renombrar.isPending ? 'Guardando…' : 'Cambiar nombre'}
        </button>
      </form>
      {renombrar.isError && (
        <div className="mt-3 max-w-xl">
          <AvisoError titulo="No pudimos cambiar el nombre" mensaje={mensajeDeError(renombrar.error, 'Inténtalo de nuevo.')} />
        </div>
      )}
    </>
  )
}
