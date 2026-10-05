import { NavLink } from 'react-router'

interface Props {
  q: string
}

const base = 'inline-flex items-center rounded-full px-4 py-2 font-semibold transition'

function clase({ isActive }: { isActive: boolean }): string {
  return isActive ? `${base} bg-tinta text-papel` : `${base} border border-borde bg-superficie text-tinta-suave hover:text-tinta`
}

export default function PestanasBusqueda({ q }: Props) {
  const busqueda = `?${new URLSearchParams({ q }).toString()}`

  return (
    <nav aria-label="Tipo de comparación" className="mt-5 flex flex-wrap gap-2">
      <NavLink to={{ pathname: '/buscar', search: busqueda }} className={clase}>
        Todos los precios
      </NavLink>
      <NavLink to={{ pathname: '/comparar', search: busqueda }} className={clase}>
        Mismo producto en varias tiendas
      </NavLink>
    </nav>
  )
}
