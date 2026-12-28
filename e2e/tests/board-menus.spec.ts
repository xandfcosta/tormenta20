import { expect, type Locator, type Page } from '@playwright/test'
import { setTheTable, test } from './support/table'

/**
 * OS MENUS DO MAPA CABEM NA TELA. O da peça e o do marcador abrem embaixo da casa e deslizam para a esquerda quando
 * passariam da borda: no celular o da peça é quase da largura do mapa, e o apagar e o fechar moram no fim dele.
 *
 * E2E porque quem posiciona é o CSS, com a largura do próprio menu na conta.
 */
test.use({ storageState: '.auth/user.json' })

const boxOf = async (locator: Locator) => {
  const box = await locator.boundingBox()
  if (!box) throw new Error(`${locator} não tem caixa`)
  return { left: box.x, right: box.x + box.width, top: box.y, bottom: box.y + box.height }
}

async function openTheBoardOnThePhone(page: Page, table: string) {
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto(table)
  await page.getByRole('navigation', { name: 'Superfícies do mestre' }).getByRole('button', { name: 'Tabuleiro' }).click()
  await expect(page.locator('.board-token')).toBeInViewport({ ratio: 1 })
}

test('no celular o menu da peça cabe inteiro no mapa, do meio até a borda direita', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 30 }, onTheMap: true })
  await openTheBoardOnThePhone(page, table)
  const [token, menu, scene] = [page.locator('.board-token'), page.locator('.board-token-menu'), page.locator('.board-scene')]
  // Arrastar a vista para a esquerda leva a peça para a direita: 150px a põem perto da borda, ainda inteira.
  for (const drag of [0, -150]) {
    await scene.hover()
    await page.mouse.wheel(drag, 0)
    await token.click({ button: 'right' })
    await expect(menu).toBeVisible()
    const [square, open, map] = [await boxOf(token), await boxOf(menu), await boxOf(scene)]
    expect(open.right, `com a vista em ${drag}px o menu passa da borda direita`).toBeLessThanOrEqual(map.right + 0.5)
    expect(open.left, `com a vista em ${drag}px o menu passa da borda esquerda`).toBeGreaterThanOrEqual(map.left - 0.5)
    expect(Math.abs(open.top - square.bottom), 'o menu descolou da peça').toBeLessThanOrEqual(2)
    expect(open.right, 'o menu deixou de tocar a peça').toBeGreaterThanOrEqual(square.right - 2)
    await menu.getByRole('button', { name: 'Fechar' }).click()
    await expect(menu).toBeHidden()
  }
})

test('com espaço de sobra o menu da peça começa na casa dela', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 30 }, onTheMap: true })
  await page.locator('.board-token').click({ button: 'right' })
  const menu = page.locator('.board-token-menu')
  await expect(menu).toBeVisible()
  expect(Math.abs((await boxOf(menu)).left - (await boxOf(page.locator('.board-token'))).left)).toBeLessThanOrEqual(2)
})

test('no celular as ações de um marcador na borda direita cabem no mapa', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 30 }, onTheMap: true })
  await openTheBoardOnThePhone(page, table)
  const tools = page.getByRole('navigation', { name: 'Ferramentas do mapa' })
  await tools.getByRole('button', { name: /Marcar/ }).click()
  await page.locator('.board-scene').click({ position: { x: 370, y: 300 } })
  await expect(page.locator('.board-marker')).toHaveCount(1)
  await tools.getByRole('button', { name: /Mover/ }).click()
  await page.locator('.board-marker').click({ position: { x: 8, y: 20 } })
  const actions = page.locator('.board-marker-actions')
  await expect(actions).toBeVisible()
  expect((await boxOf(actions)).right).toBeLessThanOrEqual((await boxOf(page.locator('.board-scene'))).right + 0.5)
})
