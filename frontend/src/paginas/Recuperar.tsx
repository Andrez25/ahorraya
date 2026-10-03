import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link } from 'react-router'
import { ErrorApi, solicitar } from '../api/cliente'
import type { RespuestaMensaje } from '../api/tipos'
import AvisoError from '../componentes/AvisoError'
import Campo from '../componentes/Campo'
import { validarCorreo } from '../lib/validacion'

export default function Recuperar() {
  const [correo, setCorreo] = useState('')
  const [errorCorreo, setErrorCorreo] = useState<string | null>(null)
  const [errorGeneral, setErrorGeneral] = useState<string | null>(null)
  const [enviando, setEnviando] = useState(false)
  const [confirmacion, setConfirmacion] = useState<string | null>(null)

  async function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    setErrorGeneral(null)

    const problema = validarCorreo(correo)
    setErrorCorreo(problema)
    if (problema) return

    setEnviando(true)
    try {
      const respuesta = await solicitar<RespuestaMensaje>('/auth/recuperar-contrasena', {
        metodo: 'POST',
        cuerpo: { correo: correo.trim() },
      })
      setConfirmacion(respuesta.mensaje)
    } catch (error) {
      setErrorGeneral(error instanceof ErrorApi ? error.message : 'No pudimos enviar el enlace.')
    } finally {
      setEnviando(false)
    }
  }

  if (confirmacion) {
    return (
      <section className="max-w-md pt-10">
        <h1 className="text-4xl font-extrabold tracking-tight">Revisa tu correo</h1>
        <p className="mt-4 text-lg" role="status">
          {confirmacion.charAt(0).toUpperCase() + confirmacion.slice(1)}.
        </p>
        <p className="mt-3 text-tinta-suave">El enlace vence en 30 minutos. Si no lo ves, revisa la carpeta de spam.</p>
        <Link to="/ingresar" className="mt-8 inline-block underline underline-offset-4">
          Volver a ingresar
        </Link>
      </section>
    )
  }

  return (
    <section className="max-w-md pt-10">
      <h1 className="text-4xl font-extrabold tracking-tight">Recuperar contraseña</h1>
      <p className="mt-3 text-tinta-suave">Escribe tu correo y te enviaremos un enlace para crear una contraseña nueva.</p>

      <form onSubmit={enviar} noValidate className="mt-8 flex flex-col gap-5">
        <Campo
          id="correo"
          etiqueta="Correo"
          tipo="email"
          valor={correo}
          alCambiar={setCorreo}
          autocompletar="email"
          error={errorCorreo}
          maxLength={255}
        />

        {errorGeneral && <AvisoError titulo="No pudimos enviar el enlace" mensaje={errorGeneral} />}

        <button
          type="submit"
          disabled={enviando}
          className="bg-tinta px-6 py-3 text-lg font-bold text-papel hover:bg-tinta/90 disabled:opacity-60"
        >
          {enviando ? 'Enviando…' : 'Enviar enlace'}
        </button>
      </form>

      <p className="mt-6">
        <Link to="/ingresar" className="underline underline-offset-4">
          Volver a ingresar
        </Link>
      </p>
    </section>
  )
}
