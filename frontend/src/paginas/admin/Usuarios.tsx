import { useState } from 'react'
import type { FormEvent } from 'react'
import { useUsuariosAdmin } from '../../api/admin'
import FilaUsuario from '../../componentes/admin/FilaUsuario'
import AvisoError from '../../componentes/AvisoError'
import Paginador from '../../componentes/Paginador'
import { useSesion } from '../../auth/useSesion'
import { mensajeDeError } from '../../lib/errores'
import { LONGITUD_MAXIMA_BUSQUEDA } from '../../lib/busqueda'
import { numero } from '../../lib/formato'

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
            maxLength={LONGITUD_MAXIMA_BUSQUEDA}
            className="w-full campo"
          />
        </div>
        <button type="submit" className="boton">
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
            {numero(consulta.data.paginacion.total)} usuarios
          </p>
          <ul className={`mt-2 lista-tarjetas ${consulta.isPlaceholderData ? 'opacity-60' : ''}`}>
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
