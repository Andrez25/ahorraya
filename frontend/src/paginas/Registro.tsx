import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link, Navigate } from 'react-router'
import { ErrorApi } from '../api/cliente'
import AvisoError from '../componentes/AvisoError'
import Campo from '../componentes/Campo'
import { useSesion } from '../auth/useSesion'
import { validarContrasena, validarCorreo, validarNombre } from '../lib/validacion'

interface Errores {
  nombre: string | null
  correo: string | null
  contrasena: string | null
  confirmacion: string | null
  politica: string | null
}

const sinErrores: Errores = { nombre: null, correo: null, contrasena: null, confirmacion: null, politica: null }

export default function Registro() {
  const { estado, registrar } = useSesion()

  const [nombre, setNombre] = useState('')
  const [correo, setCorreo] = useState('')
  const [contrasena, setContrasena] = useState('')
  const [confirmacion, setConfirmacion] = useState('')
  const [acepta, setAcepta] = useState(false)
  const [errores, setErrores] = useState<Errores>(sinErrores)
  const [errorGeneral, setErrorGeneral] = useState<string | null>(null)
  const [enviando, setEnviando] = useState(false)

  if (estado === 'autenticado') return <Navigate to="/cuenta" replace />

  async function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    setErrorGeneral(null)

    const siguientes: Errores = {
      nombre: validarNombre(nombre),
      correo: validarCorreo(correo),
      contrasena: validarContrasena(contrasena),
      confirmacion: confirmacion === contrasena ? null : 'Las dos contraseñas deben ser iguales.',
      politica: acepta ? null : 'Debes aceptar la política para crear tu cuenta.',
    }
    setErrores(siguientes)
    if (Object.values(siguientes).some((error) => error !== null)) return

    setEnviando(true)
    try {
      await registrar(nombre.trim().replace(/\s+/g, ' '), correo.trim(), contrasena, acepta)
    } catch (error) {
      setErrorGeneral(error instanceof ErrorApi ? error.message : 'No pudimos crear tu cuenta.')
    } finally {
      setEnviando(false)
    }
  }

  return (
    <section className="max-w-md pt-10">
      <h1 className="text-4xl font-extrabold tracking-tight">Crear cuenta</h1>
      <p className="mt-3 text-tinta-suave">Es gratis y solo toma un minuto.</p>

      <form onSubmit={enviar} noValidate className="mt-8 flex flex-col gap-5">
        <Campo
          id="nombre"
          etiqueta="Nombre"
          valor={nombre}
          alCambiar={setNombre}
          autocompletar="name"
          error={errores.nombre}
          maxLength={120}
        />
        <Campo
          id="correo"
          etiqueta="Correo"
          tipo="email"
          valor={correo}
          alCambiar={setCorreo}
          autocompletar="email"
          error={errores.correo}
          maxLength={255}
        />
        <Campo
          id="contrasena"
          etiqueta="Contraseña"
          tipo="password"
          valor={contrasena}
          alCambiar={setContrasena}
          autocompletar="new-password"
          error={errores.contrasena}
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
          error={errores.confirmacion}
          maxLength={128}
        />

        <div>
          <label className="flex items-start gap-3">
            <input
              type="checkbox"
              checked={acepta}
              onChange={(evento) => setAcepta(evento.target.checked)}
              aria-invalid={errores.politica ? true : undefined}
              aria-describedby={errores.politica ? 'politica-error' : undefined}
              className="mt-1 h-5 w-5 shrink-0 accent-tinta"
            />
            <span>
              Acepto la{' '}
              <a
                href="/privacidad"
                target="_blank"
                rel="noopener noreferrer"
                className="font-semibold underline underline-offset-2"
              >
                Política de tratamiento de datos personales
              </a>{' '}
              y autorizo el tratamiento de mis datos para las finalidades que allí se describen.
            </span>
          </label>
          {errores.politica && (
            <p id="politica-error" className="mt-1 text-sm font-semibold text-alerta">
              {errores.politica}
            </p>
          )}
        </div>

        {errorGeneral && <AvisoError titulo="No pudimos crear tu cuenta" mensaje={errorGeneral} />}

        <button
          type="submit"
          disabled={enviando}
          className="bg-tinta px-6 py-3 text-lg font-bold text-papel hover:bg-tinta/90 disabled:opacity-60"
        >
          {enviando ? 'Creando cuenta…' : 'Crear cuenta'}
        </button>
      </form>

      <p className="mt-6 text-tinta-suave">
        ¿Ya tienes cuenta?{' '}
        <Link to="/ingresar" className="font-semibold text-tinta underline underline-offset-4">
          Ingresar
        </Link>
      </p>
    </section>
  )
}
