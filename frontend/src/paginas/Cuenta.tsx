import { useState } from 'react'
import type { FormEvent } from 'react'
import { useNavigate } from 'react-router'
import { ErrorApi, solicitar } from '../api/cliente'
import type { RespuestaPerfil, RespuestaSesion } from '../api/tipos'
import AvisoError from '../componentes/AvisoError'
import Campo from '../componentes/Campo'
import { useSesion } from '../auth/useSesion'
import { validarContrasena, validarNombre } from '../lib/validacion'

function mensajeDe(error: unknown, porDefecto: string): string {
  return error instanceof ErrorApi ? error.message : porDefecto
}

export default function Cuenta() {
  const { usuario, cerrarSesion, actualizarUsuario, aplicarSesion } = useSesion()
  const navegar = useNavigate()

  const [nombre, setNombre] = useState(usuario?.nombre ?? '')
  const [errorNombre, setErrorNombre] = useState<string | null>(null)
  const [fallaNombre, setFallaNombre] = useState<string | null>(null)
  const [avisoNombre, setAvisoNombre] = useState<string | null>(null)
  const [guardandoNombre, setGuardandoNombre] = useState(false)

  const [actual, setActual] = useState('')
  const [nueva, setNueva] = useState('')
  const [confirmacion, setConfirmacion] = useState('')
  const [errorNueva, setErrorNueva] = useState<string | null>(null)
  const [errorConfirmacion, setErrorConfirmacion] = useState<string | null>(null)
  const [fallaContrasena, setFallaContrasena] = useState<string | null>(null)
  const [avisoContrasena, setAvisoContrasena] = useState<string | null>(null)
  const [guardandoContrasena, setGuardandoContrasena] = useState(false)

  if (!usuario) return null

  async function guardarNombre(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    setFallaNombre(null)
    setAvisoNombre(null)

    const problema = validarNombre(nombre)
    setErrorNombre(problema)
    if (problema) return

    setGuardandoNombre(true)
    try {
      const { datos } = await solicitar<RespuestaPerfil>('/usuarios/yo', {
        metodo: 'PATCH',
        cuerpo: { nombre: nombre.trim().replace(/\s+/g, ' ') },
        autenticado: true,
      })
      actualizarUsuario(datos)
      setNombre(datos.nombre)
      setAvisoNombre('Nombre actualizado.')
    } catch (error) {
      setFallaNombre(mensajeDe(error, 'No pudimos guardar tu nombre.'))
    } finally {
      setGuardandoNombre(false)
    }
  }

  async function cambiarContrasena(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    setFallaContrasena(null)
    setAvisoContrasena(null)

    const problema = validarContrasena(nueva)
    const diferente = confirmacion === nueva ? null : 'Las dos contraseñas deben ser iguales.'
    setErrorNueva(problema)
    setErrorConfirmacion(diferente)
    if (problema || diferente) return
    if (actual.length === 0) {
      setFallaContrasena('Escribe tu contraseña actual.')
      return
    }

    setGuardandoContrasena(true)
    try {
      const { datos } = await solicitar<RespuestaSesion>('/usuarios/yo/contrasena', {
        metodo: 'PUT',
        cuerpo: { contrasena_actual: actual, contrasena_nueva: nueva },
        autenticado: true,
      })
      aplicarSesion(datos)
      setActual('')
      setNueva('')
      setConfirmacion('')
      setAvisoContrasena('Contraseña actualizada. Por seguridad, cerramos tu sesión en los demás dispositivos.')
    } catch (error) {
      setFallaContrasena(mensajeDe(error, 'No pudimos cambiar tu contraseña.'))
    } finally {
      setGuardandoContrasena(false)
    }
  }

  async function salir() {
    await cerrarSesion()
    void navegar('/')
  }

  const desde = new Intl.DateTimeFormat('es-CO', { day: 'numeric', month: 'long', year: 'numeric' }).format(
    new Date(usuario.creado_en),
  )

  return (
    <section className="max-w-xl pt-10">
      <h1 className="text-4xl font-extrabold tracking-tight">Mi cuenta</h1>

      <dl className="mt-6 grid grid-cols-[auto_1fr] gap-x-6 gap-y-1 border-y border-dashed border-borde py-4">
        <dt className="text-tinta-suave">Correo</dt>
        <dd className="font-semibold">{usuario.correo}</dd>
        <dt className="text-tinta-suave">Cuenta desde</dt>
        <dd className="font-semibold">{desde}</dd>
        {usuario.rol === 'administrador' && (
          <>
            <dt className="text-tinta-suave">Rol</dt>
            <dd className="font-semibold">Administrador</dd>
          </>
        )}
      </dl>

      <form onSubmit={guardarNombre} noValidate className="mt-10 flex flex-col gap-5">
        <h2 className="text-2xl font-bold">Tu nombre</h2>
        <Campo
          id="nombre"
          etiqueta="Nombre"
          valor={nombre}
          alCambiar={setNombre}
          autocompletar="name"
          error={errorNombre}
          maxLength={120}
        />
        {fallaNombre && <AvisoError titulo="No pudimos guardar tu nombre" mensaje={fallaNombre} />}
        {avisoNombre && (
          <p className="font-semibold text-ahorro" role="status">
            {avisoNombre}
          </p>
        )}
        <button
          type="submit"
          disabled={guardandoNombre}
          className="self-start bg-tinta px-6 py-3 font-bold text-papel hover:bg-tinta/90 disabled:opacity-60"
        >
          {guardandoNombre ? 'Guardando…' : 'Guardar nombre'}
        </button>
      </form>

      <form onSubmit={cambiarContrasena} noValidate className="mt-12 flex flex-col gap-5">
        <h2 className="text-2xl font-bold">Cambiar contraseña</h2>
        <Campo
          id="actual"
          etiqueta="Contraseña actual"
          tipo="password"
          valor={actual}
          alCambiar={setActual}
          autocompletar="current-password"
          maxLength={128}
        />
        <Campo
          id="nueva"
          etiqueta="Contraseña nueva"
          tipo="password"
          valor={nueva}
          alCambiar={setNueva}
          autocompletar="new-password"
          error={errorNueva}
          ayuda="Mínimo 8 caracteres, con al menos una letra y un número."
          maxLength={128}
        />
        <Campo
          id="confirmacion"
          etiqueta="Repite la contraseña nueva"
          tipo="password"
          valor={confirmacion}
          alCambiar={setConfirmacion}
          autocompletar="new-password"
          error={errorConfirmacion}
          maxLength={128}
        />
        {fallaContrasena && <AvisoError titulo="No pudimos cambiar tu contraseña" mensaje={fallaContrasena} />}
        {avisoContrasena && (
          <p className="font-semibold text-ahorro" role="status">
            {avisoContrasena}
          </p>
        )}
        <button
          type="submit"
          disabled={guardandoContrasena}
          className="self-start bg-tinta px-6 py-3 font-bold text-papel hover:bg-tinta/90 disabled:opacity-60"
        >
          {guardandoContrasena ? 'Guardando…' : 'Cambiar contraseña'}
        </button>
      </form>

      <div className="mt-14 border-t border-dashed border-borde pt-6">
        <button type="button" onClick={() => void salir()} className="border-2 border-tinta px-6 py-3 font-bold hover:bg-tinta hover:text-papel">
          Cerrar sesión
        </button>
      </div>
    </section>
  )
}
