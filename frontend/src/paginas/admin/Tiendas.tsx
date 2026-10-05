import { useState } from 'react'
import type { FormEvent } from 'react'
import { useActualizarTienda, useTiendasAdmin } from '../../api/admin'
import type { TiendaAdmin } from '../../api/tipos'
import AvisoError from '../../componentes/AvisoError'
import Campo from '../../componentes/Campo'
import { mensajeDeError } from '../../lib/errores'

function entero(texto: string, minimo: number, maximo: number): number | null {
  const valor = Number(texto)
  if (texto.trim() === '' || !Number.isInteger(valor) || valor < minimo || valor > maximo) return null
  return valor
}

function FormularioTienda({ tienda }: { tienda: TiendaAdmin }) {
  const actualizar = useActualizarTienda()
  const [activa, setActiva] = useState(tienda.activa)
  const [pausa, setPausa] = useState(String(tienda.pausa_ms))
  const [limite, setLimite] = useState(String(tienda.limite_busqueda))
  const [raiz, setRaiz] = useState(tienda.categoria_raiz)
  const [excluidas, setExcluidas] = useState(tienda.categorias_excluidas)
  const [errorPausa, setErrorPausa] = useState<string | null>(null)
  const [errorLimite, setErrorLimite] = useState<string | null>(null)
  const [guardado, setGuardado] = useState(false)

  async function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    setGuardado(false)

    const pausaMs = entero(pausa, 0, 60000)
    const limiteBusqueda = entero(limite, 0, 2500)
    setErrorPausa(pausaMs === null ? 'Un número entero entre 0 y 60000.' : null)
    setErrorLimite(limiteBusqueda === null ? 'Un número entero entre 0 y 2500.' : null)
    if (pausaMs === null || limiteBusqueda === null) return

    try {
      await actualizar.mutateAsync({
        codigo: tienda.codigo,
        cambios: {
          activa,
          pausa_ms: pausaMs,
          limite_busqueda: limiteBusqueda,
          categoria_raiz: raiz.trim(),
          categorias_excluidas: excluidas.trim(),
        },
      })
      setGuardado(true)
    } catch {
      return
    }
  }

  const id = tienda.codigo

  return (
    <li className="border-b border-dashed border-borde py-6">
      <form onSubmit={enviar} noValidate className="flex flex-col gap-4">
        <div>
          <h2 className="text-2xl font-bold">{tienda.nombre}</h2>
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
            maxLength={100}
          />
          <Campo
            id={`${id}-excluidas`}
            etiqueta="Categorías excluidas"
            valor={excluidas}
            alCambiar={setExcluidas}
            ayuda="Separadas por coma."
            maxLength={255}
          />
        </div>

        {actualizar.isError && (
          <AvisoError titulo="No pudimos guardar" mensaje={mensajeDeError(actualizar.error, 'Inténtalo de nuevo.')} />
        )}
        {guardado && (
          <p className="font-semibold text-ahorro" role="status">
            Guardado. Se aplica en la próxima ejecución del scraper.
          </p>
        )}

        <button
          type="submit"
          disabled={actualizar.isPending}
          className="self-start bg-tinta px-6 py-3 font-bold text-papel hover:bg-tinta/90 disabled:opacity-60"
        >
          {actualizar.isPending ? 'Guardando…' : 'Guardar cambios'}
        </button>
      </form>
    </li>
  )
}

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
    <ul className="border-t border-dashed border-borde">
      {consulta.data.datos.map((tienda) => (
        <FormularioTienda key={tienda.codigo} tienda={tienda} />
      ))}
    </ul>
  )
}
