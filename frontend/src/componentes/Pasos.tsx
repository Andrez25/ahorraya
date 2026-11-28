interface Props {
  actual: 1 | 2 | 3
}

const PASOS = ['Busca', 'Compara', 'Ahorra'] as const

export default function Pasos({ actual }: Props) {
  return (
    <ol aria-label="Pasos para ahorrar" className="flex items-center gap-1.5 overflow-x-auto text-sm font-semibold sm:gap-2">
      {PASOS.map((paso, indice) => {
        const numero = indice + 1
        const esActual = numero === actual
        const hecho = numero < actual
        return (
          <li
            key={paso}
            aria-current={esActual ? 'step' : undefined}
            className={`inline-flex min-h-9 shrink-0 items-center gap-1.5 rounded-full px-3 sm:gap-2 sm:px-3.5 ${esActual ? 'bg-marcador text-sobre-marcador' : hecho ? 'bg-superficie text-tinta' : 'bg-superficie text-tinta-suave'} border border-borde`}
          >
            <span
              className={`grid h-6 w-6 place-items-center rounded-full text-xs ${esActual ? 'bg-sobre-marcador text-marcador' : 'bg-papel text-tinta'}`}
            >
              {hecho ? '✓' : numero}
            </span>
            {paso}
          </li>
        )
      })}
    </ol>
  )
}
