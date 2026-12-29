import { expect, type Page } from '@playwright/test'
import { boxOf, headOf, moduleOf } from './support/desk'
import { setTheTable, test } from './support/table'

/**
 * OS PRESETS da mesa do mestre (ver GLOSSARY): trocam a mesa, as bordas e as barras de uma vez, e moram na conta.
 *
 * E2E porque quem sabe o arranjo é o navegador, e o servidor só o guarda.
 */
test.use({ storageState: '.auth/user.json', viewport: { width: 1440, height: 900 } })

const list = (page: Page) => page.getByRole('region', { name: 'Presets' })
const openPresets = (page: Page) => page.getByRole('button', { name: 'Presets', exact: true }).click()
const dockWith = (page: Page, side: string, module: string) => page.getByRole('group', { name: `Módulos ${side}` }).getByRole('button', { name: module, exact: true })

test('o preset troca a mesa e as bordas, o Somar mantém o que está aberto, e o Desfazer devolve', async ({ page, table }) => {
  await setTheTable(page, table)
  await openPresets(page)
  await list(page).getByRole('button', { name: 'Preparo', exact: true }).click()
  await expect(moduleOf(page, 'Bestiário')).toBeVisible()
  await expect(moduleOf(page, 'Tabuleiro'), 'o preset não tirou o que não é dele').toBeHidden()
  await expect(list(page), 'a lista ficou aberta por cima da mesa').toBeHidden()

  await openPresets(page)
  await list(page).getByRole('button', { name: 'Somar Combate à mesa' }).click()
  for (const name of ['Bestiário', 'Tabuleiro', 'Fila']) await expect(moduleOf(page, name)).toBeVisible()
  const [bestiary, board] = [await boxOf(moduleOf(page, 'Bestiário')), await boxOf(moduleOf(page, 'Tabuleiro'))]
  const apart = bestiary.x + bestiary.width <= board.x + 1 || board.x + board.width <= bestiary.x + 1 || bestiary.y + bestiary.height <= board.y + 1 || board.y + board.height <= bestiary.y + 1
  expect(apart, 'o preset somado caiu por cima do que estava na mesa').toBe(true)

  await page.getByRole('button', { name: 'Desfazer' }).click()
  await expect(moduleOf(page, 'Tabuleiro')).toBeHidden()
})

test('a mesa guardada volta com as barras em outro aparelho, e apagar a tira da lista', async ({ page, table, browser }) => {
  const called = `Emboscada ${Date.now() % 100000}`
  await setTheTable(page, table)
  await page.getByRole('button', { name: 'Módulos', exact: true }).click()
  await page.getByRole('button', { name: 'Pôr Notas na barra de cima' }).click()
  await headOf(page, 'Fila').getByRole('button', { name: 'Tirar da mesa: Fila' }).click()
  await openPresets(page)
  await list(page).getByLabel('Nome do preset').fill(called)
  await list(page).getByRole('button', { name: 'Guardar como preset' }).click()
  await expect(list(page).getByRole('button', { name: called, exact: true })).toBeVisible()

  // OUTRO APARELHO é outro contexto: o arranjo guardado no primeiro não existe nele.
  const other = await browser.newContext({ storageState: '.auth/user.json', viewport: { width: 1440, height: 900 } })
  const there = await other.newPage()
  await there.goto(table)
  await expect(moduleOf(there, 'Fila')).toBeVisible()
  await openPresets(there)
  await list(there).getByRole('button', { name: called, exact: true }).click()
  await expect(moduleOf(there, 'Fila')).toBeHidden()
  await expect(moduleOf(there, 'Tabuleiro')).toBeVisible()
  await expect(dockWith(there, 'na barra de cima', 'Notas')).toBeVisible()

  await openPresets(there)
  // O nome repetido e o ✕ pedem um segundo toque: nenhum dos dois tem volta.
  const saved = list(there).getByRole('button', { name: called, exact: true })
  const nameField = list(there).getByLabel('Nome do preset')
  await nameField.fill(called)
  await list(there).getByRole('button', { name: 'Guardar como preset' }).click()
  await expect(list(there).getByRole('alert')).toContainText(called)
  await expect(list(there).getByRole('button', { name: 'Trocar o preset' })).toBeVisible()
  await nameField.fill(`${called} b`)
  await expect(list(there).getByRole('button', { name: 'Guardar como preset' }), 'mudar o nome não desfez a pergunta').toBeVisible()

  await list(there).getByRole('button', { name: `Apagar o preset ${called}` }).click()
  await list(there).getByRole('button', { name: 'Não apagar' }).click()
  await expect(saved).toBeVisible()
  await list(there).getByRole('button', { name: `Apagar o preset ${called}` }).click()
  await list(there).getByRole('button', { name: `Confirmar: apagar ${called}` }).click()
  await expect(list(there).getByRole('button', { name: called, exact: true })).toHaveCount(0)
  await other.close()
})

test('Alt com o número troca de preset sem mexer no mapa, e o nome vazio não guarda nada', async ({ page, table }) => {
  await setTheTable(page, table)
  await page.keyboard.press('Alt+3')
  await expect(moduleOf(page, 'Elenco')).toBeVisible()
  // O 3 sozinho liga a Régua do tabuleiro.
  await page.keyboard.press('Alt+2')
  const tools = page.getByRole('navigation', { name: 'Ferramentas do mapa' })
  await expect(tools.getByRole('button', { name: /^Mover/ }), 'o atalho do preset trocou a ferramenta do mapa').toHaveAttribute('aria-pressed', 'true')
  await openPresets(page)
  const before = await list(page).getByRole('button', { name: /^Somar/ }).count()
  await list(page).getByRole('button', { name: 'Guardar como preset' }).click()
  await expect(list(page).getByRole('alert')).toContainText('nome')
  expect(await list(page).getByRole('button', { name: /^Somar/ }).count()).toBe(before)
})
