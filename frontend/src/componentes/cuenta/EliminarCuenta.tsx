import { useState } from 'react'
import type { FormEvent } from 'react'
import { useNavigate } from 'react-router'
import { useEliminarCuenta } from '../../api/cuenta'
import { useSesion } from '../../auth/useSesion'
import { mensajeDeError } from '../../lib/errores'
import { LONGITUD_MAXIMA_CONTRASENA } from '../../lib/validacion'
import AvisoError from '../AvisoError'
import Campo from '../Campo'

const MENSAJE_FALTA_CONTRASENA = 'Escribe tu contraseña para confirmar.'

export default function EliminarCuenta() {
  const { cerrarSesion } = useSesion()
  const navegar = useNavigate()
  const eliminar = useEliminarCuenta()
  const [confirmando, setConfirmando] = useState(false)
  const [contrasena, setContrasena] = useState('')
  const [faltaContrasena, setFaltaContrasena] = useState(false)

  function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    eliminar.reset()

    const estaVacia = contrasena.length === 0
    setFaltaContrasena(estaVacia)
    if (estaVacia) return

    eliminar.mutate(contrasena, { onSuccess: () => void salirDeCuentaEliminada() })
  }

  async function salirDeCuentaEliminada() {
    await navegar('/cuenta-eliminada', { replace: true })
    await cerrarSesion()
  }

  function cancelar() {
    setConfirmando(false)
    setContrasena('')
    setFaltaContrasena(false)
    eliminar.reset()
  }

  const falla = faltaContrasena
    ? MENSAJE_FALTA_CONTRASENA
    : eliminar.isError
      ? mensajeDeError(eliminar.error, 'No pudimos eliminar tu cuenta.')
      : null

  return (
    <section className="mt-14 border-t border-borde pt-8">
      <h2 className="text-2xl font-semibold">Eliminar mi cuenta</h2>
      <p className="mt-3 max-w-xl text-tinta-suave">
        Borra tu cuenta y todos tus datos: favoritos, listas, alertas y sesiones. No se puede deshacer.
      </p>

      {!confirmando && (
        <button type="button" onClick={() => setConfirmando(true)} className="mt-5 boton-peligro">
          Eliminar mi cuenta
        </button>
      )}

      {confirmando && (
        <form onSubmit={enviar} noValidate className="mt-5 flex max-w-md flex-col gap-4">
          <Campo
            id="contrasena-borrado"
            etiqueta="Escribe tu contraseña para confirmar"
            tipo="password"
            valor={contrasena}
            alCambiar={setContrasena}
            autocompletar="current-password"
            maxLength={LONGITUD_MAXIMA_CONTRASENA}
          />
          {falla && <AvisoError titulo="No pudimos eliminar tu cuenta" mensaje={falla} />}
          <div className="flex flex-wrap gap-3">
            <button type="submit" disabled={eliminar.isPending} className="hover:opacity-90 boton-peligro-lleno">
              {eliminar.isPending ? 'Eliminando…' : 'Sí, eliminar definitivamente'}
            </button>
            <button type="button" onClick={cancelar} className="px-3 py-3 underline underline-offset-4">
              Cancelar
            </button>
          </div>
        </form>
      )}
    </section>
  )
}
