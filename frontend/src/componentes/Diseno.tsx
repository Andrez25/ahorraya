import { Link, NavLink, Outlet, useLocation, useSearchParams } from 'react-router'
import { useSesion } from '../auth/useSesion'
import AjustarLetra from './AjustarLetra'
import BuscadorSuperior from './BuscadorSuperior'
import CambiarTema from './CambiarTema'
import { IconoCampana, IconoCorazon, IconoEscudo, IconoInicio, IconoLista, IconoUsuario } from './Iconos'
import Marca from './Marca'
import Pasos from './Pasos'

interface Elemento {
  a: string
  texto: string
  Icono: (props: { className?: string }) => React.ReactElement
  fin?: boolean
}

function pasoDeRuta(ruta: string): 1 | 2 | 3 | null {
  if (ruta === '/') return 1
  if (ruta === '/buscar' || ruta === '/comparar' || ruta.startsWith('/historial/')) return 2
  if (ruta.startsWith('/listas/')) return 3
  return null
}

function claseEnlaceSuperior({ isActive }: { isActive: boolean }): string {
  return `inline-flex min-h-11 items-center gap-2 whitespace-nowrap rounded-full px-3.5 font-semibold transition ${isActive ? 'bg-papel text-tinta' : 'text-tinta-suave hover:text-tinta'}`
}

export default function Diseno() {
  const { estado, usuario } = useSesion()
  const { pathname } = useLocation()
  const [parametros] = useSearchParams()
  const enComparar = pathname === '/comparar'
  const textoBuscado = pathname === '/buscar' || enComparar ? (parametros.get('q') ?? '') : ''
  const mostrarBuscador = pathname !== '/'
  const paso = pasoDeRuta(pathname)
  const autenticado = estado === 'autenticado'

  const secciones: Elemento[] = [
    { a: '/', texto: 'Buscar', Icono: IconoInicio, fin: true },
    { a: '/listas', texto: 'Mi lista', Icono: IconoLista },
    { a: '/favoritos', texto: 'Favoritos', Icono: IconoCorazon },
    { a: '/alertas', texto: 'Alertas', Icono: IconoCampana },
  ]
  if (autenticado && usuario?.rol === 'administrador') {
    secciones.push({ a: '/admin', texto: 'Admin', Icono: IconoEscudo })
  }
  const cuenta: Elemento | null = autenticado
    ? { a: '/cuenta', texto: 'Mi cuenta', Icono: IconoUsuario }
    : estado === 'anonimo'
      ? { a: '/ingresar', texto: 'Ingresar', Icono: IconoUsuario }
      : null
  const movil = cuenta ? [...secciones, cuenta] : secciones

  return (
    <div className="flex min-h-screen flex-col">
      <a
        href="#contenido"
        className="sr-only focus:not-sr-only focus:absolute focus:left-4 focus:top-4 focus:z-30 focus:rounded-full focus:bg-primario focus:px-4 focus:py-2 focus:text-sobre-primario"
      >
        Saltar al contenido
      </a>

      <header className="sticky top-0 z-20 border-b border-borde bg-superficie/95 backdrop-blur">
        <div className="mx-auto flex w-full max-w-6xl items-center gap-4 px-5 py-3">
          <Link to="/" aria-label="AhorraYa, ir al inicio" className="shrink-0">
            <Marca />
          </Link>

          <nav aria-label="Secciones" className="ml-2 hidden shrink-0 items-center gap-0.5 md:flex">
            {secciones.map(({ a, texto, fin }) => (
              <NavLink key={a} to={a} end={fin} className={claseEnlaceSuperior}>
                {texto}
              </NavLink>
            ))}
          </nav>

          {mostrarBuscador && (
            <BuscadorSuperior
              key={`grande-${pathname}-${textoBuscado}`}
              id="buscador-superior"
              inicial={textoBuscado}
              enComparar={enComparar}
              className="ml-auto hidden min-w-0 flex-1 xl:flex xl:max-w-sm"
            />
          )}

          <div className={`flex items-center gap-2 ${mostrarBuscador ? 'ml-auto xl:ml-0' : 'ml-auto'}`}>
            <AjustarLetra />
            <CambiarTema />
            {cuenta && (
              <NavLink
                to={cuenta.a}
                className={({ isActive }) =>
                  `hidden min-h-11 shrink-0 items-center gap-2 whitespace-nowrap rounded-full px-5 font-semibold transition md:inline-flex ${isActive ? 'bg-tinta text-papel' : 'bg-marcador text-sobre-marcador hover:brightness-105'}`
                }
              >
                <cuenta.Icono className="h-5 w-5" />
                {cuenta.texto}
              </NavLink>
            )}
          </div>
        </div>
        {mostrarBuscador && (
          <div className="mx-auto w-full max-w-6xl px-5 pb-3 xl:hidden">
            <BuscadorSuperior
              key={`chico-${pathname}-${textoBuscado}`}
              id="buscador-superior-chico"
              inicial={textoBuscado}
              enComparar={enComparar}
              className="w-full"
            />
          </div>
        )}
      </header>

      <nav
        aria-label="Secciones en el celular"
        className="fixed inset-x-0 bottom-0 z-20 flex items-stretch justify-around border-t border-borde bg-superficie px-1 pb-[env(safe-area-inset-bottom)] shadow-[var(--sombra-grande)] md:hidden"
      >
        {movil.map(({ a, texto, Icono, fin }) => (
          <NavLink
            key={a}
            to={a}
            end={fin}
            className={({ isActive }) =>
              `flex min-h-16 flex-1 flex-col items-center justify-center gap-1 text-[0.72rem] font-semibold transition ${isActive ? 'text-tinta' : 'text-tinta-suave'}`
            }
          >
            {({ isActive }) => (
              <>
                <span
                  className={`grid h-8 w-12 place-items-center rounded-full ${isActive ? 'bg-marcador text-sobre-marcador' : ''}`}
                >
                  <Icono className="h-5 w-5" />
                </span>
                {texto}
              </>
            )}
          </NavLink>
        ))}
      </nav>

      <main id="contenido" className="mx-auto w-full max-w-6xl flex-1 px-5 pb-32 pt-6 md:pb-16">
        {paso && (
          <div className="mb-2">
            <Pasos actual={paso} />
          </div>
        )}
        <Outlet />
      </main>

      <footer className="border-t border-borde bg-superficie text-tinta-suave">
        <div className="mx-auto max-w-6xl px-5 pb-28 pt-8 text-sm leading-relaxed md:pb-8">
          <p className="max-w-3xl">
            Los precios son de referencia: se toman de la tienda en línea de cada supermercado, sin ciudad seleccionada,
            y pueden ser distintos a los de la tienda física o a los de tu ciudad. Confirma siempre el precio final en
            la tienda. AhorraYa no está afiliado a ninguna de las tiendas.
          </p>
          <p className="mt-3">
            <Link to="/privacidad" className="font-semibold text-tinta underline underline-offset-2">
              Política de privacidad
            </Link>
          </p>
        </div>
      </footer>
    </div>
  )
}
