interface Props {
  grande?: boolean
}

export default function Marca({ grande = false }: Props) {
  return (
    <span
      className={`inline-flex items-baseline font-semibold tracking-[-0.06em] ${grande ? 'text-6xl sm:text-7xl' : 'text-2xl'}`}
    >
      Ahorra
      <span className="ml-0.5 rounded-[0.28em] bg-marcador px-[0.16em] text-sobre-marcador">Ya</span>
    </span>
  )
}
