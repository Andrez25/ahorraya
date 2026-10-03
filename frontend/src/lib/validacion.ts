export function validarNombre(nombre: string): string | null {
  const largo = [...nombre.trim().replace(/\s+/g, ' ')].length
  if (largo < 2 || largo > 120) return 'El nombre debe tener entre 2 y 120 caracteres.'
  return null
}

export function validarCorreo(correo: string): string | null {
  const limpio = correo.trim()
  if (limpio.length === 0 || limpio.length > 255 || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(limpio)) {
    return 'Escribe un correo válido, por ejemplo nombre@correo.com.'
  }
  return null
}

export function validarContrasena(contrasena: string): string | null {
  const largo = [...contrasena].length
  if (largo < 8 || largo > 128) return 'La contraseña debe tener entre 8 y 128 caracteres.'
  if (!/\p{L}/u.test(contrasena) || !/\p{Nd}/u.test(contrasena)) {
    return 'La contraseña debe tener al menos una letra y un número.'
  }
  return null
}

export function destinoSeguro(destino: unknown, porDefecto: string): string {
  if (typeof destino === 'string' && destino.startsWith('/') && !destino.startsWith('//')) return destino
  return porDefecto
}
