import { NavLink, Outlet } from 'react-router'

const secciones = [
  { ruta: '/admin', texto: 'Resumen', exacta: true },
  { ruta: '/admin/tiendas', texto: 'Tiendas', exacta: false },
  { ruta: '/admin/terminos', texto: 'Términos', exacta: false },
  { ruta: '/admin/scraper', texto: 'Scraper', exacta: false },
  { ruta: '/admin/usuarios', texto: 'Usuarios', exacta: false },
]

const base = 'inline-flex items-center rounded-full px-4 py-2 font-semibold transition'

function clase({ isActive }: { isActive: boolean }): string {
  return isActive ? `${base} bg-tinta text-papel` : `${base} border border-borde bg-superficie text-tinta-suave hover:text-tinta`
}

export default function PanelAdmin() {
  return (
    <section className="pt-10">
      <h1 className="text-4xl font-semibold tracking-tight">Administración</h1>

      <nav aria-label="Secciones de administración" className="mt-5 flex flex-wrap gap-2">
        {secciones.map((seccion) => (
          <NavLink key={seccion.ruta} to={seccion.ruta} end={seccion.exacta} className={clase}>
            {seccion.texto}
          </NavLink>
        ))}
      </nav>

      <div className="mt-8">
        <Outlet />
      </div>
    </section>
  )
}
