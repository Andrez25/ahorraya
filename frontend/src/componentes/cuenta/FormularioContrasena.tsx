import { useState } from 'react'
import type { FormEvent } from 'react'
import { useCambiarContrasena } from '../../api/cuenta'
import { useSesion } from '../../auth/useSesion'
import { mensajeDeError } from '../../lib/errores'
import {
  AYUDA_CONTRASENA,
  LONGITUD_MAXIMA_CONTRASENA,
  validarConfirmacion,
  validarContrasena,
} from '../../lib/validacion'
import AvisoError from '../AvisoError'
import AvisoExito from '../AvisoExito'
import Campo from '../Campo'

interface Errores {
  nueva: string | null
  confirmacion: string | null
  actual: string | null
}

const SIN_ERRORES: Errores = { nueva: null, confirmacion: null, actual: null }
const AVISO_CAMBIO = 'Contraseña actualizada. Por seguridad, cerramos tu sesión en los demás dispositivos.'

function validarCambio(actual: string, nueva: string, confirmacion: string): Errores {
  return {
    nueva: validarContrasena(nueva),
    confirmacion: validarConfirmacion(nueva, confirmacion),
    actual: actual.length === 0 ? 'Escribe tu contraseña actual.' : null,
  }
}

export default function FormularioContrasena() {
  const { aplicarSesion } = useSesion()
  const cambiar = useCambiarContrasena()
  const [actual, setActual] = useState('')
  const [nueva, setNueva] = useState('')
  const [confirmacion, setConfirmacion] = useState('')
  const [errores, setErrores] = useState<Errores>(SIN_ERRORES)

  function limpiarCampos() {
    setActual('')
    setNueva('')
    setConfirmacion('')
  }

  function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    cambiar.reset()

    const siguientes = validarCambio(actual, nueva, confirmacion)
    setErrores(siguientes)
    if (Object.values(siguientes).some((error) => error !== null)) return

    cambiar.mutate(
      { actual, nueva },
      {
        onSuccess: (sesion) => {
          aplicarSesion(sesion)
          limpiarCampos()
        },
      },
    )
  }

  const falla = errores.actual ?? (cambiar.isError ? mensajeDeError(cambiar.error, 'No pudimos cambiar tu contraseña.') : null)

  return (
    <form onSubmit={enviar} noValidate className="mt-12 flex flex-col gap-5">
      <h2 className="text-2xl font-semibold">Cambiar contraseña</h2>
      <Campo
        id="actual"
        etiqueta="Contraseña actual"
        tipo="password"
        valor={actual}
        alCambiar={setActual}
        autocompletar="current-password"
        maxLength={LONGITUD_MAXIMA_CONTRASENA}
      />
      <Campo
        id="nueva"
        etiqueta="Contraseña nueva"
        tipo="password"
        valor={nueva}
        alCambiar={setNueva}
        autocompletar="new-password"
        error={errores.nueva}
        ayuda={AYUDA_CONTRASENA}
        maxLength={LONGITUD_MAXIMA_CONTRASENA}
      />
      <Campo
        id="confirmacion"
        etiqueta="Repite la contraseña nueva"
        tipo="password"
        valor={confirmacion}
        alCambiar={setConfirmacion}
        autocompletar="new-password"
        error={errores.confirmacion}
        maxLength={LONGITUD_MAXIMA_CONTRASENA}
      />
      {falla && <AvisoError titulo="No pudimos cambiar tu contraseña" mensaje={falla} />}
      {cambiar.isSuccess && <AvisoExito mensaje={AVISO_CAMBIO} />}
      <button type="submit" disabled={cambiar.isPending} className="self-start boton">
        {cambiar.isPending ? 'Guardando…' : 'Cambiar contraseña'}
      </button>
    </form>
  )
}
