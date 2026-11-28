import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useSearchParams } from 'react-router'
import { useRestablecerContrasena } from '../api/autenticacion'
import AvisoError from '../componentes/AvisoError'
import Campo from '../componentes/Campo'
import PantallaFinal from '../componentes/PantallaFinal'
import { mensajeDeError } from '../lib/errores'
import {
  AYUDA_CONTRASENA,
  LONGITUD_MAXIMA_CONTRASENA,
  validarConfirmacion,
  validarContrasena,
} from '../lib/validacion'

export default function Restablecer() {
  const [parametros] = useSearchParams()
  const token = parametros.get('token') ?? ''
  const restablecer = useRestablecerContrasena()

  const [contrasena, setContrasena] = useState('')
  const [confirmacion, setConfirmacion] = useState('')
  const [errorContrasena, setErrorContrasena] = useState<string | null>(null)
  const [errorConfirmacion, setErrorConfirmacion] = useState<string | null>(null)

  function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    restablecer.reset()

    const problema = validarContrasena(contrasena)
    const diferente = validarConfirmacion(contrasena, confirmacion)
    setErrorContrasena(problema)
    setErrorConfirmacion(diferente)
    if (problema || diferente) return

    restablecer.mutate({ token, contrasena })
  }

  if (!token) {
    return (
      <PantallaFinal titulo="Enlace incompleto" destino="/recuperar" textoEnlace="Pedir un enlace nuevo" enlaceComoBoton>
        <p className="mt-4 text-lg text-tinta-suave">Este enlace no trae el código de recuperación. Pide uno nuevo.</p>
      </PantallaFinal>
    )
  }

  if (restablecer.isSuccess) {
    return (
      <PantallaFinal titulo="Contraseña actualizada" destino="/ingresar" textoEnlace="Ingresar" enlaceComoBoton>
        <p className="mt-4 text-lg" role="status">
          Ya puedes ingresar con tu contraseña nueva.
        </p>
      </PantallaFinal>
    )
  }

  return (
    <section className="tarjeta mx-auto mt-4 max-w-lg px-6 py-8 sm:px-10 sm:py-10">
      <h1 className="text-4xl font-bold tracking-tight">Crea tu contraseña nueva</h1>

      <form onSubmit={enviar} noValidate className="mt-8 flex flex-col gap-5">
        <Campo
          id="contrasena"
          etiqueta="Contraseña nueva"
          tipo="password"
          valor={contrasena}
          alCambiar={setContrasena}
          autocompletar="new-password"
          error={errorContrasena}
          ayuda={AYUDA_CONTRASENA}
          maxLength={LONGITUD_MAXIMA_CONTRASENA}
        />
        <Campo
          id="confirmacion"
          etiqueta="Repite la contraseña"
          tipo="password"
          valor={confirmacion}
          alCambiar={setConfirmacion}
          autocompletar="new-password"
          error={errorConfirmacion}
          maxLength={LONGITUD_MAXIMA_CONTRASENA}
        />

        {restablecer.isError && (
          <div>
            <AvisoError
              titulo="No pudimos cambiar la contraseña"
              mensaje={mensajeDeError(restablecer.error, 'No pudimos cambiar la contraseña.')}
            />
            <Link to="/recuperar" className="mt-3 inline-block underline underline-offset-4">
              Pedir un enlace nuevo
            </Link>
          </div>
        )}

        <button type="submit" disabled={restablecer.isPending} className="boton">
          {restablecer.isPending ? 'Guardando…' : 'Guardar contraseña'}
        </button>
      </form>
    </section>
  )
}
