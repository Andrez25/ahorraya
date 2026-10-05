interface Props {
  pagina: number
  totalPaginas: number
  alCambiar: (pagina: number) => void
}

export default function Paginador({ pagina, totalPaginas, alCambiar }: Props) {
  if (totalPaginas <= 1) return null

  return (
    <nav className="mt-8 flex items-center justify-between" aria-label="Paginación">
      <button
        type="button"
        disabled={pagina <= 1}
        onClick={() => alCambiar(pagina - 1)}
        className="boton-secundario"
      >
        Anterior
      </button>
      <p className="text-sm tabular-nums text-tinta-suave">
        Página {pagina} de {totalPaginas}
      </p>
      <button
        type="button"
        disabled={pagina >= totalPaginas}
        onClick={() => alCambiar(pagina + 1)}
        className="boton-secundario"
      >
        Siguiente
      </button>
    </nav>
  )
}
