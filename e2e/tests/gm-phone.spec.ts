import { expect, type Page } from '@playwright/test'
import { setTheTable, test } from './support/table'

/**
 * A MESA DO MESTRE NO CELULAR: as superfícies que cabem na barra, as que moram no Mais, e o que desce para o polegar.
 *
 * E2E porque quem troca o desktop pelo celular é a largura, e quem mostra uma superfície é um sinal: o HTML do servidor
 * tem as duas formas o tempo todo.
 */
test.use({ storageState: '.auth/user.json' })

const bar = (page: Page) => page.getByRole('navigation', { name: 'Superfícies do mestre' })
const surface = (page: Page, name: string) => page.getByRole('region', { name, exact: true })

/** Monta a mesa no desktop, onde ela confere o tabuleiro à vista, e só então a estreita. */
async function onThePhone(page: Page, ...setup: Parameters<typeof setTheTable> extends [Page, ...infer Rest] ? Rest : never): Promise<void> {
  await setTheTable(page, ...setup)
  await page.setViewportSize({ width: 390, height: 844 })
}

test('as ferramentas abrem dentro da mesa, com a barra e a vez à vista', async ({ page, context, table }) => {
  await onThePhone(page, table, { inTurn: true, combatants: { 'Ogro do E2E': 30, 'Lobo do E2E': 12 } })

  await bar(page).getByRole('button', { name: 'Bestiário' }).click()
  await surface(page, 'Bestiário').getByRole('searchbox').fill('ogro')
  await expect(surface(page, 'Bestiário').getByText('Ogro', { exact: true }).first()).toBeVisible()
  await expect(surface(page, 'Fila'), 'a Fila ficou embaixo do Bestiário').toBeHidden()

  await bar(page).getByRole('button', { name: 'Grupo' }).click()
  await expect(surface(page, 'Grupo').getByText('Descanso de dia')).toBeVisible()
  await expect(bar(page).getByRole('button', { name: 'Grupo' })).toHaveAttribute('aria-current', 'page')
  await expect(page.locator('#table-commands').getByRole('button', { name: /^Próximo/ }), 'passar a vez sumiu fora da Fila').toBeVisible()

  await bar(page).getByRole('button', { name: 'Bestiário' }).click()
  await expect(surface(page, 'Bestiário').getByRole('searchbox'), 'a busca se perdeu ao trocar de superfície').toHaveValue('ogro')
  expect(context.pages(), 'uma ferramenta abriu outra aba').toHaveLength(1)
})

test('o Mais leva ao que se usa menos, e fechar volta para onde o mestre estava', async ({ page, context, table }) => {
  await onThePhone(page, table, { inTurn: true, combatants: { 'Ogro do E2E': 30 } })
  await bar(page).getByRole('button', { name: 'Grupo' }).click()

  const more = page.getByRole('region', { name: 'Mais superfícies' })
  await bar(page).getByRole('button', { name: 'Mais' }).click()
  await expect(more.getByRole('button'), 'a Cena, que é a que mais se procura ali, vem primeiro').toHaveText(['Cena', 'Elenco', 'Perigos', 'Tabelas', 'Biblioteca', 'Notas'])
  const next = page.locator('#table-commands').getByRole('button', { name: /^Próximo/ })
  const [sheet, turn] = [await more.boundingBox(), await next.boundingBox()]
  expect(sheet && turn && sheet.y + sheet.height <= turn.y, `o Mais cobre a vez: ${JSON.stringify({ sheet, turn })}`).toBeTruthy()
  await expect(more.getByRole('link', { name: 'Tela da mesa' })).toBeVisible()

  await more.getByRole('button', { name: 'Elenco' }).click()
  await expect(more, 'o Mais ficou por cima do que abriu').toBeHidden()
  await expect(bar(page).getByRole('button', { name: 'Mais' })).toHaveAttribute('aria-current', 'page')
  await surface(page, 'Elenco').getByRole('link', { name: 'Do bestiário' }).click()
  await expect(surface(page, 'Bestiário')).toBeVisible()
  expect(context.pages(), 'o elo do Elenco abriu outra aba').toHaveLength(1)

  await bar(page).getByRole('button', { name: 'Grupo' }).click()
  await bar(page).getByRole('button', { name: 'Mais' }).click()
  await more.getByRole('button', { name: 'Cena' }).click()
  await surface(page, 'Cena').getByRole('button', { name: 'Encerrar a cena' }).click()
  await expect(surface(page, 'Cena').getByText('Fora de cena')).toBeVisible()
  await surface(page, 'Cena').getByRole('button', { name: 'Fechar Cena' }).click()
  await expect(surface(page, 'Grupo')).toBeVisible()
})

