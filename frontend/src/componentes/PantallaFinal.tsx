import type { ReactNode } from 'react'
import { Link } from 'react-router'

interface Props {
  titulo: string
  children: ReactNode
  destino: string
  textoEnlace: string
  enlaceComoBoton?: boolean
}

export default function PantallaFinal({ titulo, children, destino, textoEnlace, enlaceComoBoton = false }: Props) {
  return (
    <section className="mx-auto max-w-md pt-10">
      <h1 className="text-4xl font-semibold tracking-tight">{titulo}</h1>
      {children}
      <Link to={destino} className={enlaceComoBoton ? 'mt-8 boton' : 'mt-8 inline-block underline underline-offset-4'}>
        {textoEnlace}
      </Link>
    </section>
  )
}
