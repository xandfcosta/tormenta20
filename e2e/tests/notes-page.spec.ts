import { expect, test } from '@playwright/test'

/**
 * A PÁGINA DAS NOTAS com os dois lados à mostra, num celular baixo: o teclado aberto tira metade da altura.
 *
 * E2E porque a pergunta é de leiaute: o campo tinha altura mínima maior que a linha dele e cobria o começo da leitura.
 */
test.use({ storageState: '.auth/user.json', viewport: { width: 390, height: 600 } })

test('o campo e a leitura das notas não se cobrem numa tela baixa', async ({ page }) => {
  await page.goto('/campanhas/1/sessoes/4/notas')
  const write = page.getByRole('textbox', { name: 'Notas da sessão' })
  const read = page.locator('.ds-notes-read')
  for (const height of [600, 400]) {
    await page.setViewportSize({ width: 390, height })
    await read.scrollIntoViewIfNeeded()
    await expect(read, `a leitura não aparece a ${height}px`).toBeInViewport()
    const [field, preview] = [(await write.boundingBox())!, (await read.boundingBox())!]
    expect(preview.y, `a ${height}px a leitura começa antes de o campo acabar`).toBeGreaterThanOrEqual(field.y + field.height)
    expect(Math.min(field.height, preview.height), `a ${height}px sobra pouco para um dos lados`).toBeGreaterThanOrEqual(150)
  }
})
