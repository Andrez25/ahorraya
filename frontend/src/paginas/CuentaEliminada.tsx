import { Link } from 'react-router'

export default function CuentaEliminada() {
  return (
    <section className="tarjeta mt-4 max-w-lg px-6 py-8 sm:px-10">
      <h1 className="text-4xl font-bold tracking-tight">Tu cuenta fue eliminada</h1>
      <p className="mt-4 text-lg" role="status">
        Borramos tus datos personales, favoritos, listas, alertas y sesiones.
      </p>
      <p className="mt-3 text-tinta-suave">Gracias por haber usado AhorraYa. Puedes seguir buscando precios sin cuenta.</p>
      <Link to="/" className="mt-8 boton">
        Ir al inicio
      </Link>
    </section>
  )
}
