import { useTiendasAdmin } from '../../api/admin'
import FormularioTienda from '../../componentes/admin/FormularioTienda'
import AvisoError from '../../componentes/AvisoError'
import { mensajeDeError } from '../../lib/errores'

export default function Tiendas() {
  const consulta = useTiendasAdmin()

  if (consulta.isPending) {
    return (
      <p className="text-lg text-tinta-suave" role="status">
        Cargando las tiendas…
      </p>
    )
  }
  if (consulta.isError) {
    return <AvisoError titulo="No pudimos traer las tiendas" mensaje={mensajeDeError(consulta.error, 'Inténtalo de nuevo.')} />
  }

  return (
    <ul className="lista-tarjetas">
      {consulta.data.datos.map((tienda) => (
        <FormularioTienda key={tienda.codigo} tienda={tienda} />
      ))}
    </ul>
  )
}
