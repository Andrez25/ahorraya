import type { PerfilUsuario } from '../../api/tipos'

const formatoFecha = new Intl.DateTimeFormat('es-CO', { day: 'numeric', month: 'long', year: 'numeric' })

interface Props {
  usuario: PerfilUsuario
}

export default function DatosCuenta({ usuario }: Props) {
  return (
    <dl className="mt-6 tarjeta grid grid-cols-[auto_minmax(0,1fr)] gap-x-6 gap-y-2 p-5">
      <dt className="text-tinta-suave">Correo</dt>
      <dd className="break-words font-semibold">{usuario.correo}</dd>
      <dt className="text-tinta-suave">Cuenta desde</dt>
      <dd className="font-semibold">{formatoFecha.format(new Date(usuario.creado_en))}</dd>
      {usuario.rol === 'administrador' && (
        <>
          <dt className="text-tinta-suave">Rol</dt>
          <dd className="font-semibold">Administrador</dd>
        </>
      )}
    </dl>
  )
}
