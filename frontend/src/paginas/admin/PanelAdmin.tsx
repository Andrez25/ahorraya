import { NavLink, Outlet } from 'react-router'

const secciones = [
  { ruta: '/admin', texto: 'Resumen', exacta: true },
  { ruta: '/admin/tiendas', texto: 'Tiendas', exacta: false },
  { ruta: '/admin/terminos', texto: 'Términos', exacta: false },
  { ruta: '/admin/scraper', texto: 'Scraper', exacta: false },
  { ruta: '/admin/usuarios', texto: 'Usuarios', exacta: false },
]

const base = 'inline-block py-2 font-semibold underline-offset-8'

function clase({ isActive }: { isActive: boolean }): string {
  return isActive ? `${base} underline decoration-marcador decoration-4` : `${base} text-tinta-suave hover:text-tinta`
}

export default function PanelAdmin() {
  return (
    <section className="pt-10">
      <h1 className="text-4xl font-extrabold tracking-tight">Administración</h1>

      <nav aria-label="Secciones de administración" className="mt-5 flex flex-wrap gap-x-8 border-b border-dashed border-borde">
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
