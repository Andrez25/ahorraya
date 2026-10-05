import { useState } from 'react'
import type { FormEvent } from 'react'
import { useCambiarRol, useDesbloquear, useUsuariosAdmin } from '../../api/admin'
import type { UsuarioAdmin } from '../../api/tipos'
import AvisoError from '../../componentes/AvisoError'
import Paginador from '../../componentes/Paginador'
import { useSesion } from '../../auth/useSesion'
import { mensajeDeError } from '../../lib/errores'
import { fechaHora } from '../../lib/formato'

function estaBloqueado(usuario: UsuarioAdmin): boolean {
  return usuario.bloqueado_hasta !== null && new Date(usuario.bloqueado_hasta).getTime() > Date.now()
}

function FilaUsuario({ usuario, esYo }: { usuario: UsuarioAdmin; esYo: boolean }) {
  const cambiarRol = useCambiarRol()
  const desbloquear = useDesbloquear()
  const [confirmando, setConfirmando] = useState(false)
  const ocupado = cambiarRol.isPending || desbloquear.isPending
  const esAdministrador = usuario.rol === 'administrador'
  const siguienteRol = esAdministrador ? 'usuario' : 'administrador'

  async function confirmar() {
    try {
      await cambiarRol.mutateAsync({ id: usuario.id, rol: siguienteRol })
    } finally {
      setConfirmando(false)
    }
  }

  return (
    <li className="border-b border-dashed border-borde py-4">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <p className="break-words text-lg font-semibold">
          {usuario.nombre}
          {esYo && <span className="ml-2 text-sm text-tinta-suave">(tú)</span>}
        </p>
        <p className={esAdministrador ? 'font-semibold' : 'text-tinta-suave'}>{esAdministrador ? 'Administrador' : 'Usuario'}</p>
      </div>
      <p className="break-words text-sm text-tinta-suave">{usuario.correo}</p>
      <p className="text-sm text-tinta-suave">
        Se registró {fechaHora(usuario.creado_en)}
        {usuario.ultimo_acceso ? ` · último acceso ${fechaHora(usuario.ultimo_acceso)}` : ''}
      </p>
      {estaBloqueado(usuario) && usuario.bloqueado_hasta && (
        <p className="text-sm font-semibold text-alerta">Bloqueado hasta {fechaHora(usuario.bloqueado_hasta)}</p>
      )}

      <div className="mt-2 flex flex-wrap items-center gap-4">
        {confirmando ? (
          <span className="flex items-center gap-3" role="alert">
            <span className="text-sm font-bold">
              {esAdministrador ? '¿Quitarle el rol de administrador?' : '¿Darle el rol de administrador?'}
            </span>
            <button
              type="button"
              disabled={ocupado}
              onClick={() => void confirmar()}
              className="bg-tinta px-3 py-1 text-sm font-bold text-papel disabled:opacity-60"
            >
              Sí
            </button>
            <button type="button" onClick={() => setConfirmando(false)} className="text-sm underline underline-offset-2">
              No
            </button>
          </span>
        ) : (
          <button
            type="button"
            disabled={ocupado || esYo}
            onClick={() => setConfirmando(true)}
            title={esYo ? 'No puedes cambiar tu propio rol' : undefined}
            className="border border-tinta px-3 py-1 text-sm font-semibold hover:bg-tinta hover:text-papel disabled:opacity-40"
          >
            {esAdministrador ? 'Quitar rol de administrador' : 'Hacer administrador'}
          </button>
        )}

        {estaBloqueado(usuario) && (
          <button
            type="button"
            disabled={ocupado}
            onClick={() => desbloquear.mutate(usuario.id)}
            className="border border-tinta px-3 py-1 text-sm font-semibold hover:bg-tinta hover:text-papel disabled:opacity-40"
          >
            Desbloquear
          </button>
        )}
      </div>

      {(cambiarRol.isError || desbloquear.isError) && (
        <p className="mt-2 text-sm font-semibold text-alerta" role="alert">
          {mensajeDeError(cambiarRol.error ?? desbloquear.error, 'No pudimos actualizar al usuario.')}
        </p>
      )}
    </li>
  )
}

export default function Usuarios() {
  const { usuario: yo } = useSesion()
  const [texto, setTexto] = useState('')
  const [busqueda, setBusqueda] = useState('')
  const [pagina, setPagina] = useState(1)
  const consulta = useUsuariosAdmin(busqueda, pagina)

  function buscar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    setBusqueda(texto.trim())
    setPagina(1)
  }

  const datos = consulta.data?.datos ?? []

  return (
    <div>
      <form onSubmit={buscar} role="search" className="flex max-w-xl flex-col gap-3 sm:flex-row sm:items-end">
        <div className="flex-1">
          <label htmlFor="buscar-usuario" className="mb-1 block text-sm font-semibold">
            Buscar por nombre o correo
          </label>
          <input
            id="buscar-usuario"
            type="search"
            value={texto}
            onChange={(evento) => setTexto(evento.target.value)}
            maxLength={100}
            className="w-full border-2 border-tinta bg-transparent px-4 py-3 text-lg"
          />
        </div>
        <button type="submit" className="bg-tinta px-6 py-3 text-lg font-bold text-papel hover:bg-tinta/90">
          Buscar
        </button>
      </form>

      {consulta.isPending && (
        <p className="mt-8 text-lg text-tinta-suave" role="status">
          Cargando usuarios…
        </p>
      )}
      {consulta.isError && (
        <div className="mt-8">
          <AvisoError titulo="No pudimos traer los usuarios" mensaje={mensajeDeError(consulta.error, 'Inténtalo de nuevo.')} />
        </div>
      )}
      {consulta.isSuccess && datos.length === 0 && <p className="mt-8 text-lg text-tinta-suave">No encontramos usuarios.</p>}

      {consulta.data && datos.length > 0 && (
        <>
          <p className="mt-8 text-sm text-tinta-suave tabular-nums">
            {consulta.data.paginacion.total.toLocaleString('es-CO')} usuarios
          </p>
          <ul className={`mt-2 border-t border-dashed border-borde ${consulta.isPlaceholderData ? 'opacity-60' : ''}`}>
            {datos.map((usuario) => (
              <FilaUsuario key={usuario.id} usuario={usuario} esYo={usuario.id === yo?.id} />
            ))}
          </ul>
        </>
      )}
      {consulta.data && (
        <Paginador pagina={pagina} totalPaginas={consulta.data.paginacion.total_paginas} alCambiar={setPagina} />
      )}
    </div>
  )
}
