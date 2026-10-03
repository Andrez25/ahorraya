const formatoPesos = new Intl.NumberFormat('es-CO', {
  style: 'currency',
  currency: 'COP',
  maximumFractionDigits: 0,
})

export function pesos(valor: number): string {
  return formatoPesos.format(valor).replace(/\s/g, '')
}

const nombresUnidad = { kg: 'kilo', l: 'litro', und: 'unidad' } as const

export function nombreUnidad(unidad: keyof typeof nombresUnidad): string {
  return nombresUnidad[unidad]
}

export function textoMedida(cantidad: number, unidad: keyof typeof nombresUnidad): string {
  const numero = new Intl.NumberFormat('es-CO', { maximumFractionDigits: 3 }).format(cantidad)
  if (unidad === 'und') return `${numero} ${cantidad === 1 ? 'unidad' : 'unidades'}`
  if (cantidad < 1) {
    const menor = new Intl.NumberFormat('es-CO', { maximumFractionDigits: 0 }).format(cantidad * 1000)
    return `${menor} ${unidad === 'kg' ? 'g' : 'ml'}`
  }
  return `${numero} ${unidad === 'kg' ? 'kg' : 'L'}`
}
