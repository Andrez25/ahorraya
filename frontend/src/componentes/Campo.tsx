interface Props {
  id: string
  etiqueta: string
  valor: string
  alCambiar: (valor: string) => void
  tipo?: 'text' | 'email' | 'password'
  autocompletar?: string
  error?: string | null
  ayuda?: string
  maxLength?: number
}

export default function Campo({ id, etiqueta, valor, alCambiar, tipo = 'text', autocompletar, error, ayuda, maxLength }: Props) {
  const descripciones = [ayuda ? `${id}-ayuda` : null, error ? `${id}-error` : null].filter(Boolean).join(' ')

  return (
    <div>
      <label htmlFor={id} className="mb-1 block text-sm font-semibold">
        {etiqueta}
      </label>
      <input
        id={id}
        type={tipo}
        value={valor}
        onChange={(evento) => alCambiar(evento.target.value)}
        autoComplete={autocompletar}
        maxLength={maxLength}
        aria-invalid={error ? true : undefined}
        aria-describedby={descripciones || undefined}
        className={`w-full border-2 bg-transparent px-4 py-3 text-lg ${error ? 'border-alerta' : 'border-tinta'}`}
      />
      {ayuda && (
        <p id={`${id}-ayuda`} className="mt-1 text-sm text-tinta-suave">
          {ayuda}
        </p>
      )}
      {error && (
        <p id={`${id}-error`} className="mt-1 text-sm font-semibold text-alerta">
          {error}
        </p>
      )}
    </div>
  )
}
