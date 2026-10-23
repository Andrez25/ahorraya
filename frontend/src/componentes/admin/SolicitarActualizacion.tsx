import { useSolicitarScraping, useSolicitudesScraping } from '../../api/admin'
import type { SolicitudScraping } from '../../api/tipos'
import { mensajeDeError } from '../../lib/errores'
import { fechaHora } from '../../lib/formato'
import AvisoError from '../AvisoError'
import AvisoExito from '../AvisoExito'
import EstadoEjecucion from './EstadoEjecucion'

const ESTADOS_ACTIVOS = new Set(['pendiente', 'en_curso'])

function textoBoton(estaSolicitando: boolean, hayActiva: boolean): string {
  if (estaSolicitando) return 'Solicitando…'
  if (hayActiva) return 'Hay una actualización en curso'
  return 'Actualizar precios ahora'
}

function UltimasSolicitudes({ solicitudes }: { solicitudes: SolicitudScraping[] }) {
  if (solicitudes.length === 0) return null

  return (
    <>
      <h3 className="mt-8 text-lg font-semibold">Últimas solicitudes</h3>
      <ul className="mt-2 lista-tarjetas">
        {solicitudes.map((solicitud) => (
          <li key={solicitud.id} className="tarjeta-fila">
            <p>
              <EstadoEjecucion estado={solicitud.estado} />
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
  )
}

export default function SolicitarActualizacion() {
  const solicitudes = useSolicitudesScraping()
  const solicitar = useSolicitarScraping()
  const listaSolicitudes = solicitudes.data?.datos ?? []
  const hayActiva = listaSolicitudes.some((solicitud) => ESTADOS_ACTIVOS.has(solicitud.estado))

  return (
    <>
      <h2 className="text-2xl font-semibold">Actualizar precios ahora</h2>
      <p className="mt-2 max-w-xl text-tinta-suave">
        El scraper corre solo todos los días a las 9:00 a. m. Con este botón pides una actualización extra; la inicia en
        menos de un minuto y solo puede haber una a la vez.
      </p>
      <button
        type="button"
        disabled={solicitar.isPending || hayActiva}
        onClick={() => solicitar.mutate()}
        className="mt-4 boton"
      >
        {textoBoton(solicitar.isPending, hayActiva)}
      </button>
      {solicitar.isError && (
        <div className="mt-3 max-w-xl">
          <AvisoError titulo="No pudimos pedir la actualización" mensaje={mensajeDeError(solicitar.error, 'Inténtalo de nuevo.')} />
        </div>
      )}
      {solicitar.isSuccess && (
        <div className="mt-3">
          <AvisoExito mensaje="Actualización solicitada. El scraper la tomará en menos de un minuto." />
        </div>
      )}
      <UltimasSolicitudes solicitudes={listaSolicitudes} />
    </>
  )
}
