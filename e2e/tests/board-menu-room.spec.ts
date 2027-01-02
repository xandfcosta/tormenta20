import { expect, type Page } from '@playwright/test'
import { setTheTable, showTheBoard, test } from './support/table'

/**
 * O QUE ABRE SOBRE O MAPA NÃO FICA ATRÁS DAS BARRAS DELE.
 *
 * As barras pairam acima das peças, e o menu da peça mora no plano delas: aberto na hora errada, ele nasce embaixo da barra de
 * ferramentas e os verbos não respondem. E2E porque é leiaute real: quem está por cima só se pergunta ao navegador.
 */
test.use({ storageState: '.auth/user.json' })

/** O nome de cada botão do menu que outra coisa cobre no meio. */
const coveredVerbs = (page: Page) =>
  page.getByRole('group', { name: 'O que fazer com Ogro do E2E' }).evaluate((menu) =>
    [...menu.querySelectorAll<HTMLElement>('.board-token-verb')]
      .filter((verb) => verb.checkVisibility())
      .filter((verb) => {
        const box = verb.getBoundingClientRect()
        return !verb.contains(document.elementFromPoint(box.x + box.width / 2, box.y + box.height / 2))
      })
      .map((verb) => verb.getAttribute('aria-label')),
  )

// O mapa sobe e desce em volta do meio: perto de cada barra o menu escolhe um lado diferente.
const PHONES = [
  { held: 'deitado', width: 844, height: 390, aways: [-25, 0, 25] },
  { held: 'em pé', width: 390, height: 844, aways: [-230, 0, 180, 230] },
]

for (const { view, held, width, height, aways } of PHONES.flatMap((phone) => ['2D', '2,5D'].map((view) => ({ ...phone, view })))) {
  test(`no celular ${held}, o menu da peça cabe entre as barras do mapa, na vista ${view}`, async ({ page, table }) => {
    await setTheTable(page, table, { combatants: { 'Ogro do E2E': 30 }, onTheMap: true })
    await page.setViewportSize({ width, height })
    await showTheBoard(page)
    if (view === '2,5D') await page.getByRole('button', { name: 'Vista 2,5D' }).click()
    const token = page.locator('.board-token').first()
    const closes = page.getByRole('button', { name: 'Fechar o menu de Ogro do E2E' })
    for (const away of aways) {
      await page.getByLabel('Centralizar nas peças').click()
      await page.locator('.board-scene').hover({ position: { x: 20, y: 100 } })
      await page.mouse.wheel(0, away)
      await token.dispatchEvent('contextmenu')
      await expect(closes).toBeVisible()
      await expect.poll(() => coveredVerbs(page), { message: `com o mapa a ${away}px do meio, uma barra cobre o menu` }).toEqual([])
      await closes.dispatchEvent('click')
    }
  })
}

test('com o mapa baixo, o cartão do gabarito não divide o lugar com a barra de ferramentas', async ({ page, table }) => {
  await setTheTable(page, table)
  await page.setViewportSize({ width: 1280, height: 720 })
  await showTheBoard(page)
  const rail = page.getByRole('navigation', { name: 'Ferramentas do mapa' })
  await rail.getByRole('button', { name: 'Gabarito' }).click()
  const card = page.locator('.ds-board-card').filter({ hasText: 'Esfera' })
  await expect(card).toBeVisible()
  const [bar, box] = [await rail.boundingBox(), await card.boundingBox()]
  if (!bar || !box) throw new Error('a barra ou o cartão não tem caixa')
  expect(bar.y + bar.height, 'o mapa é alto demais para o caso medir alguma coisa').toBeGreaterThan(box.y)
  expect(box.x, 'a barra cobre o começo do cartão').toBeGreaterThanOrEqual(bar.x + bar.width)
})
