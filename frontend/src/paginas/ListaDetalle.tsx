import { Link, useParams } from 'react-router'
import { useLista } from '../api/cuenta'
import AvisoError from '../componentes/AvisoError'
import EliminarLista from '../componentes/lista/EliminarLista'
import ProductosDeLista from '../componentes/lista/ProductosDeLista'
import RenombrarLista from '../componentes/lista/RenombrarLista'
import { mensajeDeError } from '../lib/errores'

function esIdValido(id: number): boolean {
  return Number.isInteger(id) && id > 0
}

export default function ListaDetalle() {
  const { id } = useParams()
  const listaId = Number(id)
  const detalle = useLista(listaId)
  const lista = detalle.data?.datos.lista

  if (!esIdValido(listaId)) {
    return <p className="pt-10 text-lg">Este enlace no corresponde a ninguna lista.</p>
  }

  if (detalle.isPending) {
    return (
      <p className="pt-10 text-lg text-tinta-suave" role="status">
        Cargando tu lista…
      </p>
    )
  }

  if (detalle.isError || !lista) {
    return (
      <section className="pt-10">
        <AvisoError titulo="No pudimos abrir la lista" mensaje={mensajeDeError(detalle.error, 'La lista no existe.')} />
        <Link to="/listas" className="mt-4 inline-block underline underline-offset-4">
          Volver a mis listas
        </Link>
      </section>
    )
  }

  return (
    <section className="pt-10">
      <Link to="/listas" className="text-sm text-tinta-suave underline underline-offset-2 hover:text-tinta">
        Mis listas
      </Link>
      <h1 className="mt-3 text-4xl font-semibold leading-tight tracking-tight">{lista.nombre}</h1>

      <ProductosDeLista listaId={listaId} items={detalle.data.datos.items} />
      <RenombrarLista listaId={listaId} nombreGuardado={lista.nombre} />
      <EliminarLista listaId={listaId} />
    </section>
  )
}
