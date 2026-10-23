import { useState } from 'react'
import { useLocation, useNavigate, useParams, useSearchParams } from 'react-router'
import { useHistorial } from '../api/catalogo'
import type { PuntoHistorial } from '../api/tipos'
import GraficaPrecios from '../componentes/historial/GraficaPrecios'
import ResumenPrecios from '../componentes/historial/ResumenPrecios'
import Selector from '../componentes/Selector'

const PERIODOS = [
  { valor: '7', texto: 'Últimos 7 días' },
  { valor: '30', texto: 'Últimos 30 días' },
  { valor: '60', texto: 'Últimos 60 días' },
]
const DIAS_POR_DEFECTO = 30
const PUNTOS_MINIMOS_GRAFICA = 4

function AvisoPocosDatos({ cantidadPuntos }: { cantidadPuntos: number }) {
  return (
    <p className="mt-8 max-w-xl text-lg">
      {cantidadPuntos === 1
        ? 'Por ahora solo tenemos el precio de hoy. A medida que pasen los días verás aquí cómo sube y baja.'
        : 'Todavía no hay suficiente historial para mostrar una gráfica útil. Vuelve en unos días.'}
    </p>
  )
}

function DetalleHistorial({ puntos, nombre, dias }: { puntos: PuntoHistorial[]; nombre: string; dias: number }) {
  if (puntos.length === 0) {
    return <p className="mt-10 text-lg">No hay precios guardados para este producto en el periodo elegido.</p>
  }

  return (
    <>
      <ResumenPrecios puntos={puntos} />
      {puntos.length < PUNTOS_MINIMOS_GRAFICA ? (
        <AvisoPocosDatos cantidadPuntos={puntos.length} />
      ) : (
        <GraficaPrecios puntos={puntos} descripcion={`Gráfica del precio de ${nombre} en los últimos ${dias} días`} />
      )}
    </>
  )
}

function ContenidoHistorial({ productoId, nombre, dias }: { productoId: number; nombre: string; dias: number }) {
  const consulta = useHistorial(productoId, dias)

  if (consulta.isPending) {
    return (
      <p className="mt-10 text-lg text-tinta-suave" role="status">
        Cargando historial…
      </p>
    )
  }
  if (consulta.isError) {
    return (
      <div className="mt-10 tarjeta p-4" role="alert">
        <p className="font-semibold text-alerta">No pudimos traer el historial</p>
        <p className="mt-1">{consulta.error.message}</p>
      </div>
    )
  }
  return <DetalleHistorial puntos={consulta.data.datos} nombre={nombre} dias={dias} />
}

export default function Historial() {
  const { id } = useParams()
  const [parametros] = useSearchParams()
  const [dias, setDias] = useState(DIAS_POR_DEFECTO)
  const navegar = useNavigate()
  const puedeVolver = useLocation().key !== 'default'

  const productoId = Number(id)
  const esProductoValido = Number.isInteger(productoId) && productoId > 0
  const nombre = parametros.get('nombre') ?? `Producto ${id ?? ''}`
  const tienda = parametros.get('tienda')

  function volver() {
    if (puedeVolver) {
      void navegar(-1)
      return
    }
    void navegar('/')
  }

  return (
    <section className="pt-6">
      <button type="button" onClick={volver} className="text-sm text-tinta-suave underline underline-offset-2 hover:text-tinta">
        {puedeVolver ? 'Volver a los resultados' : 'Ir al inicio'}
      </button>
      <h1 className="mt-3 text-3xl font-semibold leading-tight tracking-tight sm:text-4xl">{nombre}</h1>
      {tienda && <p className="mt-1 text-lg text-tinta-suave">Historial de precios en {tienda}</p>}

      <div className="mt-6">
        <Selector
          id="periodo"
          etiqueta="Periodo"
          valor={String(dias)}
          opciones={PERIODOS}
          alCambiar={(valor) => setDias(Number(valor))}
        />
      </div>

      {esProductoValido ? (
        <ContenidoHistorial productoId={productoId} nombre={nombre} dias={dias} />
      ) : (
        <p className="mt-10 text-lg">Este enlace no corresponde a ningún producto.</p>
      )}
    </section>
  )
}
