import { useState } from 'react'
import { useLocation, useNavigate, useParams, useSearchParams } from 'react-router'
import { CartesianGrid, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import { useHistorial } from '../api/catalogo'
import { fechaCorta, pesos } from '../lib/formato'

const periodos = [
  { dias: 7, texto: 'Últimos 7 días' },
  { dias: 30, texto: 'Últimos 30 días' },
  { dias: 60, texto: 'Últimos 60 días' },
]

export default function Historial() {
  const { id } = useParams()
  const [parametros] = useSearchParams()
  const [dias, setDias] = useState(30)
  const navegar = useNavigate()
  const puedeVolver = useLocation().key !== 'default'

  function volver() {
    if (puedeVolver) {
      void navegar(-1)
    } else {
      void navegar('/')
    }
  }

  const productoId = Number(id)
  const nombre = parametros.get('nombre') ?? `Producto ${id ?? ''}`
  const tienda = parametros.get('tienda')
  const consulta = useHistorial(productoId, dias)
  const puntos = consulta.data?.datos ?? []

  const precios = puntos.map((punto) => punto.precio)
  const actual = puntos.at(-1)?.precio
  const minimo = precios.length > 0 ? Math.min(...precios) : undefined
  const maximo = precios.length > 0 ? Math.max(...precios) : undefined
  const datosGrafica = puntos.map((punto) => ({ fecha: fechaCorta(punto.fecha), precio: punto.precio }))

  return (
    <section className="pt-6">
      <button
        type="button"
        onClick={volver}
        className="text-sm text-tinta-suave underline underline-offset-2 hover:text-tinta"
      >
        {puedeVolver ? 'Volver a los resultados' : 'Ir al inicio'}
      </button>
      <h1 className="mt-3 text-3xl font-semibold leading-tight tracking-tight sm:text-4xl">{nombre}</h1>
      {tienda && <p className="mt-1 text-lg text-tinta-suave">Historial de precios en {tienda}</p>}

      <div className="mt-6">
        <label htmlFor="periodo" className="mb-1 block text-sm font-semibold">
          Periodo
        </label>
        <select
          id="periodo"
          value={dias}
          onChange={(evento) => setDias(Number(evento.target.value))}
          className="campo campo-chico"
        >
          {periodos.map((periodo) => (
            <option key={periodo.dias} value={periodo.dias}>
              {periodo.texto}
            </option>
          ))}
        </select>
      </div>

      {!Number.isInteger(productoId) || productoId < 1 ? (
        <p className="mt-10 text-lg">Este enlace no corresponde a ningún producto.</p>
      ) : consulta.isPending ? (
        <p className="mt-10 text-lg text-tinta-suave" role="status">
          Cargando historial…
        </p>
      ) : consulta.isError ? (
        <div className="mt-10 tarjeta p-4" role="alert">
          <p className="font-semibold text-alerta">No pudimos traer el historial</p>
          <p className="mt-1">{consulta.error.message}</p>
        </div>
      ) : puntos.length === 0 ? (
        <p className="mt-10 text-lg">No hay precios guardados para este producto en el periodo elegido.</p>
      ) : (
        <>
          <dl className="tarjeta mt-8 grid grid-cols-1 gap-3 p-5 sm:grid-cols-3">
            <div className="flex items-baseline justify-between gap-3 sm:block">
              <dt className="text-sm text-tinta-suave">Precio actual</dt>
              <dd className="text-2xl font-semibold tabular-nums">{actual !== undefined ? pesos(actual) : ''}</dd>
            </div>
            <div className="flex items-baseline justify-between gap-3 sm:block">
              <dt className="text-sm text-tinta-suave">El más bajo</dt>
              <dd className="text-2xl font-semibold tabular-nums text-ahorro">
                {minimo !== undefined ? pesos(minimo) : ''}
              </dd>
            </div>
            <div className="flex items-baseline justify-between gap-3 sm:block">
              <dt className="text-sm text-tinta-suave">El más alto</dt>
              <dd className="text-2xl font-semibold tabular-nums">{maximo !== undefined ? pesos(maximo) : ''}</dd>
            </div>
          </dl>

          {puntos.length < 4 ? (
            <p className="mt-8 max-w-xl text-lg">
              {puntos.length === 1
                ? 'Por ahora solo tenemos el precio de hoy. A medida que pasen los días verás aquí cómo sube y baja.'
                : 'Todavía no hay suficiente historial para mostrar una gráfica útil. Vuelve en unos días.'}
            </p>
          ) : (
            <div
              className="mt-8 h-80 w-full"
              role="img"
              aria-label={`Gráfica del precio de ${nombre} en los últimos ${dias} días`}
            >
              <ResponsiveContainer width="100%" height="100%">
                <LineChart data={datosGrafica} margin={{ top: 10, right: 16, bottom: 0, left: 8 }}>
                  <CartesianGrid stroke="#d9dce3" strokeDasharray="4 4" vertical={false} />
                  <XAxis dataKey="fecha" tick={{ fill: '#5b6478', fontSize: 13 }} tickLine={false} />
                  <YAxis
                    tickFormatter={(valor: number) => pesos(valor)}
                    tick={{ fill: '#5b6478', fontSize: 13 }}
                    tickLine={false}
                    axisLine={false}
                    width={78}
                    domain={['auto', 'auto']}
                  />
                  <Tooltip formatter={(valor) => [pesos(Number(valor)), 'Precio']} />
                  <Line
                    type="stepAfter"
                    dataKey="precio"
                    stroke="#16213b"
                    strokeWidth={3}
                    dot={{ r: 4, fill: '#ffe04a', stroke: '#16213b', strokeWidth: 2 }}
                    isAnimationActive={false}
                  />
                </LineChart>
              </ResponsiveContainer>
            </div>
          )}
        </>
      )}
    </section>
  )
}
