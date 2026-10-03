import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link, Navigate, useLocation } from 'react-router'
import { ErrorApi } from '../api/cliente'
import AvisoError from '../componentes/AvisoError'
import Campo from '../componentes/Campo'
import { useSesion } from '../auth/useSesion'
import { destinoSeguro, validarCorreo } from '../lib/validacion'

export default function Ingresar() {
  const { estado, iniciarSesion } = useSesion()
  const ubicacion = useLocation()
  const destino = destinoSeguro((ubicacion.state as { desde?: unknown } | null)?.desde, '/cuenta')

  const [correo, setCorreo] = useState('')
  const [contrasena, setContrasena] = useState('')
  const [errorCorreo, setErrorCorreo] = useState<string | null>(null)
  const [errorGeneral, setErrorGeneral] = useState<string | null>(null)
  const [enviando, setEnviando] = useState(false)

  if (estado === 'autenticado') return <Navigate to={destino} replace />

  async function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    setErrorGeneral(null)

    const problema = validarCorreo(correo)
    setErrorCorreo(problema)
    if (problema || contrasena.length === 0) {
      if (!problema) setErrorGeneral('Escribe tu contraseña.')
      return
    }

    setEnviando(true)
    try {
      await iniciarSesion(correo.trim(), contrasena)
    } catch (error) {
      setErrorGeneral(error instanceof ErrorApi ? error.message : 'No pudimos iniciar tu sesión.')
    } finally {
      setEnviando(false)
    }
  }

  return (
    <section className="max-w-md pt-10">
      <h1 className="text-4xl font-extrabold tracking-tight">Ingresar</h1>
      <p className="mt-3 text-tinta-suave">Entra para guardar favoritos, armar listas de mercado y recibir alertas de precio.</p>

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
        <Campo
          id="contrasena"
          etiqueta="Contraseña"
          tipo="password"
          valor={contrasena}
          alCambiar={setContrasena}
          autocompletar="current-password"
          maxLength={128}
        />

        {errorGeneral && <AvisoError titulo="No pudimos iniciar tu sesión" mensaje={errorGeneral} />}

        <button
          type="submit"
          disabled={enviando}
          className="bg-tinta px-6 py-3 text-lg font-bold text-papel hover:bg-tinta/90 disabled:opacity-60"
        >
          {enviando ? 'Ingresando…' : 'Ingresar'}
        </button>
      </form>

      <p className="mt-6">
        <Link to="/recuperar" className="underline underline-offset-4">
          ¿Olvidaste tu contraseña?
        </Link>
      </p>
      <p className="mt-2 text-tinta-suave">
        ¿No tienes cuenta?{' '}
        <Link to="/registro" className="font-semibold text-tinta underline underline-offset-4">
          Crear cuenta
        </Link>
      </p>
    </section>
  )
}
