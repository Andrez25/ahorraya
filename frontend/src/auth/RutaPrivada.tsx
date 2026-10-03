import { Navigate, Outlet, useLocation } from 'react-router'
import { useSesion } from './useSesion'

export default function RutaPrivada() {
  const { estado } = useSesion()
  const ubicacion = useLocation()

  if (estado === 'cargando') {
    return (
      <p className="pt-10 text-lg text-tinta-suave" role="status">
        Cargando tu cuenta…
      </p>
    )
  }

  if (estado === 'anonimo') {
    return <Navigate to="/ingresar" replace state={{ desde: ubicacion.pathname + ubicacion.search }} />
  }

  return <Outlet />
}
