const ETIQUETAS_ESTADO: Record<string, string> = {
  exitosa: 'Exitosa',
  fallida: 'Fallida',
  en_curso: 'En curso',
  pendiente: 'Pendiente',
  completada: 'Completada',
}

const ESTADOS_EXITOSOS = new Set(['exitosa', 'completada'])

function claseEstado(estado: string): string {
  if (estado === 'fallida') return 'font-semibold text-alerta'
  if (ESTADOS_EXITOSOS.has(estado)) return 'font-semibold text-ahorro'
  return 'font-semibold'
}

export default function EstadoEjecucion({ estado }: { estado: string }) {
  return <span className={claseEstado(estado)}>{ETIQUETAS_ESTADO[estado] ?? estado}</span>
}
