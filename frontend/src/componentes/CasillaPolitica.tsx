interface Props {
  acepta: boolean
  alCambiar: (acepta: boolean) => void
  error: string | null
}

export default function CasillaPolitica({ acepta, alCambiar, error }: Props) {
  return (
    <div>
      <label className="flex items-start gap-3">
        <input
          type="checkbox"
          checked={acepta}
          onChange={(evento) => alCambiar(evento.target.checked)}
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? 'politica-error' : undefined}
          className="mt-1 h-5 w-5 shrink-0 accent-tinta"
        />
        <span>
          Acepto la{' '}
          <a href="/privacidad" target="_blank" rel="noopener noreferrer" className="font-semibold underline underline-offset-2">
            Política de tratamiento de datos personales
          </a>{' '}
          y autorizo el tratamiento de mis datos para las finalidades que allí se describen.
        </span>
      </label>
      {error && (
        <p id="politica-error" className="mt-1 text-sm font-semibold text-alerta">
          {error}
        </p>
      )}
    </div>
  )
}
