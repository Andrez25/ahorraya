import { Link, Outlet } from 'react-router'
import { useSesion } from './useSesion'

export default function RutaAdministrador() {
  const { usuario } = useSesion()

  if (usuario?.rol !== 'administrador') {
    return (
      <section className="max-w-md pt-10">
        <h1 className="text-4xl font-semibold tracking-tight">Sin permiso</h1>
        <p className="mt-4 text-lg text-tinta-suave">Esta sección es solo para administradores.</p>
        <Link to="/" className="mt-8 boton">
          Ir al inicio
        </Link>
      </section>
    )
  }

  return <Outlet />
}
