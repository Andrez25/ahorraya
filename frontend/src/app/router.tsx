import { createBrowserRouter } from 'react-router'
import type { ComponentType } from 'react'
import RutaAdministrador from '../auth/RutaAdministrador'
import RutaPrivada from '../auth/RutaPrivada'
import CargandoPagina from '../componentes/CargandoPagina'
import Diseno from '../componentes/Diseno'
import Inicio from '../paginas/Inicio'
import Resultados from '../paginas/Resultados'
import Comparar from '../paginas/Comparar'
import NoEncontrada from '../paginas/NoEncontrada'
import ErrorInesperado from '../paginas/ErrorInesperado'

// Las páginas de búsqueda van en el paquete inicial; el resto (cuenta, historial con
// recharts, administración) se descarga al entrar a su ruta para aligerar la primera carga.
const diferida = (importar: () => Promise<{ default: ComponentType }>) => async () => ({
  Component: (await importar()).default,
})

export const router = createBrowserRouter([
  {
    element: <Diseno />,
    errorElement: <ErrorInesperado />,
    hydrateFallbackElement: <CargandoPagina />,
    children: [
      { index: true, element: <Inicio /> },
      { path: 'buscar', element: <Resultados /> },
      { path: 'comparar', element: <Comparar /> },
      { path: 'historial/:id', lazy: diferida(() => import('../paginas/Historial')) },
      { path: 'ingresar', lazy: diferida(() => import('../paginas/Ingresar')) },
      { path: 'registro', lazy: diferida(() => import('../paginas/Registro')) },
      { path: 'recuperar', lazy: diferida(() => import('../paginas/Recuperar')) },
      { path: 'restablecer-contrasena', lazy: diferida(() => import('../paginas/Restablecer')) },
      { path: 'privacidad', lazy: diferida(() => import('../paginas/Privacidad')) },
      { path: 'cuenta-eliminada', lazy: diferida(() => import('../paginas/CuentaEliminada')) },
      {
        element: <RutaPrivada />,
        children: [
          { path: 'cuenta', lazy: diferida(() => import('../paginas/Cuenta')) },
          { path: 'favoritos', lazy: diferida(() => import('../paginas/Favoritos')) },
          { path: 'listas', lazy: diferida(() => import('../paginas/Listas')) },
          { path: 'listas/:id', lazy: diferida(() => import('../paginas/ListaDetalle')) },
          { path: 'alertas', lazy: diferida(() => import('../paginas/Alertas')) },
          {
            path: 'admin',
            element: <RutaAdministrador />,
            children: [
              {
                lazy: diferida(() => import('../paginas/admin/PanelAdmin')),
                children: [
                  { index: true, lazy: diferida(() => import('../paginas/admin/Resumen')) },
                  { path: 'tiendas', lazy: diferida(() => import('../paginas/admin/Tiendas')) },
                  { path: 'terminos', lazy: diferida(() => import('../paginas/admin/Terminos')) },
                  { path: 'scraper', lazy: diferida(() => import('../paginas/admin/Scraper')) },
                  { path: 'usuarios', lazy: diferida(() => import('../paginas/admin/Usuarios')) },
                ],
              },
            ],
          },
        ],
      },
      { path: '*', element: <NoEncontrada /> },
    ],
  },
])
