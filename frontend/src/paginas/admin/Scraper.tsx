import { useState } from 'react'
import { useEjecuciones, useSolicitarScraping, useSolicitudesScraping, useTiendasAdmin } from '../../api/admin'
import AvisoError from '../../componentes/AvisoError'
import Paginador from '../../componentes/Paginador'
import { mensajeDeError } from '../../lib/errores'
import { duracion, fechaHora } from '../../lib/formato'

const etiquetasEstado: Record<string, string> = {
  exitosa: 'Exitosa',
  fallida: 'Fallida',
  en_curso: 'En curso',
  pendiente: 'Pendiente',
  completada: 'Completada',
}

function claseEstado(estado: string): string {
  if (estado === 'fallida') return 'font-semibold text-alerta'
  if (estado === 'exitosa' || estado === 'completada') return 'font-semibold text-ahorro'
  return 'font-semibold'
}

export default function Scraper() {
  const solicitudes = useSolicitudesScraping()
  const solicitar = useSolicitarScraping()
  const tiendas = useTiendasAdmin()
  const [tienda, setTienda] = useState('')
  const [pagina, setPagina] = useState(1)
  const ejecuciones = useEjecuciones(tienda, pagina)
  const [avisado, setAvisado] = useState(false)

  const listaSolicitudes = solicitudes.data?.datos ?? []
  const hayActiva = listaSolicitudes.some((s) => s.estado === 'pendiente' || s.estado === 'en_curso')

  async function pedir() {
    setAvisado(false)
    try {
      await solicitar.mutateAsync()
      setAvisado(true)
    } catch {
      return
    }
  }

  return (
    <div>
      <h2 className="text-2xl font-semibold">Actualizar precios ahora</h2>
      <p className="mt-2 max-w-xl text-tinta-suave">
        El scraper corre solo todos los días a las 9:00 a. m. Con este botón pides una actualización extra; la inicia en
        menos de un minuto y solo puede haber una a la vez.
      </p>
      <button
        type="button"
        disabled={solicitar.isPending || hayActiva}
        onClick={() => void pedir()}
        className="mt-4 boton"
      >
        {solicitar.isPending ? 'Solicitando…' : hayActiva ? 'Hay una actualización en curso' : 'Actualizar precios ahora'}
      </button>
      {solicitar.isError && (
        <div className="mt-3 max-w-xl">
          <AvisoError titulo="No pudimos pedir la actualización" mensaje={mensajeDeError(solicitar.error, 'Inténtalo de nuevo.')} />
        </div>
      )}
      {avisado && (
        <p className="mt-3 font-semibold text-ahorro" role="status">
          Actualización solicitada. El scraper la tomará en menos de un minuto.
        </p>
      )}

      {listaSolicitudes.length > 0 && (
        <>
          <h3 className="mt-8 text-lg font-semibold">Últimas solicitudes</h3>
          <ul className="mt-2 lista-tarjetas">
            {listaSolicitudes.map((solicitud) => (
              <li key={solicitud.id} className="tarjeta-fila">
                <p>
                  <span className={claseEstado(solicitud.estado)}>{etiquetasEstado[solicitud.estado] ?? solicitud.estado}</span>
                  <span className="text-tinta-suave">
                    {' '}
                    · pedida {fechaHora(solicitud.creado_en)}
                    {solicitud.solicitado_por ? ` por ${solicitud.solicitado_por}` : ''}
                  </span>
                </p>
                {solicitud.mensaje && <p className="text-sm text-alerta">{solicitud.mensaje}</p>}
              </li>
            ))}
          </ul>
        </>
      )}

      <h2 className="mt-14 text-2xl font-semibold">Historial de ejecuciones</h2>
      <div className="mt-3">
        <label htmlFor="filtro-tienda" className="mb-1 block text-sm font-semibold">
          Tienda
        </label>
        <select
          id="filtro-tienda"
          value={tienda}
          onChange={(evento) => {
            setTienda(evento.target.value)
            setPagina(1)
          }}
          className="campo campo-chico"
        >
          <option value="">Todas</option>
          {(tiendas.data?.datos ?? []).map((t) => (
            <option key={t.codigo} value={t.codigo}>
              {t.nombre}
            </option>
          ))}
        </select>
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
      {ejecuciones.isSuccess && ejecuciones.data.datos.length === 0 && (
        <p className="mt-6 text-lg text-tinta-suave">Todavía no hay ejecuciones registradas.</p>
      )}
      {ejecuciones.data && ejecuciones.data.datos.length > 0 && (
        <ul className={`mt-4 lista-tarjetas ${ejecuciones.isPlaceholderData ? 'opacity-60' : ''}`}>
          {ejecuciones.data.datos.map((ejecucion) => (
            <li key={ejecucion.id} className="tarjeta-fila">
              <p>
                <span className="font-semibold">{ejecucion.tienda_nombre}</span>{' '}
                <span className={claseEstado(ejecucion.estado)}>{etiquetasEstado[ejecucion.estado] ?? ejecucion.estado}</span>
              </p>
              <p className="text-sm tabular-nums text-tinta-suave">
                {ejecucion.productos_procesados.toLocaleString('es-CO')} productos
                {ejecucion.duracion_segundos !== null ? ` · ${duracion(ejecucion.duracion_segundos)}` : ''} ·{' '}
                {fechaHora(ejecucion.iniciado_en)}
              </p>
              {ejecucion.mensaje_error && <p className="text-sm text-alerta">{ejecucion.mensaje_error}</p>}
            </li>
          ))}
        </ul>
      )}
      {ejecuciones.data && (
        <Paginador pagina={pagina} totalPaginas={ejecuciones.data.paginacion.total_paginas} alCambiar={setPagina} />
      )}
    </div>
  )
}
