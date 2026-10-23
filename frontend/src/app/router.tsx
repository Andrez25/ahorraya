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

const cargarAlEntrar = (importar: () => Promise<{ default: ComponentType }>) => async () => ({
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
      { path: 'historial/:id', lazy: cargarAlEntrar(() => import('../paginas/Historial')) },
      { path: 'ingresar', lazy: cargarAlEntrar(() => import('../paginas/Ingresar')) },
      { path: 'registro', lazy: cargarAlEntrar(() => import('../paginas/Registro')) },
      { path: 'recuperar', lazy: cargarAlEntrar(() => import('../paginas/Recuperar')) },
      { path: 'restablecer-contrasena', lazy: cargarAlEntrar(() => import('../paginas/Restablecer')) },
      { path: 'privacidad', lazy: cargarAlEntrar(() => import('../paginas/Privacidad')) },
      { path: 'cuenta-eliminada', lazy: cargarAlEntrar(() => import('../paginas/CuentaEliminada')) },
      {
        element: <RutaPrivada />,
        children: [
          { path: 'cuenta', lazy: cargarAlEntrar(() => import('../paginas/Cuenta')) },
          { path: 'favoritos', lazy: cargarAlEntrar(() => import('../paginas/Favoritos')) },
          { path: 'listas', lazy: cargarAlEntrar(() => import('../paginas/Listas')) },
          { path: 'listas/:id', lazy: cargarAlEntrar(() => import('../paginas/ListaDetalle')) },
          { path: 'alertas', lazy: cargarAlEntrar(() => import('../paginas/Alertas')) },
          {
            path: 'admin',
            element: <RutaAdministrador />,
            children: [
              {
                lazy: cargarAlEntrar(() => import('../paginas/admin/PanelAdmin')),
                children: [
                  { index: true, lazy: cargarAlEntrar(() => import('../paginas/admin/Resumen')) },
                  { path: 'tiendas', lazy: cargarAlEntrar(() => import('../paginas/admin/Tiendas')) },
                  { path: 'terminos', lazy: cargarAlEntrar(() => import('../paginas/admin/Terminos')) },
                  { path: 'scraper', lazy: cargarAlEntrar(() => import('../paginas/admin/Scraper')) },
                  { path: 'usuarios', lazy: cargarAlEntrar(() => import('../paginas/admin/Usuarios')) },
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
