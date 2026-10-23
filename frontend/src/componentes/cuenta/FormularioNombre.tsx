import { useState } from 'react'
import type { FormEvent } from 'react'
import { useActualizarNombre } from '../../api/cuenta'
import { useSesion } from '../../auth/useSesion'
import { mensajeDeError } from '../../lib/errores'
import { LONGITUD_MAXIMA_NOMBRE, normalizarEspacios, validarNombre } from '../../lib/validacion'
import AvisoError from '../AvisoError'
import AvisoExito from '../AvisoExito'
import Campo from '../Campo'

interface Props {
  nombreInicial: string
}

export default function FormularioNombre({ nombreInicial }: Props) {
  const { actualizarUsuario } = useSesion()
  const actualizar = useActualizarNombre()
  const [nombre, setNombre] = useState(nombreInicial)
  const [errorNombre, setErrorNombre] = useState<string | null>(null)

  function guardar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    actualizar.reset()

    const problema = validarNombre(nombre)
    setErrorNombre(problema)
    if (problema) return

    actualizar.mutate(normalizarEspacios(nombre), {
      onSuccess: (perfil) => {
        actualizarUsuario(perfil)
        setNombre(perfil.nombre)
      },
    })
  }

  return (
    <form onSubmit={guardar} noValidate className="mt-10 flex flex-col gap-5">
      <h2 className="text-2xl font-semibold">Tu nombre</h2>
      <Campo
        id="nombre"
        etiqueta="Nombre"
        valor={nombre}
        alCambiar={setNombre}
        autocompletar="name"
        error={errorNombre}
        maxLength={LONGITUD_MAXIMA_NOMBRE}
      />
      {actualizar.isError && (
        <AvisoError
          titulo="No pudimos guardar tu nombre"
          mensaje={mensajeDeError(actualizar.error, 'No pudimos guardar tu nombre.')}
        />
      )}
      {actualizar.isSuccess && <AvisoExito mensaje="Nombre actualizado." />}
      <button type="submit" disabled={actualizar.isPending} className="self-start boton">
        {actualizar.isPending ? 'Guardando…' : 'Guardar nombre'}
      </button>
    </form>
  )
}
