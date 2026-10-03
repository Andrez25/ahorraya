import { ErrorApi } from '../api/cliente'

export function mensajeDeError(error: unknown, porDefecto: string): string {
  return error instanceof ErrorApi ? error.message : porDefecto
}