// No celular e não na mesa larga: é onde a fileira dos grupos é mais larga que a tela e empurra os cartões para fora.
test('as Tabelas cabem na tela, e rolar não troca o grupo aberto', async ({ page, table }) => {
  await onThePhone(page, table)
  await bar(page).getByRole('button', { name: 'Mais' }).click()
  await page.getByRole('region', { name: 'Mais superfícies' }).getByRole('button', { name: 'Tabelas' }).click()
  const tables = surface(page, 'Tabelas')
  const groups = tables.getByRole('group', { name: 'Grupos de tabelas' }).getByRole('button')
  for (const group of await groups.all()) {
    await group.click()
    const spill = await tables.evaluate((root) => {
      const edge = root.getBoundingClientRect().right
      return [...root.querySelectorAll('*')].filter((node) => node.getBoundingClientRect().right > edge).map((node) => node.className || node.tagName)
    })
    expect(spill, `o grupo ${await group.innerText()} passa da tela`).toEqual([])
  }

  await groups.filter({ hasText: 'Buscas' }).click()
  await tables.getByRole('button', { name: /^3 sucessos/ }).click()
  await expect(tables.getByText('Segunda recompensa')).toBeVisible()
  await expect(tables.getByText('Rolar d20').first(), 'a resposta da rolagem trouxe de volta os outros grupos').toBeHidden()

  await groups.filter({ hasText: 'Viagem' }).click()
  await tables.getByLabel('Distância (km)').fill('100')
  await expect(tables.getByText('2 dias e 6 h 13 min')).toBeVisible()
  await groups.filter({ hasText: 'Buscas' }).click()
  await expect(tables.getByText('Segunda recompensa'), 'a conta da viagem apagou a busca').toBeVisible()
})

test('fora de cena, a linha do turno começa uma, e em cena ela diz de quem é a vez', async ({ page, table }) => {
  await onThePhone(page, table, { combatants: { 'Ogro do E2E': 30, 'Lobo do E2E': 12 } })
  const turn = page.locator('#table-commands')
  await turn.getByRole('button', { name: 'Iniciar uma cena de Ação' }).click()
  await turn.getByRole('button', { name: /^Começar/ }).click()

  const now = turn.locator('.ds-turn[aria-current="true"]')
  await expect(now).toBeVisible()
  const first = await now.innerText()
  await turn.getByRole('button', { name: /^Próximo/ }).click()
  await expect(now, 'a faixa não andou').not.toHaveText(first)
  await expect(page.locator('#table-header').getByRole('list'), 'a faixa continua em cima também').toBeHidden()
})

test('o nome da sessão abre o painel dela, que põe no ar e tira', async ({ page, table }) => {
  await onThePhone(page, table)
  await page.locator('#table-header').getByRole('button', { name: /Sessão 1/ }).click()
  const panel = surface(page, 'Sessão 1')
  await panel.getByRole('button', { name: 'Iniciar' }).click()
  await panel.getByRole('button', { name: 'Encerrar' }).click()
  await expect(panel.getByRole('button', { name: 'Reabrir' })).toBeVisible()
  const box = await panel.boundingBox()
  expect(box && box.x >= 0 && box.x + box.width <= 390, `o painel passa da tela: ${JSON.stringify(box)}`).toBeTruthy()
})

test('os elos de dentro da mesa levam à superfície, e não a outra aba', async ({ page, context, table }) => {
  await onThePhone(page, table)
  await page.getByRole('button', { name: 'Adicionar à fila' }).first().click()
  await page.locator('#gm-add').getByRole('button', { name: 'Bestiário' }).click()
  await expect(surface(page, 'Bestiário'), 'o Adicionar não levou ao Bestiário').toBeVisible()

  await page.locator('#table-header').getByRole('button', { name: /Sessão 1/ }).click()
  await surface(page, 'Sessão 1').getByRole('link', { name: 'ver o grupo' }).click()
  await expect(surface(page, 'Grupo'), 'o painel da sessão não levou ao Grupo').toBeVisible()
  await expect(surface(page, 'Sessão 1'), 'o painel ficou por cima do Grupo').toBeHidden()
  expect(context.pages()).toHaveLength(1)
})

test('a linha de quem age diz o que resta da vez, e reiniciar o combate pergunta antes', async ({ page, table }) => {
  await onThePhone(page, table, { inTurn: true, combatants: { 'Ogro do E2E': 30 } })
  const queue = surface(page, 'Fila')
  await expect(queue.locator('[aria-current="true"]')).toContainText('padrão e movimento')

  await bar(page).getByRole('button', { name: 'Mais' }).click()
  await page.getByRole('region', { name: 'Mais superfícies' }).getByRole('button', { name: 'Cena' }).click()
  await surface(page, 'Cena').getByRole('button', { name: 'Reiniciar o combate' }).click()
  const ask = page.getByRole('dialog', { name: 'Reiniciar o combate?' })
  await ask.getByRole('button', { name: 'Cancelar' }).click()
  await bar(page).getByRole('button', { name: 'Fila' }).click()
  await expect(queue.getByRole('button', { name: 'Abrir Ogro do E2E' }), 'cancelar esvaziou a fila').toBeVisible()

  await bar(page).getByRole('button', { name: 'Mais' }).click()
  await page.getByRole('region', { name: 'Mais superfícies' }).getByRole('button', { name: 'Cena' }).click()
  await surface(page, 'Cena').getByRole('button', { name: 'Reiniciar o combate' }).click()
  await ask.getByRole('button', { name: 'Reiniciar o combate' }).click()
  await expect(ask).toBeHidden()
  await bar(page).getByRole('button', { name: 'Fila' }).click()
  await expect(queue.getByText('A fila está vazia.')).toBeVisible()
})
