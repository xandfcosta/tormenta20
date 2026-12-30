import { expect } from '@playwright/test'
import { setTheTable, test } from './support/table'
import { sendGesture } from './support/gesture'

/**
 * OS CARTÕES SOBRE O TABULEIRO NO CELULAR, no padrão do cartão do ataque (ALE-653, mockup aprovado):
 * o tabuleiro é o foco, e nada o cobre sem o mestre pedir — o Estandarte com um botão por aliado chegava a tomar a
 * tela inteira dele numa mesa grande.
 */

test('no celular, o Estandarte espera no sino, e os aliados abrem por ele', async ({ page }) => {
  const MESA = '/campanhas/1/sessoes/4'
  await page.setViewportSize({ width: 390, height: 844 })
  expect(await sendGesture(page, `${MESA}/cena/iniciar/acao`), 'iniciar a cena foi recusado').toBe('')
  try {
    await page.goto(MESA)
    const bell = page.getByRole('button', { name: /^Notificações:/ })
    await expect(bell, 'a cena começou e o Estandarte não chegou ao sino').toBeVisible()
    const ally = page.getByRole('button', { name: /^Dar o Estandarte a / }).first()
    await expect(ally, 'a lista de aliados não toma a tela sem ninguém pedir').toBeHidden()

    await bell.click()
    await expect(ally, 'o sino não mostrou os aliados').toBeVisible()
    await expect(page.getByRole('button', { name: /^Pronto/ }).first()).toBeVisible()
  } finally {
    await sendGesture(page, `${MESA}/cena/encerrar`).catch(() => '')
  }
})

test('no celular, o cartão do movimento mostra a cabeça com o Confirmar, e o resto abre ali mesmo', async ({ page, table }) => {
  await page.setViewportSize({ width: 1280, height: 800 })
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 0 }, onTheMap: true, inTurn: true })
  const token = page.locator('.board-token-on-turn')
  const box = await token.boundingBox()
  if (!box) throw new Error('a peça não tem caixa')
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2)
  await page.mouse.down()
  await page.mouse.move(box.x + box.width / 2 + 120, box.y + box.height / 2, { steps: 8 })
  const dropped = page.waitForEvent('requestfinished', { predicate: (r) => r.url().includes('/parada') })
  await page.mouse.up()
  await dropped

  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto(table)
  await page.getByRole('navigation', { name: 'Superfícies do mestre' }).getByRole('button', { name: 'Tabuleiro' }).click()
  const card = page.locator('#table-move')
  await expect(card.getByRole('button', { name: 'Confirmar' }), 'a cabeça do movimento não traz o Confirmar à mão').toBeVisible()
  const cancel = page.getByRole('button', { name: 'Cancelar', exact: true })
  await expect(cancel, 'no celular o resto do cartão fica fora da vista até abrir').toBeHidden()

  await page.getByRole('button', { name: /^Abrir ou recolher o movimento/ }).click()
  await expect(cancel, 'tocar na cabeça não abriu o resto do movimento').toBeVisible()
})
