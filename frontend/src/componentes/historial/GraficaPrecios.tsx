import { CartesianGrid, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import type { PuntoHistorial } from '../../api/tipos'
import { fechaCorta, pesos } from '../../lib/formato'

const COLOR_CUADRICULA = 'var(--borde)'
const COLOR_EJES = 'var(--tinta-suave)'
const COLOR_LINEA = 'var(--tinta)'
const COLOR_PUNTO = 'var(--color-marcador)'
const TAMANO_TEXTO_EJES = 13
const ANCHO_EJE_PRECIOS = 78

interface Props {
  puntos: PuntoHistorial[]
  descripcion: string
}

export default function GraficaPrecios({ puntos, descripcion }: Props) {
  const datos = puntos.map((punto) => ({ fecha: fechaCorta(punto.fecha), precio: punto.precio }))
  const estiloEjes = { fill: COLOR_EJES, fontSize: TAMANO_TEXTO_EJES }

  return (
    <div className="mt-8 h-80 w-full" role="img" aria-label={descripcion}>
      <ResponsiveContainer width="100%" height="100%">
        <LineChart data={datos} margin={{ top: 10, right: 16, bottom: 0, left: 8 }}>
          <CartesianGrid stroke={COLOR_CUADRICULA} strokeDasharray="4 4" vertical={false} />
          <XAxis dataKey="fecha" tick={estiloEjes} tickLine={false} />
          <YAxis
            tickFormatter={(valor: number) => pesos(valor)}
            tick={estiloEjes}
            tickLine={false}
            axisLine={false}
            width={ANCHO_EJE_PRECIOS}
            domain={['auto', 'auto']}
          />
          <Tooltip formatter={(valor) => [pesos(Number(valor)), 'Precio']} />
          <Line
            type="stepAfter"
            dataKey="precio"
            stroke={COLOR_LINEA}
            strokeWidth={3}
            dot={{ r: 4, fill: COLOR_PUNTO, stroke: COLOR_LINEA, strokeWidth: 2 }}
            isAnimationActive={false}
          />
        </LineChart>
      </ResponsiveContainer>
    </div>
  )
}
