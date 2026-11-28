import { useState } from 'react'
import { useAlternarFavorito, useIdsFavoritos } from '../api/cuenta'
import { useSesion } from '../auth/useSesion'
import { mensajeDeError } from '../lib/errores'
import PanelAgregarALista from './PanelAgregarALista'
import PanelAlerta from './PanelAlerta'

interface Props {
  productoId: number
  precio: number
  conFavorito?: boolean
}

type Panel = 'lista' | 'alerta'

const BOTONES_PANEL: { panel: Panel; etiqueta: string }[] = [
  { panel: 'lista', etiqueta: 'Agregar a lista' },
  { panel: 'alerta', etiqueta: 'Avisarme si baja' },
]

const CLASE_FAVORITO_ACTIVO = 'border-transparent bg-marcador text-sobre-marcador'
const MENSAJE_ERROR_FAVORITOS = 'No pudimos actualizar tus favoritos.'

export default function AccionesProducto({ productoId, precio, conFavorito = true }: Props) {
  const { estado } = useSesion()
  const [panelAbierto, setPanelAbierto] = useState<Panel | null>(null)
  const idsFavoritos = useIdsFavoritos()
  const alternarFavorito = useAlternarFavorito()

  if (estado !== 'autenticado') return null

  const esFavorito = idsFavoritos.data?.includes(productoId) ?? false

  function alternarPanel(panel: Panel) {
    setPanelAbierto((actual) => (actual === panel ? null : panel))
  }

  function cerrarPanel() {
    setPanelAbierto(null)
  }

  return (
    <div className="mt-2">
      <div className="flex flex-wrap gap-2">
        {conFavorito && (
          <button
            type="button"
            aria-pressed={esFavorito}
            disabled={alternarFavorito.isPending}
            onClick={() => alternarFavorito.mutate({ productoId, esFavorito })}
            className={`boton-chico ${esFavorito ? CLASE_FAVORITO_ACTIVO : ''}`}
          >
            {esFavorito ? 'Guardado' : 'Guardar'}
          </button>
        )}
        {BOTONES_PANEL.map(({ panel, etiqueta }) => (
          <button
            key={panel}
            type="button"
            aria-expanded={panelAbierto === panel}
            onClick={() => alternarPanel(panel)}
            className="boton-chico"
          >
            {etiqueta}
          </button>
        ))}
      </div>

      {alternarFavorito.isError && (
        <p className="mt-2 text-sm font-semibold text-alerta" role="alert">
          {mensajeDeError(alternarFavorito.error, MENSAJE_ERROR_FAVORITOS)}
        </p>
      )}
      {panelAbierto === 'lista' && <PanelAgregarALista productoId={productoId} alCerrar={cerrarPanel} />}
      {panelAbierto === 'alerta' && <PanelAlerta productoId={productoId} precio={precio} alCerrar={cerrarPanel} />}
    </div>
  )
}
