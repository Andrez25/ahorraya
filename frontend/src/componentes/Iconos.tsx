interface Props {
  className?: string
}

function Base({ className = 'h-6 w-6', children }: Props & { children: React.ReactNode }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.6"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className={className}
    >
      {children}
    </svg>
  )
}

export function IconoInicio({ className }: Props) {
  return (
    <Base className={className}>
      <path d="M3 11l9-7 9 7v9a1 1 0 0 1-1 1h-5v-6H9v6H4a1 1 0 0 1-1-1z" />
    </Base>
  )
}

export function IconoCorazon({ className }: Props) {
  return (
    <Base className={className}>
      <path d="M12 20s-7-4.5-7-10a4 4 0 0 1 7-2.5A4 4 0 0 1 19 10c0 5.5-7 10-7 10z" />
    </Base>
  )
}

export function IconoLista({ className }: Props) {
  return (
    <Base className={className}>
      <path d="M9 6h11M9 12h11M9 18h11M4 6h.01M4 12h.01M4 18h.01" />
    </Base>
  )
}

export function IconoCampana({ className }: Props) {
  return (
    <Base className={className}>
      <path d="M6 17V11a6 6 0 0 1 12 0v6l1.5 2h-15zM10 21h4" />
    </Base>
  )
}

export function IconoUsuario({ className }: Props) {
  return (
    <Base className={className}>
      <circle cx="12" cy="8" r="4" />
      <path d="M4 21c1-4 4-6 8-6s7 2 8 6" />
    </Base>
  )
}

export function IconoEscudo({ className }: Props) {
  return (
    <Base className={className}>
      <path d="M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6z" />
    </Base>
  )
}

export function IconoSol({ className }: Props) {
  return (
    <Base className={className}>
      <circle cx="12" cy="12" r="4" />
      <path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41" />
    </Base>
  )
}

export function IconoLuna({ className }: Props) {
  return (
    <Base className={className}>
      <path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z" />
    </Base>
  )
}

export function IconoFlecha({ className }: Props) {
  return (
    <Base className={className}>
      <path d="M5 12h14M13 6l6 6-6 6" />
    </Base>
  )
}

export function IconoChevron({ className }: Props) {
  return (
    <Base className={className}>
      <path d="M9 6l6 6-6 6" />
    </Base>
  )
}
