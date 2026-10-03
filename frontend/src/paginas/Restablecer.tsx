import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useSearchParams } from 'react-router'
import { ErrorApi, solicitar } from '../api/cliente'
import type { RespuestaMensaje } from '../api/tipos'
import AvisoError from '../componentes/AvisoError'
import Campo from '../componentes/Campo'
import { validarContrasena } from '../lib/validacion'

export default function Restablecer() {
  const [parametros] = useSearchParams()
  const token = parametros.get('token') ?? ''

  const [contrasena, setContrasena] = useState('')
  const [confirmacion, setConfirmacion] = useState('')
  const [errorContrasena, setErrorContrasena] = useState<string | null>(null)
  const [errorConfirmacion, setErrorConfirmacion] = useState<string | null>(null)
  const [errorGeneral, setErrorGeneral] = useState<string | null>(null)
  const [enviando, setEnviando] = useState(false)
  const [listo, setListo] = useState(false)

  async function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    setErrorGeneral(null)

    const problema = validarContrasena(contrasena)
    const diferente = confirmacion === contrasena ? null : 'Las dos contraseñas deben ser iguales.'
    setErrorContrasena(problema)
    setErrorConfirmacion(diferente)
    if (problema || diferente) return

    setEnviando(true)
    try {
      await solicitar<RespuestaMensaje>('/auth/restablecer-contrasena', {
        metodo: 'POST',
        cuerpo: { token, contrasena_nueva: contrasena },
      })
      setListo(true)
    } catch (error) {
      setErrorGeneral(error instanceof ErrorApi ? error.message : 'No pudimos cambiar la contraseña.')
    } finally {
      setEnviando(false)
    }
  }

  if (!token) {
    return (
      <section className="max-w-md pt-10">
        <h1 className="text-4xl font-extrabold tracking-tight">Enlace incompleto</h1>
        <p className="mt-4 text-lg text-tinta-suave">Este enlace no trae el código de recuperación. Pide uno nuevo.</p>
        <Link to="/recuperar" className="mt-8 inline-block bg-tinta px-6 py-3 font-bold text-papel hover:bg-tinta/90">
          Pedir un enlace nuevo
        </Link>
      </section>
    )
  }

  if (listo) {
    return (
      <section className="max-w-md pt-10">
        <h1 className="text-4xl font-extrabold tracking-tight">Contraseña actualizada</h1>
        <p className="mt-4 text-lg" role="status">
          Ya puedes ingresar con tu contraseña nueva.
        </p>
        <Link to="/ingresar" className="mt-8 inline-block bg-tinta px-6 py-3 font-bold text-papel hover:bg-tinta/90">
          Ingresar
        </Link>
      </section>
    )
  }

  return (
    <section className="max-w-md pt-10">
      <h1 className="text-4xl font-extrabold tracking-tight">Crea tu contraseña nueva</h1>

      <form onSubmit={enviar} noValidate className="mt-8 flex flex-col gap-5">
        <Campo
          id="contrasena"
          etiqueta="Contraseña nueva"
          tipo="password"
          valor={contrasena}
          alCambiar={setContrasena}
          autocompletar="new-password"
          error={errorContrasena}
          ayuda="Mínimo 8 caracteres, con al menos una letra y un número."
          maxLength={128}
        />
        <Campo
          id="confirmacion"
          etiqueta="Repite la contraseña"
          tipo="password"
          valor={confirmacion}
          alCambiar={setConfirmacion}
          autocompletar="new-password"
          error={errorConfirmacion}
          maxLength={128}
        />

        {errorGeneral && (
          <div>
            <AvisoError titulo="No pudimos cambiar la contraseña" mensaje={errorGeneral} />
            <Link to="/recuperar" className="mt-3 inline-block underline underline-offset-4">
              Pedir un enlace nuevo
            </Link>
          </div>
        )}

        <button
          type="submit"
          disabled={enviando}
          className="bg-tinta px-6 py-3 text-lg font-bold text-papel hover:bg-tinta/90 disabled:opacity-60"
        >
          {enviando ? 'Guardando…' : 'Guardar contraseña'}
        </button>
      </form>
    </section>
  )
}
