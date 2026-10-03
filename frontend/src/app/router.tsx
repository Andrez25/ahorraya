import { createBrowserRouter } from 'react-router'
import Diseno from '../componentes/Diseno'
import Inicio from '../paginas/Inicio'
import Resultados from '../paginas/Resultados'
import NoEncontrada from '../paginas/NoEncontrada'

export const router = createBrowserRouter([
  {
    element: <Diseno />,
    children: [
      { index: true, element: <Inicio /> },
      { path: 'buscar', element: <Resultados /> },
      { path: '*', element: <NoEncontrada /> },
    ],
  },
])
