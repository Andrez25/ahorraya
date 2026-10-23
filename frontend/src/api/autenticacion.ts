import { useMutation } from '@tanstack/react-query'
import { solicitar } from './cliente'
import type { RespuestaMensaje } from './tipos'

export function useRecuperarContrasena() {
  return useMutation({
    mutationFn: async (correo: string) => {
      const { mensaje } = await solicitar<RespuestaMensaje>('/auth/recuperar-contrasena', {
        metodo: 'POST',
        cuerpo: { correo },
      })
      return mensaje
    },
  })
}

export function useRestablecerContrasena() {
  return useMutation({
    mutationFn: async ({ token, contrasena }: { token: string; contrasena: string }) => {
      await solicitar<RespuestaMensaje>('/auth/restablecer-contrasena', {
        metodo: 'POST',
        cuerpo: { token, contrasena_nueva: contrasena },
      })
    },
  })
}
