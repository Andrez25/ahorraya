import { Link } from 'react-router'
import { useSesion } from '../auth/useSesion'

export default function AvisoIngresar() {
  const { estado } = useSesion()
  if (estado !== 'anonimo') return null

  return (
    <p className="mt-5 text-tinta-suave">
      <Link to="/ingresar" className="font-semibold text-tinta underline underline-offset-4">
        Ingresa
      </Link>{' '}
      para guardar productos, armar listas de mercado y recibir alertas cuando bajen de precio.
    </p>
  )
}
