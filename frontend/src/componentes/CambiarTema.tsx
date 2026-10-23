import { useState } from 'react'
import { IconoLuna, IconoSol } from './Iconos'

type Tema = 'claro' | 'oscuro'

const CLAVE_TEMA = 'tema'

function temaActual(): Tema {
  return document.documentElement.dataset.tema === 'oscuro' ? 'oscuro' : 'claro'
}

function guardarPreferencia(tema: Tema) {
  try {
    localStorage.setItem(CLAVE_TEMA, tema)
  } catch {
    return
  }
}

export default function CambiarTema() {
  const [tema, setTema] = useState<Tema>(temaActual)

  function alternar() {
    const siguiente: Tema = tema === 'oscuro' ? 'claro' : 'oscuro'
    document.documentElement.dataset.tema = siguiente
    guardarPreferencia(siguiente)
    setTema(siguiente)
  }

  return (
    <button
      type="button"
      onClick={alternar}
      aria-label={tema === 'oscuro' ? 'Cambiar a modo claro' : 'Cambiar a modo oscuro'}
      className="boton-mini h-10 w-10"
    >
      {tema === 'oscuro' ? <IconoSol className="h-5 w-5" /> : <IconoLuna className="h-5 w-5" />}
    </button>
  )
}
