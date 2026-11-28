import { useState } from 'react'

type Letra = 'normal' | 'grande'

const CLAVE_LETRA = 'letra'

function letraActual(): Letra {
  return document.documentElement.dataset.letra === 'grande' ? 'grande' : 'normal'
}

function guardarPreferencia(letra: Letra) {
  try {
    localStorage.setItem(CLAVE_LETRA, letra)
  } catch {
    return
  }
}

export default function AjustarLetra() {
  const [letra, setLetra] = useState<Letra>(letraActual)
  const esGrande = letra === 'grande'

  function alternar() {
    const siguiente: Letra = esGrande ? 'normal' : 'grande'
    document.documentElement.dataset.letra = siguiente
    guardarPreferencia(siguiente)
    setLetra(siguiente)
  }

  return (
    <button
      type="button"
      onClick={alternar}
      aria-pressed={esGrande}
      aria-label={esGrande ? 'Volver al tamaño de letra normal' : 'Agrandar la letra'}
      title={esGrande ? 'Letra normal' : 'Letra más grande'}
      className="boton-mini h-11 w-auto px-3.5 text-base font-bold"
    >
      {esGrande ? 'A−' : 'A+'}
    </button>
  )
}
