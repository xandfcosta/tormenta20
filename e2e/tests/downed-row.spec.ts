import { expect } from '@playwright/test'
import { test } from './support/attack'
import { sendGesture } from './support/gesture'

/**
 * A PALAVRA DE QUEM CAIU ("morrendo") ao lado do número, sem cobrir a barra de PV.
 *
 * E2E porque é medida de caixa: a coluna do número tem largura fixa na fila do mestre, e a palavra só passava dela
 * quando alguém caía.
 */
test.describe.configure({ mode: 'default' })
test.use({ attacker: 31 })

for (const width of [1280, 390]) {
  test(`na fila do mestre, a palavra de quem caiu não cobre a barra de PV a ${width}px`, async ({ page, duel }) => {
    await page.setViewportSize({ width, height: 844 })
    const sheet = page.locator('dialog[id^="combatant-"]', { hasText: 'Caçadora da Marca' }).first()
    const row = ((await sheet.getAttribute('id')) ?? '').replace('combatant-', '')
    expect(await sendGesture(page, `${duel.table}/iniciativa/${row}/vitais/hp/ferir/80`)).toBe('')
    await page.goto(duel.table)
    const line = page.locator('#table-tracker .ds-gm-vital', { has: page.locator('.ds-down') })
    await expect(line.locator('.ds-down')).toHaveText('morrendo')
    const [word, bar] = [await line.locator('.ds-down').boundingBox(), await line.getByRole('meter').boundingBox()]
    if (!word || !bar) throw new Error('falta caixa à palavra ou à barra')
    expect(word.x + word.width, 'a palavra cobre a barra').toBeLessThanOrEqual(bar.x)
    expect(bar.width, 'a barra sumiu para a palavra caber').toBeGreaterThan(20)
    // O PV é da FICHA, que é da semente e sobrevive à sessão do caso.
    expect(await sendGesture(page, `${duel.table}/iniciativa/${row}/vitais/hp/curar/999`)).toBe('')
  })
}
