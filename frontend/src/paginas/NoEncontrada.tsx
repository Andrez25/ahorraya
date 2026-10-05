import { Link } from 'react-router'

export default function NoEncontrada() {
  return (
    <section className="pt-16">
      <h1 className="text-4xl font-semibold tracking-tight">Esta página no existe</h1>
      <p className="mt-4 max-w-md text-lg text-tinta-suave">
        Puede que el enlace esté mal escrito o que la página ya no esté disponible.
      </p>
      <Link to="/" className="mt-8 boton">
        Volver al inicio
      </Link>
    </section>
  )
}
