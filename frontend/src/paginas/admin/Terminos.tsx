import { useState } from 'react'
import type { FormEvent } from 'react'
import { useCrearTermino, useTerminos } from '../../api/admin'
import FilaTermino from '../../componentes/admin/FilaTermino'
import AvisoError from '../../componentes/AvisoError'
import Campo from '../../componentes/Campo'
import { mensajeDeError } from '../../lib/errores'
import { LONGITUD_MAXIMA_TERMINO, normalizarEspacios, validarTermino } from '../../lib/validacion'

export default function Terminos() {
  const consulta = useTerminos()
  const crear = useCrearTermino()
  const [texto, setTexto] = useState('')
  const [errorTexto, setErrorTexto] = useState<string | null>(null)

  function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()

    const problema = validarTermino(texto)
    setErrorTexto(problema)
    if (problema) return

    crear.mutate(normalizarEspacios(texto), { onSuccess: () => setTexto('') })
  }

  const datos = consulta.data?.datos ?? []
  const activos = datos.filter((termino) => termino.activo).length

  return (
    <div>
      <p className="max-w-xl text-tinta-suave">
        Son las palabras que el scraper busca en cada tienda todos los días. Los cambios aplican en la próxima ejecución.
      </p>

      <form onSubmit={enviar} noValidate className="mt-6 flex max-w-xl flex-col gap-3 sm:flex-row sm:items-end">
        <div className="flex-1">
          <Campo id="termino" etiqueta="Término nuevo" valor={texto} alCambiar={setTexto} error={errorTexto} maxLength={LONGITUD_MAXIMA_TERMINO} />
        </div>
        <button type="submit" disabled={crear.isPending} className="boton">
          {crear.isPending ? 'Agregando…' : 'Agregar'}
        </button>
      </form>
      {crear.isError && (
        <div className="mt-3 max-w-xl">
          <AvisoError titulo="No pudimos agregar el término" mensaje={mensajeDeError(crear.error, 'Inténtalo de nuevo.')} />
        </div>
      )}

      {consulta.isPending && (
        <p className="mt-8 text-lg text-tinta-suave" role="status">
          Cargando los términos…
        </p>
      )}
      {consulta.isError && (
        <div className="mt-8">
          <AvisoError titulo="No pudimos traer los términos" mensaje={mensajeDeError(consulta.error, 'Inténtalo de nuevo.')} />
        </div>
      )}
      {datos.length > 0 && (
        <>
          <p className="mt-8 text-sm text-tinta-suave tabular-nums">
            {datos.length} términos, {activos} activos
          </p>
          <ul className="mt-2 lista-tarjetas">
            {datos.map((termino) => (
              <FilaTermino key={termino.id} termino={termino} />
            ))}
          </ul>
        </>
      )}
    </div>
  )
}
