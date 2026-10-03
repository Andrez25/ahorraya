interface Props {
  titulo: string
  mensaje: string
}

export default function AvisoError({ titulo, mensaje }: Props) {
  return (
    <div className="border-l-4 border-alerta p-3" role="alert">
      <p className="font-bold text-alerta">{titulo}</p>
      <p className="mt-1">{mensaje}</p>
    </div>
  )
}
