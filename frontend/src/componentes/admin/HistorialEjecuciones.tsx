import { useState } from 'react'
import { useEjecuciones, useTiendasAdmin } from '../../api/admin'
import type { Ejecucion } from '../../api/tipos'
import { mensajeDeError } from '../../lib/errores'
import { duracion, fechaHora } from '../../lib/formato'
import AvisoError from '../AvisoError'
import Paginador from '../Paginador'
import Selector from '../Selector'
import EstadoEjecucion from './EstadoEjecucion'

function FilaEjecucion({ ejecucion }: { ejecucion: Ejecucion }) {
  return (
    <li className="tarjeta-fila">
      <p>
        <span className="font-semibold">{ejecucion.tienda_nombre}</span> <EstadoEjecucion estado={ejecucion.estado} />
      </p>
      <p className="text-sm tabular-nums text-tinta-suave">
        {ejecucion.productos_procesados.toLocaleString('es-CO')} productos
        {ejecucion.duracion_segundos !== null ? ` · ${duracion(ejecucion.duracion_segundos)}` : ''} ·{' '}
        {fechaHora(ejecucion.iniciado_en)}
      </p>
      {ejecucion.mensaje_error && <p className="text-sm text-alerta">{ejecucion.mensaje_error}</p>}
    </li>
  )
}

export default function HistorialEjecuciones() {
  const tiendas = useTiendasAdmin()
  const [tienda, setTienda] = useState('')
  const [pagina, setPagina] = useState(1)
  const ejecuciones = useEjecuciones(tienda, pagina)
  const lista = ejecuciones.data?.datos ?? []

  const opcionesTienda = [
    { valor: '', texto: 'Todas' },
    ...(tiendas.data?.datos ?? []).map((opcion) => ({ valor: opcion.codigo, texto: opcion.nombre })),
  ]

  function filtrarPorTienda(codigo: string) {
    setTienda(codigo)
    setPagina(1)
  }

  return (
    <>
      <h2 className="mt-14 text-2xl font-semibold">Historial de ejecuciones</h2>
      <div className="mt-3">
        <Selector id="filtro-tienda" etiqueta="Tienda" valor={tienda} opciones={opcionesTienda} alCambiar={filtrarPorTienda} />
      </div>

      {ejecuciones.isPending && (
        <p className="mt-6 text-lg text-tinta-suave" role="status">
          Cargando el historial…
        </p>
      )}
      {ejecuciones.isError && (
        <div className="mt-6">
          <AvisoError titulo="No pudimos traer el historial" mensaje={mensajeDeError(ejecuciones.error, 'Inténtalo de nuevo.')} />
        </div>
      )}
      {ejecuciones.isSuccess && lista.length === 0 && (
        <p className="mt-6 text-lg text-tinta-suave">Todavía no hay ejecuciones registradas.</p>
      )}
      {lista.length > 0 && (
        <ul className={`mt-4 lista-tarjetas ${ejecuciones.isPlaceholderData ? 'opacity-60' : ''}`}>
          {lista.map((ejecucion) => (
            <FilaEjecucion key={ejecucion.id} ejecucion={ejecucion} />
          ))}
        </ul>
      )}
      {ejecuciones.data && (
        <Paginador pagina={pagina} totalPaginas={ejecuciones.data.paginacion.total_paginas} alCambiar={setPagina} />
      )}
    </>
  )
}
