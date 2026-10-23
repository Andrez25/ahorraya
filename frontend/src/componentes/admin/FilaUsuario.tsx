import { useState } from 'react'
import { useCambiarRol, useDesbloquear } from '../../api/admin'
import type { UsuarioAdmin } from '../../api/tipos'
import { mensajeDeError } from '../../lib/errores'
import { fechaHora } from '../../lib/formato'

interface Props {
  usuario: UsuarioAdmin
  esYo: boolean
}

function estaBloqueado(usuario: UsuarioAdmin): boolean {
  return usuario.bloqueado_hasta !== null && new Date(usuario.bloqueado_hasta).getTime() > Date.now()
}

export default function FilaUsuario({ usuario, esYo }: Props) {
  const cambiarRol = useCambiarRol()
  const desbloquear = useDesbloquear()
  const [confirmando, setConfirmando] = useState(false)
  const estaOcupado = cambiarRol.isPending || desbloquear.isPending
  const esAdministrador = usuario.rol === 'administrador'
  const siguienteRol = esAdministrador ? 'usuario' : 'administrador'

  function confirmar() {
    cambiarRol.mutate({ id: usuario.id, rol: siguienteRol }, { onSettled: () => setConfirmando(false) })
  }

  return (
    <li className="tarjeta-fila">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <p className="break-words text-lg font-semibold">
          {usuario.nombre}
          {esYo && <span className="ml-2 text-sm text-tinta-suave">(tú)</span>}
        </p>
        <p className={esAdministrador ? 'font-semibold' : 'text-tinta-suave'}>{esAdministrador ? 'Administrador' : 'Usuario'}</p>
      </div>
      <p className="break-words text-sm text-tinta-suave">{usuario.correo}</p>
      <p className="text-sm text-tinta-suave">
        Se registró {fechaHora(usuario.creado_en)}
        {usuario.ultimo_acceso ? ` · último acceso ${fechaHora(usuario.ultimo_acceso)}` : ''}
      </p>
      {estaBloqueado(usuario) && usuario.bloqueado_hasta && (
        <p className="text-sm font-semibold text-alerta">Bloqueado hasta {fechaHora(usuario.bloqueado_hasta)}</p>
      )}

      <div className="mt-2 flex flex-wrap items-center gap-4">
        {confirmando ? (
          <span className="flex items-center gap-3" role="alert">
            <span className="text-sm font-semibold">
              {esAdministrador ? '¿Quitarle el rol de administrador?' : '¿Darle el rol de administrador?'}
            </span>
            <button
              type="button"
              disabled={estaOcupado}
              onClick={confirmar}
              className="text-sm boton"
            >
              Sí
            </button>
            <button type="button" onClick={() => setConfirmando(false)} className="text-sm underline underline-offset-2">
              No
            </button>
          </span>
        ) : (
          <button
            type="button"
            disabled={estaOcupado || esYo}
            onClick={() => setConfirmando(true)}
            title={esYo ? 'No puedes cambiar tu propio rol' : undefined}
            className="boton-chico"
          >
            {esAdministrador ? 'Quitar rol de administrador' : 'Hacer administrador'}
          </button>
        )}

        {estaBloqueado(usuario) && (
          <button
            type="button"
            disabled={estaOcupado}
            onClick={() => desbloquear.mutate(usuario.id)}
            className="boton-chico"
          >
            Desbloquear
          </button>
        )}
      </div>

      {(cambiarRol.isError || desbloquear.isError) && (
        <p className="mt-2 text-sm font-semibold text-alerta" role="alert">
          {mensajeDeError(cambiarRol.error ?? desbloquear.error, 'No pudimos actualizar al usuario.')}
        </p>
      )}
    </li>
  )
}
