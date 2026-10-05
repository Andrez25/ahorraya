import { useEstadisticas } from '../../api/admin'
import AvisoError from '../../componentes/AvisoError'
import { mensajeDeError } from '../../lib/errores'
import { fechaHora } from '../../lib/formato'

const etiquetasEstado: Record<string, string> = { exitosa: 'Exitosa', fallida: 'Fallida', en_curso: 'En curso' }

export default function Resumen() {
  const consulta = useEstadisticas()

  if (consulta.isPending) {
    return (
      <p className="text-lg text-tinta-suave" role="status">
        Cargando el resumen…
      </p>
    )
  }
  if (consulta.isError) {
    return <AvisoError titulo="No pudimos traer el resumen" mensaje={mensajeDeError(consulta.error, 'Inténtalo de nuevo.')} />
  }

  const e = consulta.data.datos
  const cifras = [
    ['Usuarios', e.usuarios],
    ['Nuevos en 7 días', e.usuarios_nuevos_7_dias],
    ['Productos activos', e.productos_activos],
    ['Precios guardados', e.precios_guardados],
    ['Listas', e.listas],
    ['Favoritos', e.favoritos],
    ['Alertas activas', e.alertas_activas],
    ['Términos activos', e.terminos_activos],
  ] as const

  return (
    <div>
      <dl className="grid grid-cols-2 gap-x-6 gap-y-6 border-y border-dashed border-borde py-6 sm:grid-cols-4">
        {cifras.map(([etiqueta, valor]) => (
          <div key={etiqueta}>
            <dt className="text-sm text-tinta-suave">{etiqueta}</dt>
            <dd className="text-3xl font-extrabold tabular-nums">{valor.toLocaleString('es-CO')}</dd>
          </div>
        ))}
      </dl>

      <h2 className="mt-10 text-2xl font-bold">Tiendas</h2>
      <ul className="mt-4 border-t border-dashed border-borde">
        {e.tiendas.map((tienda) => (
          <li key={tienda.codigo} className="border-b border-dashed border-borde py-4">
            <div className="flex flex-wrap items-baseline justify-between gap-2">
              <p className="text-lg font-semibold">
                {tienda.nombre}
                <span className={`ml-3 text-sm ${tienda.activa ? 'text-ahorro' : 'text-tinta-suave'}`}>
                  {tienda.activa ? 'Activa' : 'Desactivada'}
                </span>
              </p>
              <p className="tabular-nums text-tinta-suave">{tienda.productos.toLocaleString('es-CO')} productos</p>
            </div>
            {tienda.ultima_ejecucion ? (
              <p className="mt-1 text-sm text-tinta-suave">
                Última ejecución:{' '}
                <span className={tienda.ultima_ejecucion.estado === 'fallida' ? 'font-semibold text-alerta' : ''}>
                  {etiquetasEstado[tienda.ultima_ejecucion.estado] ?? tienda.ultima_ejecucion.estado}
                </span>
                , {fechaHora(tienda.ultima_ejecucion.iniciado_en)}
                {tienda.ultima_ejecucion.mensaje_error ? ` · ${tienda.ultima_ejecucion.mensaje_error}` : ''}
              </p>
            ) : (
              <p className="mt-1 text-sm text-tinta-suave">Todavía no se ha ejecutado el scraper para esta tienda.</p>
            )}
          </li>
        ))}
      </ul>
    </div>
  )
}
