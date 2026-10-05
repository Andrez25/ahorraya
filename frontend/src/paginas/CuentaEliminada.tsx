import { Link } from 'react-router'

export default function CuentaEliminada() {
  return (
    <section className="max-w-md pt-10">
      <h1 className="text-4xl font-extrabold tracking-tight">Tu cuenta fue eliminada</h1>
      <p className="mt-4 text-lg" role="status">
        Borramos tus datos personales, favoritos, listas, alertas y sesiones.
      </p>
      <p className="mt-3 text-tinta-suave">Gracias por haber usado AhorraYa. Puedes seguir buscando precios sin cuenta.</p>
      <Link to="/" className="mt-8 inline-block bg-tinta px-6 py-3 font-bold text-papel hover:bg-tinta/90">
        Ir al inicio
      </Link>
    </section>
  )
}
