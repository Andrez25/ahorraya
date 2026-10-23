import { useState } from 'react'
import type { FormEvent } from 'react'
import { useActualizarTienda } from '../../api/admin'
import type { TiendaAdmin } from '../../api/tipos'
import { mensajeDeError } from '../../lib/errores'
import AvisoError from '../AvisoError'
import AvisoExito from '../AvisoExito'
import Campo from '../Campo'

const PAUSA_MAXIMA_MS = 60000
const LIMITE_BUSQUEDA_MAXIMO = 2500
const LONGITUD_MAXIMA_CATEGORIA_RAIZ = 100
const LONGITUD_MAXIMA_EXCLUIDAS = 255

function leerEntero(texto: string, minimo: number, maximo: number): number | null {
  const valor = Number(texto)
  if (texto.trim() === '' || !Number.isInteger(valor) || valor < minimo || valor > maximo) return null
  return valor
}

function errorDeRango(valor: number | null, maximo: number): string | null {
  return valor === null ? `Un número entero entre 0 y ${maximo}.` : null
}

interface Props {
  tienda: TiendaAdmin
}

export default function FormularioTienda({ tienda }: Props) {
  const actualizar = useActualizarTienda()
  const [activa, setActiva] = useState(tienda.activa)
  const [pausa, setPausa] = useState(String(tienda.pausa_ms))
  const [limite, setLimite] = useState(String(tienda.limite_busqueda))
  const [raiz, setRaiz] = useState(tienda.categoria_raiz)
  const [excluidas, setExcluidas] = useState(tienda.categorias_excluidas)
  const [errorPausa, setErrorPausa] = useState<string | null>(null)
  const [errorLimite, setErrorLimite] = useState<string | null>(null)

  function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    actualizar.reset()

    const pausaMs = leerEntero(pausa, 0, PAUSA_MAXIMA_MS)
    const limiteBusqueda = leerEntero(limite, 0, LIMITE_BUSQUEDA_MAXIMO)
    setErrorPausa(errorDeRango(pausaMs, PAUSA_MAXIMA_MS))
    setErrorLimite(errorDeRango(limiteBusqueda, LIMITE_BUSQUEDA_MAXIMO))
    if (pausaMs === null || limiteBusqueda === null) return

    actualizar.mutate({
      codigo: tienda.codigo,
      cambios: {
        activa,
        pausa_ms: pausaMs,
        limite_busqueda: limiteBusqueda,
        categoria_raiz: raiz.trim(),
        categorias_excluidas: excluidas.trim(),
      },
    })
  }

  const id = tienda.codigo

  return (
    <li className="tarjeta px-6 py-6">
      <form onSubmit={enviar} noValidate className="flex flex-col gap-4">
        <div>
          <h2 className="text-2xl font-semibold">{tienda.nombre}</h2>
          <p className="text-sm text-tinta-suave">
            {tienda.url_base} · plataforma {tienda.plataforma || 'sin configurar'}
          </p>
        </div>

        <label className="flex items-center gap-3 font-semibold">
          <input
            type="checkbox"
            checked={activa}
            onChange={(evento) => setActiva(evento.target.checked)}
            className="h-5 w-5 accent-tinta"
          />
          Activa: el scraper la consulta y aparece en las búsquedas
        </label>

        <div className="grid gap-4 sm:grid-cols-2">
          <Campo
            id={`${id}-pausa`}
            etiqueta="Pausa entre peticiones (ms)"
            valor={pausa}
            alCambiar={setPausa}
            error={errorPausa}
            ayuda="Más pausa es más amable con la tienda."
          />
          <Campo
            id={`${id}-limite`}
            etiqueta="Productos por búsqueda"
            valor={limite}
            alCambiar={setLimite}
            error={errorLimite}
            ayuda="0 usa el valor general del scraper."
          />
          <Campo
            id={`${id}-raiz`}
            etiqueta="Categorías permitidas"
            valor={raiz}
            alCambiar={setRaiz}
            ayuda="Separadas por coma. Vacío permite todas."
            maxLength={LONGITUD_MAXIMA_CATEGORIA_RAIZ}
          />
          <Campo
            id={`${id}-excluidas`}
            etiqueta="Categorías excluidas"
            valor={excluidas}
            alCambiar={setExcluidas}
            ayuda="Separadas por coma."
            maxLength={LONGITUD_MAXIMA_EXCLUIDAS}
          />
        </div>

        {actualizar.isError && (
          <AvisoError titulo="No pudimos guardar" mensaje={mensajeDeError(actualizar.error, 'Inténtalo de nuevo.')} />
        )}
        {actualizar.isSuccess && <AvisoExito mensaje="Guardado. Se aplica en la próxima ejecución del scraper." />}

        <button type="submit" disabled={actualizar.isPending} className="self-start boton">
          {actualizar.isPending ? 'Guardando…' : 'Guardar cambios'}
        </button>
      </form>
    </li>
  )
}
