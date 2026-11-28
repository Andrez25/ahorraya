import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link } from 'react-router'
import { useRecuperarContrasena } from '../api/autenticacion'
import AvisoError from '../componentes/AvisoError'
import Campo from '../componentes/Campo'
import PantallaFinal from '../componentes/PantallaFinal'
import { mensajeDeError } from '../lib/errores'
import { LONGITUD_MAXIMA_CORREO, validarCorreo } from '../lib/validacion'

const MINUTOS_VIGENCIA_ENLACE = 30

function capitalizar(texto: string): string {
  return texto.charAt(0).toUpperCase() + texto.slice(1)
}

export default function Recuperar() {
  const recuperar = useRecuperarContrasena()
  const [correo, setCorreo] = useState('')
  const [errorCorreo, setErrorCorreo] = useState<string | null>(null)

  function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    recuperar.reset()

    const problema = validarCorreo(correo)
    setErrorCorreo(problema)
    if (problema) return

    recuperar.mutate(correo.trim())
  }

  if (recuperar.isSuccess) {
    return (
      <PantallaFinal titulo="Revisa tu correo" destino="/ingresar" textoEnlace="Volver a ingresar">
        <p className="mt-4 text-lg" role="status">
          {capitalizar(recuperar.data)}.
        </p>
        <p className="mt-3 text-tinta-suave">
          El enlace vence en {MINUTOS_VIGENCIA_ENLACE} minutos. Si no lo ves, revisa la carpeta de spam.
        </p>
      </PantallaFinal>
    )
  }

  return (
    <section className="tarjeta mx-auto mt-4 max-w-lg px-6 py-8 sm:px-10 sm:py-10">
      <h1 className="text-4xl font-bold tracking-tight">Recuperar contraseña</h1>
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
          maxLength={LONGITUD_MAXIMA_CORREO}
        />

        {recuperar.isError && (
          <AvisoError titulo="No pudimos enviar el enlace" mensaje={mensajeDeError(recuperar.error, 'No pudimos enviar el enlace.')} />
        )}

        <button type="submit" disabled={recuperar.isPending} className="boton">
          {recuperar.isPending ? 'Enviando…' : 'Enviar enlace'}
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
