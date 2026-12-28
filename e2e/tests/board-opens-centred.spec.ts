import { expect } from '@playwright/test'
import { offCentre, ONE_SQUARE } from './support/board-centre'
import { sendGesture } from './support/gesture'
import { setTheTable, test } from './support/table'

/**
 * O MAPA ABRE COM AS PEÇAS NO MEIO da tela, uma vez por mapa.
 *
 * E2E porque a conta é do navegador, sobre o tamanho da janela, e porque o "uma vez" depende de o mapa APARECER: no
 * celular ele nasce atrás de outra aba, medindo zero.
 */
test.use({ storageState: '.auth/user.json' })

test('o rascunho de lugar abre com as peças no meio', async ({ page }) => {
  await page.goto('/campanhas/4/lugares/4')
  await expect(page.locator('.board-token')).not.toHaveCount(0)
  await expect.poll(() => offCentre(page)).toBeLessThanOrEqual(ONE_SQUARE)
})

test('na Mesa o mapa abre com as peças no meio, e não puxa a vista de quem já a arrastou', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 30 }, onTheMap: true })
  await expect.poll(() => offCentre(page)).toBeLessThanOrEqual(ONE_SQUARE)

  await page.locator('.board-scene').hover()
  await page.mouse.wheel(300, 0)
  await expect.poll(() => offCentre(page)).toBeGreaterThan(250)
  // A peça a mais muda o meio do grupo e remenda o mapa inteiro. Ela na tela prova que o remendo chegou.
  expect(
    await sendGesture(page, `${table}/tabuleiro/pecas/nova`, {
      from: { x: 12, y: 9 }, new_token_name: 'Barril', new_token_size: 'Médio',
      new_token_look: 'object', new_token_material: 'madeira', new_token_hp: 0,
    }),
    'a peça nova foi recusada',
  ).toBe('')
  await expect(page.locator('.board-token')).toHaveCount(2)
  const token = await page.locator('.board-token').first().boundingBox()
  const scene = await page.locator('.board-scene').boundingBox()
  if (!token || !scene) throw new Error('a peça ou a cena não tem caixa')
  expect(scene.x + scene.width / 2 - token.x, 'o remendo puxou a vista de volta').toBeGreaterThan(200)
})

test('no celular o mapa centraliza quando a aba dele aparece', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 30 }, onTheMap: true })
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto(table)
  await expect(page.locator('.board-scene')).toBeHidden()
  await page.getByRole('navigation', { name: 'Superfícies do mestre' }).getByRole('button', { name: 'Tabuleiro' }).click()
  await expect.poll(() => offCentre(page)).toBeLessThanOrEqual(ONE_SQUARE)
})
