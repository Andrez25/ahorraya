interface Props {
  mensaje: string
}

export default function AvisoExito({ mensaje }: Props) {
  return (
    <p className="font-semibold text-ahorro" role="status">
      {mensaje}
    </p>
  )
}
