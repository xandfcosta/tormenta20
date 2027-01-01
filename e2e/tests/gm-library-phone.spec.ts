import { expect, type Page } from '@playwright/test'
import { sendGesture } from './support/gesture'
import { setTheTable, test } from './support/table'

/**
 * A BIBLIOTECA NO CELULAR (ver GLOSSARY): a imagem vai ao mapa em dois toques, porque não há onde arrastar.
 *
 * E2E porque a troca de superfície e a peça que espera a casa são sinais do navegador.
 */
test.use({ storageState: '.auth/user.json' })

const mapPiece = (page: Page, name: string) => page.locator(`.board-token[aria-label^="${name}"]`)
const placing = (page: Page) => page.getByRole('status').filter({ hasText: 'Toque na casa onde entra' })

// A mesa se arma na largura do desktop, onde o tabuleiro está à vista.
async function setThePhoneTable(page: Page, table: string) {
  await setTheTable(page, table)
  await page.setViewportSize({ width: 390, height: 844 })
}

async function openLibrary(page: Page) {
  await page.getByRole('navigation', { name: 'Superfícies do mestre' }).getByRole('button', { name: 'Mais' }).click()
  await page.locator('#gm-more').getByRole('button', { name: 'Biblioteca' }).click()
}

test('tocar na imagem leva ao mapa, e o toque seguinte a põe na casa uma vez só', async ({ page, table }) => {
  await setThePhoneTable(page, table)
  await openLibrary(page)
  await page.getByRole('button', { name: 'Troll', exact: true }).click()
  await expect(placing(page)).toContainText('Troll')
  await expect(page.getByText('Nova peça', { exact: true }), 'o cartão da peça nova cobriu o mapa').toBeHidden()

  await page.locator('.board-scene').click({ position: { x: 200, y: 250 } })
  await expect(mapPiece(page, 'Troll').locator('img')).toHaveAttribute('src', /library\/troll\.svg/)
  await expect(placing(page), 'o próximo toque poria outro').toBeHidden()
})

test('Cancelar desiste da imagem, e o toque no mapa não põe nada', async ({ page, table }) => {
  await setThePhoneTable(page, table)
  await openLibrary(page)
  await page.getByRole('button', { name: 'Troll', exact: true }).click()
  await placing(page).getByRole('button', { name: 'Cancelar' }).click()
  await expect(placing(page)).toBeHidden()
  await page.locator('.board-scene').click({ position: { x: 200, y: 250 } })

  // O segundo item é o controle: ele chega, e o cancelado não chegou antes dele.
  await openLibrary(page)
  await page.getByRole('button', { name: 'Vampiro', exact: true }).click()
  await page.locator('.board-scene').click({ position: { x: 200, y: 250 } })
  await expect(mapPiece(page, 'Vampiro')).toHaveCount(1)
  await expect(mapPiece(page, 'Troll')).toHaveCount(0)
})

test('trocar a imagem de uma peça abre a Biblioteca aqui e volta ao mapa', async ({ page, table }) => {
  await setThePhoneTable(page, table)
  await openLibrary(page)
  await page.getByRole('button', { name: 'Troll', exact: true }).click()
  await page.locator('.board-scene').click({ position: { x: 200, y: 250 } })

  await mapPiece(page, 'Troll').click({ button: 'right' })
  await page.getByRole('link', { name: 'Trocar a imagem de Troll' }).click()
  await expect(page.getByText('Escolhendo a imagem de Troll')).toBeVisible()
  await page.getByRole('button', { name: 'Ogro jovem', exact: true }).click()
  await expect(mapPiece(page, 'Troll').locator('img')).toHaveAttribute('src', /library\/wesnoth\/ogro-jovem\.webp/)
  await expect(mapPiece(page, 'Troll'), 'a troca não voltou ao mapa').toBeVisible()
  expect(page.context().pages(), 'a troca abriu outra aba').toHaveLength(1)
})

test('sem tabuleiro aberto, a imagem escolhida espera e diz o que falta', async ({ page, table }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  const stream = page.waitForResponse((answer) => answer.url().includes('/fluxo'))
  await page.goto(table)
  await stream
  await openLibrary(page)
  await page.getByRole('button', { name: 'Minhas', exact: true }).click()
  await expect(page.getByText('Envie imagens suas')).toBeVisible()
  await expect(page.getByText('Arraste imagens para cá'), 'no celular não há o que arrastar').toBeHidden()

  await page.getByRole('button', { name: 'Criaturas', exact: true }).click()
  await page.getByRole('button', { name: 'Troll', exact: true }).click()
  await expect(page.getByRole('status').filter({ hasText: 'Abra um tabuleiro para pôr' })).toContainText('Troll')

  expect(await sendGesture(page, `${table}/tabuleiro/abrir`, { new_place: 'Taverna do E2E', new_ground: 'stone' })).toBe('')
  await expect(placing(page), 'o tabuleiro abriu e a imagem deixou de esperar').toContainText('Troll')
})
