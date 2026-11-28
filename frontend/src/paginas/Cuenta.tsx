import { useNavigate } from 'react-router'
import { useSesion } from '../auth/useSesion'
import DatosCuenta from '../componentes/cuenta/DatosCuenta'
import EliminarCuenta from '../componentes/cuenta/EliminarCuenta'
import FormularioContrasena from '../componentes/cuenta/FormularioContrasena'
import FormularioNombre from '../componentes/cuenta/FormularioNombre'

export default function Cuenta() {
  const { usuario, cerrarSesion } = useSesion()
  const navegar = useNavigate()

  if (!usuario) return null

  async function salir() {
    await cerrarSesion()
    void navegar('/')
  }

  return (
    <section className="tarjeta mt-4 max-w-2xl px-6 py-8 sm:px-10">
      <h1 className="text-4xl font-bold tracking-tight">Mi cuenta</h1>
      <DatosCuenta usuario={usuario} />
      <FormularioNombre nombreInicial={usuario.nombre} />
      <FormularioContrasena />

      <div className="mt-14 border-t border-borde pt-6">
        <button type="button" onClick={() => void salir()} className="boton-secundario">
          Cerrar sesión
        </button>
      </div>
      <EliminarCuenta />
    </section>
  )
}
