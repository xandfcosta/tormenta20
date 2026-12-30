import { expect } from '@playwright/test'
import { setTheTable, test } from './support/table'

/**
 * Onde moram, no desktop, a cena, a sessão e o descanso: o módulo Cena, o painel que o indicador da sessão abre e o
 * pé da página do Grupo. Os três no celular são do `gm-phone.spec.ts`.
 *
 * E2E porque quem liga o menu ao módulo é a ilha.
 */
test.use({ storageState: '.auth/user.json', viewport: { width: 1440, height: 900 } })

test('o módulo Cena entra pelo menu de módulos, começa, troca e encerra a cena', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 30 } })

  await page.getByRole('button', { name: 'Módulos' }).click()
  await page.getByRole('button', { name: 'Pôr Cena na mesa' }).click()
  const scene = page.getByRole('region', { name: 'Cena', exact: true })
  await expect(scene.getByText('Fora de cena')).toBeVisible()

  await scene.getByRole('button', { name: 'Exploração' }).click()
  await expect(scene.getByText('Cena de exploração')).toBeVisible()
  await scene.getByRole('button', { name: 'Ação', exact: true }).click()
  await expect(scene.getByText('Cena de ação')).toBeVisible()
  await expect(scene.getByRole('button', { name: 'Ação', exact: true }), 'a cena em curso não está marcada').toHaveAttribute('aria-pressed', 'true')

  await scene.getByRole('button', { name: 'Teste estendido' }).click()
  await expect(page.locator('dialog#gm-extended')).toBeVisible()
  await page.keyboard.press('Escape')

  await scene.getByRole('button', { name: 'Encerrar a cena' }).click()
  await expect(scene.getByText('Fora de cena')).toBeVisible()
  await expect(page.locator('#table-tracker').getByText('Ogro do E2E').first(), 'encerrar a cena esvaziou a fila').toBeVisible()
})

test('o indicador abre a Sessão, que renomeia, põe no ar e tira do ar', async ({ page, table }) => {
  await setTheTable(page, table)
  const indicator = page.getByRole('button', { name: /Sessão 1/ })
  await indicator.click()
  const panel = page.getByRole('region', { name: 'Sessão 1', exact: true })
  const title = panel.getByLabel('Título')
  await expect(title, 'o campo não abriu com o título de agora').toHaveValue('Sessão do E2E')

  await title.fill('A ponte partida')
  await panel.getByRole('button', { name: 'Salvar' }).click()
  await panel.getByRole('button', { name: 'Iniciar' }).click()
  await expect(panel.getByText('Ao vivo')).toBeVisible()
  await expect(panel.getByText(/^\d\d:\d\d$/), 'o painel não diz quando começou').toBeVisible()
  await panel.getByRole('button', { name: 'Encerrar' }).click()
  await expect(panel.getByRole('button', { name: 'Reabrir' }), 'a sessão não saiu do ar').toBeVisible()

  await page.reload()
  await indicator.click()
  await expect(title).toHaveValue('A ponte partida')
})

test('o descanso de dia mora no pé da página do Grupo', async ({ page, table }) => {
  await page.goto(`${table}/grupo`)
  await page.getByText('Descanso de dia').click()
  await page.getByRole('button', { name: 'Confortável' }).click()
  const rested = page.waitForRequest((request) => request.url().endsWith('/descanso/dia'))
  await page.getByRole('button', { name: 'Descansar' }).click()
  expect((await rested).postDataJSON().rest_quality).toBe('confortavel')
  await expect(page.getByRole('button', { name: 'Descansar' }), 'a escolha não se recolheu').toBeHidden()
})
