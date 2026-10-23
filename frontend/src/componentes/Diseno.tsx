import { Link, NavLink, Outlet, useLocation } from 'react-router'
import { useSesion } from '../auth/useSesion'
import CambiarTema from './CambiarTema'
import { IconoCampana, IconoCorazon, IconoEscudo, IconoInicio, IconoLista, IconoUsuario } from './Iconos'
import Marca from './Marca'

interface Elemento {
  a: string
  texto: string
  Icono: (props: { className?: string }) => React.ReactElement
  fin?: boolean
  alFinal?: boolean
}

export default function Diseno() {
  const { estado, usuario } = useSesion()
  const { pathname } = useLocation()

  const elementos: Elemento[] = [{ a: '/', texto: 'Inicio', Icono: IconoInicio, fin: true }]
  if (estado === 'autenticado') {
    elementos.push(
      { a: '/favoritos', texto: 'Favoritos', Icono: IconoCorazon },
      { a: '/listas', texto: 'Listas', Icono: IconoLista },
      { a: '/alertas', texto: 'Alertas', Icono: IconoCampana },
    )
    if (usuario?.rol === 'administrador') elementos.push({ a: '/admin', texto: 'Admin', Icono: IconoEscudo })
    elementos.push({ a: '/cuenta', texto: 'Mi cuenta', Icono: IconoUsuario, alFinal: true })
  }
  if (estado === 'anonimo') elementos.push({ a: '/ingresar', texto: 'Ingresar', Icono: IconoUsuario, alFinal: true })

  return (
    <div className="flex min-h-screen flex-col md:pl-24">
      <a
        href="#contenido"
        className="sr-only focus:not-sr-only focus:absolute focus:left-4 focus:top-4 focus:z-30 focus:rounded-full focus:bg-primario focus:px-4 focus:py-2 focus:text-sobre-primario"
      >
        Saltar al contenido
      </a>

      <nav
        aria-label="Cuenta"
        className="fixed inset-x-3 bottom-3 z-20 flex items-center justify-around gap-1 rounded-full bg-barra-lateral p-1.5 shadow-[var(--sombra-grande)] md:inset-x-auto md:inset-y-0 md:bottom-0 md:left-0 md:w-24 md:flex-col md:justify-start md:gap-1 md:rounded-none md:px-0 md:py-6 md:shadow-none"
      >
        {elementos.map(({ a, texto, Icono, fin, alFinal }) => (
          <NavLink
            key={a}
            to={a}
            end={fin}
            aria-label={texto}
            title={texto}
            className={({ isActive }) =>
              `relative grid h-12 w-12 place-items-center rounded-[20px] text-barra-lateral-fg transition hover:text-barra-lateral-fg-activo md:h-auto md:w-full md:grid-rows-[auto_auto] md:gap-1.5 md:rounded-none md:border-l-2 md:border-transparent md:py-3 md:text-[10px] md:font-semibold md:uppercase md:tracking-wider ${isActive ? 'text-barra-lateral-fg-activo md:border-ahorro' : ''} ${alFinal ? 'md:mt-auto' : ''}`
            }
          >
            {({ isActive }) => (
              <>
                <Icono />
                <span className="hidden md:block">{texto}</span>
                {isActive && (
                  <span className="absolute bottom-1 left-1/2 h-1 w-1 -translate-x-1/2 rounded-full bg-ahorro md:hidden" />
                )}
              </>
            )}
          </NavLink>
        ))}
      </nav>

      <header className="mx-auto flex w-full max-w-5xl items-center justify-between px-5 py-4">
        {pathname === '/' ? (
          <span />
        ) : (
          <Link to="/" aria-label="AhorraYa, ir al inicio">
            <Marca />
          </Link>
        )}
        <CambiarTema />
      </header>

      <main id="contenido" className="mx-auto w-full max-w-5xl flex-1 px-5 pb-28 md:pb-16">
        <Outlet />
      </main>

      <footer className="bg-black text-white/85">
        <div className="mx-auto max-w-5xl px-5 pb-24 pt-10 text-xs leading-relaxed md:pb-10">
          <p className="max-w-3xl">
            Los precios son de referencia: se toman de la tienda en línea de cada supermercado, sin ciudad seleccionada,
            y pueden ser distintos a los de la tienda física o a los de tu ciudad. Confirma siempre el precio final en
            la tienda. AhorraYa no está afiliado a ninguna de las tiendas.
          </p>
          <p className="mt-3">
            <Link to="/privacidad" className="text-sm text-white underline underline-offset-2">
              Política de privacidad
            </Link>
          </p>
        </div>
      </footer>
    </div>
  )
}
