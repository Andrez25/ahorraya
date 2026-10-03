import { NavLink } from 'react-router'

interface Props {
  q: string
}

const base = 'inline-block py-2 font-semibold underline-offset-8'

function clase({ isActive }: { isActive: boolean }): string {
  return isActive ? `${base} underline decoration-marcador decoration-4` : `${base} text-tinta-suave hover:text-tinta`
}

export default function PestanasBusqueda({ q }: Props) {
  const busqueda = `?${new URLSearchParams({ q }).toString()}`

  return (
    <nav aria-label="Tipo de comparación" className="mt-5 flex flex-wrap gap-x-8 border-b border-dashed border-borde">
      <NavLink to={{ pathname: '/buscar', search: busqueda }} className={clase}>
        Todos los precios
      </NavLink>
      <NavLink to={{ pathname: '/comparar', search: busqueda }} className={clase}>
        Mismo producto en varias tiendas
      </NavLink>
    </nav>
  )
}
