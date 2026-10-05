import { createBrowserRouter } from 'react-router'
import RutaAdministrador from '../auth/RutaAdministrador'
import RutaPrivada from '../auth/RutaPrivada'
import Diseno from '../componentes/Diseno'
import Inicio from '../paginas/Inicio'
import Resultados from '../paginas/Resultados'
import Comparar from '../paginas/Comparar'
import Historial from '../paginas/Historial'
import Ingresar from '../paginas/Ingresar'
import Registro from '../paginas/Registro'
import Recuperar from '../paginas/Recuperar'
import Restablecer from '../paginas/Restablecer'
import Cuenta from '../paginas/Cuenta'
import Favoritos from '../paginas/Favoritos'
import Listas from '../paginas/Listas'
import ListaDetalle from '../paginas/ListaDetalle'
import Alertas from '../paginas/Alertas'
import PanelAdmin from '../paginas/admin/PanelAdmin'
import Resumen from '../paginas/admin/Resumen'
import Tiendas from '../paginas/admin/Tiendas'
import Terminos from '../paginas/admin/Terminos'
import Scraper from '../paginas/admin/Scraper'
import Usuarios from '../paginas/admin/Usuarios'
import Privacidad from '../paginas/Privacidad'
import CuentaEliminada from '../paginas/CuentaEliminada'
import NoEncontrada from '../paginas/NoEncontrada'
import ErrorInesperado from '../paginas/ErrorInesperado'

export const router = createBrowserRouter([
  {
    element: <Diseno />,
    errorElement: <ErrorInesperado />,
    children: [
      { index: true, element: <Inicio /> },
      { path: 'buscar', element: <Resultados /> },
      { path: 'comparar', element: <Comparar /> },
      { path: 'historial/:id', element: <Historial /> },
      { path: 'ingresar', element: <Ingresar /> },
      { path: 'registro', element: <Registro /> },
      { path: 'recuperar', element: <Recuperar /> },
      { path: 'restablecer-contrasena', element: <Restablecer /> },
      { path: 'privacidad', element: <Privacidad /> },
      { path: 'cuenta-eliminada', element: <CuentaEliminada /> },
      {
        element: <RutaPrivada />,
        children: [
          { path: 'cuenta', element: <Cuenta /> },
          { path: 'favoritos', element: <Favoritos /> },
          { path: 'listas', element: <Listas /> },
          { path: 'listas/:id', element: <ListaDetalle /> },
          { path: 'alertas', element: <Alertas /> },
          {
            path: 'admin',
            element: <RutaAdministrador />,
            children: [
              {
                element: <PanelAdmin />,
                children: [
                  { index: true, element: <Resumen /> },
                  { path: 'tiendas', element: <Tiendas /> },
                  { path: 'terminos', element: <Terminos /> },
                  { path: 'scraper', element: <Scraper /> },
                  { path: 'usuarios', element: <Usuarios /> },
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
