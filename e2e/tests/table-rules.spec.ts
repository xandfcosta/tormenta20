import { expect, type Page, test } from '@playwright/test'
import { tidyUp } from './support/tidy'

/** Apaga pela tela a regra deste nome, se ela ainda estiver na campanha 1. */
async function removeRule(page: Page, name: string): Promise<void> {
  await page.goto('/campanhas/1?tab=regras')
  const row = page.locator('.ds-table-rule', { hasText: name })
  if ((await row.count()) === 0) return
  await row.getByRole('button', { name: 'Editar' }).click()
  await page.locator('dialog[open]').getByRole('button', { name: 'Excluir' }).click()
  await page.getByRole('dialog', { name: 'Excluir esta regra?' }).getByRole('button', { name: 'Excluir' }).click()
  await expect(row).toHaveCount(0, { timeout: 5000 })
}


// EXCLUIR PEDE CONFIRMAÇÃO num `<dialog>` aberto por cima do editor, que também é `<dialog>`: o Cancelar
// tem de fechar só o de cima. É o empilhamento nativo de diálogos, e só o navegador o tem. O que o editor
// grava, desenha e reabre é dos `campaign_rules_*_test.go` em Go.
test('excluir a regra pede confirmação, e cancelar devolve ao editor', async ({ page }) => {
  const name = `Regra do e2e ${Date.now()}`
  const saved = await page.request.post('/campanhas/1/regras-da-mesa/gravar', {
    headers: { 'datastar-request': 'true' },
    data: { table_rule_name: name, table_rule_scope: 'mesa', table_rule_count: 0, table_rule_target: 'defense', table_rule_amount: 2 },
  })
  expect(saved.ok(), `gravar a regra do caso respondeu ${saved.status()}`).toBeTruthy()
  const row = page.locator('.ds-table-rule', { hasText: name })
  const editor = page.locator('dialog[open]')
  const confirm = page.getByRole('dialog', { name: 'Excluir esta regra?' })
  try {
    await page.goto('/campanhas/1?tab=regras')
    await row.getByRole('button', { name: 'Editar' }).click()
    await expect(editor.getByLabel('Nome')).toHaveValue(name)

    await editor.getByRole('button', { name: 'Excluir' }).click()
    await confirm.getByRole('button', { name: 'Cancelar' }).click()
    await expect(confirm).toBeHidden()
    await expect(editor.getByLabel('Nome'), 'cancelar a exclusão fechou o editor junto').toHaveValue(name)

    await editor.getByRole('button', { name: 'Excluir' }).click()
    await confirm.getByRole('button', { name: 'Excluir' }).click()
    await expect(row).toHaveCount(0)
  } finally {
    await tidyUp(`a regra "${name}" na campanha 1`, () => removeRule(page, name))
  }
})

// A resposta de um rascunho pode chegar depois de a pessoa ter seguido escrevendo. Se ela trouxer de
// volta o que a pessoa digitou, o texto volta atrás sem aviso — e a bancada rápida nunca vê.
test('a resposta atrasada não desfaz o que se digitou depois', async ({ page }) => {
  await page.goto('/campanhas/1?tab=regras')
  await page.getByRole('button', { name: 'Nova regra' }).click()
  const editor = page.locator('dialog[open]')
  await expect(editor.getByLabel('Nome')).toBeVisible()

  let release: () => void = () => {}
  const held = new Promise<void>((resolve) => {
    release = resolve
  })
  let holding = true
  await page.route('**/regras-da-mesa/rascunho*', async (route) => {
    if (holding) {
      holding = false
      const reply = await route.fetch()
      await held
      await route.fulfill({ response: reply })
      return
    }
    await route.continue()
  })

  const answered = page.waitForResponse('**/regras-da-mesa/rascunho*')
  await editor.getByLabel('Em quê').selectOption({ label: 'Defesa' })
  await editor.getByLabel('Nome').fill('Escrita depois')
  await editor.getByLabel('Quanto').fill('7')
  release()
  await answered

  await expect(editor.getByLabel('Nome')).toHaveValue('Escrita depois')
  await expect(editor.getByLabel('Quanto')).toHaveValue('7')
  await editor.getByLabel('Quanto').blur()
  await expect(editor.getByText('+7 na Defesa')).toBeVisible()
})
