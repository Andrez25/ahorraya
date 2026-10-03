import { createBrowserRouter } from 'react-router'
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
      {
        element: <RutaPrivada />,
        children: [
          { path: 'cuenta', element: <Cuenta /> },
          { path: 'favoritos', element: <Favoritos /> },
          { path: 'listas', element: <Listas /> },
          { path: 'listas/:id', element: <ListaDetalle /> },
          { path: 'alertas', element: <Alertas /> },
        ],
      },
      { path: '*', element: <NoEncontrada /> },
    ],
  },
])
