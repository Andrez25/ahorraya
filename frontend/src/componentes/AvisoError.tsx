interface Props {
  titulo: string
  mensaje: string
}

export default function AvisoError({ titulo, mensaje }: Props) {
  return (
    <div className="tarjeta p-4" role="alert">
      <p className="font-semibold text-alerta">{titulo}</p>
      <p className="mt-1">{mensaje}</p>
    </div>
  )
}
