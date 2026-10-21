import { expect, test } from '@playwright/test'
import type { Page } from '@playwright/test'

const marca = Date.now()
const correo = `qa.e2e.${marca}@correo.com`
const contrasena = 'ClavePrueba123'
const nombreLista = `Mercado E2E ${marca}`

test.describe.configure({ mode: 'serial' })

let pagina: Page

test.beforeAll(async ({ browser }) => {
  pagina = await browser.newPage()
})

test.afterAll(async () => {
  await pagina.close()
})

test('E2E-01 buscar un producto y ver sus precios', async () => {
  await pagina.goto('/')
  await pagina.getByLabel('Producto a buscar').fill('arroz')
  await pagina.getByRole('button', { name: 'Buscar precios' }).click()

  await expect(pagina).toHaveURL(/\/buscar\?q=arroz/)
  await expect(pagina.getByRole('heading', { level: 1, name: 'Precios de «arroz»' })).toBeVisible()
  await expect(pagina.getByText(/\d+ productos/)).toBeVisible()
  await expect(pagina.getByText('Más barato').first()).toBeVisible()
  await expect(pagina.getByRole('link', { name: 'Ver historial' }).first()).toBeVisible()
})

test('E2E-02 registrarse aceptando la política de datos', async () => {
  await pagina.goto('/registro')
  await pagina.getByRole('button', { name: 'Crear cuenta' }).click()
  await expect(pagina.getByText('Debes aceptar la política para crear tu cuenta.')).toBeVisible()

  await pagina.getByLabel('Nombre').fill('QA Prueba E2E')
  await pagina.getByLabel('Correo').fill(correo)
  await pagina.getByLabel('Contraseña', { exact: true }).fill(contrasena)
  await pagina.getByLabel('Repite la contraseña').fill(contrasena)
  await pagina.getByRole('checkbox').check()
  await pagina.getByRole('button', { name: 'Crear cuenta' }).click()

  await expect(pagina).toHaveURL(/\/cuenta$/)
  await expect(pagina.getByRole('heading', { level: 1, name: 'Mi cuenta' })).toBeVisible()
  await expect(pagina.getByText(correo)).toBeVisible()
})

test('E2E-03 crear una lista de mercado y compararla entre tiendas', async () => {
  await pagina.goto('/listas')
  await pagina.getByLabel('Nombre de la lista nueva').fill(nombreLista)
  await pagina.getByRole('button', { name: 'Crear lista' }).click()

  await expect(pagina).toHaveURL(/\/listas\/\d+$/)
  await expect(pagina.getByRole('heading', { level: 1, name: nombreLista })).toBeVisible()

  await pagina.goto('/buscar?q=arroz')
  await pagina.getByRole('button', { name: 'Agregar a lista' }).first().click()
  await expect(pagina.getByLabel('Lista', { exact: true }).locator('option:checked')).toHaveText(nombreLista)
  await pagina.getByRole('button', { name: 'Agregar', exact: true }).click()
  const aviso = pagina.getByRole('status').filter({ hasText: `Agregado a «${nombreLista}»` })
  await expect(aviso).toBeVisible()

  await aviso.getByRole('link').click()
  await expect(pagina.getByRole('heading', { level: 1, name: nombreLista })).toBeVisible()
  await expect(pagina.getByRole('heading', { name: '¿Dónde comprar esta lista?' })).toBeVisible()
})

test('E2E-04 eliminar la cuenta con la contraseña', async () => {
  await pagina.goto('/cuenta')
  await pagina.getByRole('button', { name: 'Eliminar mi cuenta' }).click()
  await pagina.getByRole('button', { name: 'Sí, eliminar definitivamente' }).click()
  await expect(pagina.getByText('Escribe tu contraseña para confirmar.').last()).toBeVisible()

  await pagina.getByLabel('Escribe tu contraseña para confirmar').fill(contrasena)
  await pagina.getByRole('button', { name: 'Sí, eliminar definitivamente' }).click()

  await expect(pagina).toHaveURL(/\/cuenta-eliminada$/)
  await expect(pagina.getByRole('heading', { level: 1, name: 'Tu cuenta fue eliminada' })).toBeVisible()

  await expect(pagina.getByRole('link', { name: 'Ingresar' })).toBeVisible()
  expect(await pagina.evaluate(() => localStorage.getItem('ahorraya.renovacion'))).toBeNull()
})
