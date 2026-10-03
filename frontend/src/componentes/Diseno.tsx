import { Link, Outlet } from 'react-router'
import { useSesion } from '../auth/useSesion'

export default function Diseno() {
  const { estado } = useSesion()

  return (
    <div className="flex min-h-screen flex-col">
      <a
        href="#contenido"
        className="sr-only focus:not-sr-only focus:absolute focus:left-4 focus:top-4 focus:bg-marcador focus:px-3 focus:py-2"
      >
        Saltar al contenido
      </a>

      <header className="mx-auto flex w-full max-w-4xl items-center justify-between px-5 py-5">
        <Link to="/" className="text-2xl font-extrabold tracking-tight">
          AhorraYa
        </Link>

        <nav aria-label="Cuenta" className="font-semibold">
          {estado === 'autenticado' && (
            <Link to="/cuenta" className="underline decoration-marcador decoration-4 underline-offset-4">
              Mi cuenta
            </Link>
          )}
          {estado === 'anonimo' && (
            <Link to="/ingresar" className="border-2 border-tinta px-4 py-2 hover:bg-tinta hover:text-papel">
              Ingresar
            </Link>
          )}
        </nav>
      </header>

      <main id="contenido" className="mx-auto w-full max-w-4xl flex-1 px-5 pb-16">
        <Outlet />
      </main>

      <footer className="border-t border-dashed border-borde">
        <p className="mx-auto max-w-4xl px-5 py-6 text-sm text-tinta-suave">
          Los precios son de referencia y se toman de los sitios públicos de cada tienda; pueden cambiar en cualquier
          momento. AhorraYa no está afiliado a ninguna de las tiendas.
        </p>
      </footer>
    </div>
  )
}
