export interface OpcionSelector {
  valor: string
  texto: string
}

interface Props {
  id: string
  etiqueta: string
  valor: string
  opciones: OpcionSelector[]
  alCambiar: (valor: string) => void
}

export default function Selector({ id, etiqueta, valor, opciones, alCambiar }: Props) {
  return (
    <div>
      <label htmlFor={id} className="mb-1 block text-sm font-semibold">
        {etiqueta}
      </label>
      <select id={id} value={valor} onChange={(evento) => alCambiar(evento.target.value)} className="campo campo-chico">
        {opciones.map((opcion) => (
          <option key={opcion.valor} value={opcion.valor}>
            {opcion.texto}
          </option>
        ))}
      </select>
    </div>
  )
}
