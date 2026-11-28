import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link, Navigate } from 'react-router'
import AvisoError from '../componentes/AvisoError'
import Campo from '../componentes/Campo'
import CasillaPolitica from '../componentes/CasillaPolitica'
import { useSesion } from '../auth/useSesion'
import { mensajeDeError } from '../lib/errores'
import {
  AYUDA_CONTRASENA,
  LONGITUD_MAXIMA_CONTRASENA,
  LONGITUD_MAXIMA_CORREO,
  LONGITUD_MAXIMA_NOMBRE,
  normalizarEspacios,
  validarConfirmacion,
  validarContrasena,
  validarCorreo,
  validarNombre,
} from '../lib/validacion'

interface DatosRegistro {
  nombre: string
  correo: string
  contrasena: string
  confirmacion: string
  acepta: boolean
}

type Errores = Record<keyof DatosRegistro, string | null>

const SIN_ERRORES: Errores = { nombre: null, correo: null, contrasena: null, confirmacion: null, acepta: null }

function validarRegistro(datos: DatosRegistro): Errores {
  return {
    nombre: validarNombre(datos.nombre),
    correo: validarCorreo(datos.correo),
    contrasena: validarContrasena(datos.contrasena),
    confirmacion: validarConfirmacion(datos.contrasena, datos.confirmacion),
    acepta: datos.acepta ? null : 'Debes aceptar la política para crear tu cuenta.',
  }
}

function tieneErrores(errores: Errores): boolean {
  return Object.values(errores).some((error) => error !== null)
}

export default function Registro() {
  const { estado, registrar } = useSesion()

  const [nombre, setNombre] = useState('')
  const [correo, setCorreo] = useState('')
  const [contrasena, setContrasena] = useState('')
  const [confirmacion, setConfirmacion] = useState('')
  const [acepta, setAcepta] = useState(false)
  const [errores, setErrores] = useState<Errores>(SIN_ERRORES)
  const [errorGeneral, setErrorGeneral] = useState<string | null>(null)
  const [enviando, setEnviando] = useState(false)

  if (estado === 'autenticado') return <Navigate to="/cuenta" replace />

  async function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    setErrorGeneral(null)

    const siguientes = validarRegistro({ nombre, correo, contrasena, confirmacion, acepta })
    setErrores(siguientes)
    if (tieneErrores(siguientes)) return

    setEnviando(true)
    try {
      await registrar(normalizarEspacios(nombre), correo.trim(), contrasena, acepta)
    } catch (error) {
      setErrorGeneral(mensajeDeError(error, 'No pudimos crear tu cuenta.'))
    } finally {
      setEnviando(false)
    }
  }

  return (
    <section className="tarjeta mx-auto mt-4 max-w-lg px-6 py-8 sm:px-10 sm:py-10">
      <h1 className="text-4xl font-bold tracking-tight">Crear cuenta</h1>
      <p className="mt-3 text-tinta-suave">Es gratis y solo toma un minuto.</p>

      <form onSubmit={enviar} noValidate className="mt-8 flex flex-col gap-5">
        <Campo
          id="nombre"
          etiqueta="Nombre"
          valor={nombre}
          alCambiar={setNombre}
          autocompletar="name"
          error={errores.nombre}
          maxLength={LONGITUD_MAXIMA_NOMBRE}
        />
        <Campo
          id="correo"
          etiqueta="Correo"
          tipo="email"
          valor={correo}
          alCambiar={setCorreo}
          autocompletar="email"
          error={errores.correo}
          maxLength={LONGITUD_MAXIMA_CORREO}
        />
        <Campo
          id="contrasena"
          etiqueta="Contraseña"
          tipo="password"
          valor={contrasena}
          alCambiar={setContrasena}
          autocompletar="new-password"
          error={errores.contrasena}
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
          error={errores.confirmacion}
          maxLength={LONGITUD_MAXIMA_CONTRASENA}
        />
        <CasillaPolitica acepta={acepta} alCambiar={setAcepta} error={errores.acepta} />

        {errorGeneral && <AvisoError titulo="No pudimos crear tu cuenta" mensaje={errorGeneral} />}

        <button type="submit" disabled={enviando} className="boton">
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
