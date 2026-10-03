import { useState } from 'react'
import { useAlternarFavorito, useIdsFavoritos } from '../api/cuenta'
import { useSesion } from '../auth/useSesion'
import { mensajeDeError } from '../lib/errores'
import PanelAgregarALista from './PanelAgregarALista'
import PanelAlerta from './PanelAlerta'

interface Props {
  productoId: number
  precio: number
}

type Panel = 'lista' | 'alerta' | null

const boton = 'border border-tinta px-2 py-1 text-sm font-semibold hover:bg-tinta hover:text-papel'

export default function AccionesProducto({ productoId, precio }: Props) {
  const { estado } = useSesion()
  const [panel, setPanel] = useState<Panel>(null)
  const ids = useIdsFavoritos()
  const alternar = useAlternarFavorito()

  if (estado !== 'autenticado') return null

  const esFavorito = ids.data?.includes(productoId) ?? false

  function abrir(destino: Exclude<Panel, null>) {
    setPanel((actual) => (actual === destino ? null : destino))
  }

  return (
    <div className="mt-2">
      <div className="flex flex-wrap gap-2">
        <button
          type="button"
          aria-pressed={esFavorito}
          disabled={alternar.isPending}
          onClick={() => alternar.mutate({ productoId, esFavorito })}
          className={`${boton} ${esFavorito ? 'bg-marcador text-tinta' : ''}`}
        >
          {esFavorito ? 'Guardado' : 'Guardar'}
        </button>
        <button type="button" aria-expanded={panel === 'lista'} onClick={() => abrir('lista')} className={boton}>
          Agregar a lista
        </button>
        <button type="button" aria-expanded={panel === 'alerta'} onClick={() => abrir('alerta')} className={boton}>
          Avisarme si baja
        </button>
      </div>

      {alternar.isError && (
        <p className="mt-2 text-sm font-semibold text-alerta" role="alert">
          {mensajeDeError(alternar.error, 'No pudimos actualizar tus favoritos.')}
        </p>
      )}
      {panel === 'lista' && <PanelAgregarALista productoId={productoId} alCerrar={() => setPanel(null)} />}
      {panel === 'alerta' && <PanelAlerta productoId={productoId} precio={precio} alCerrar={() => setPanel(null)} />}
    </div>
  )
}
