import { test as base, expect, type Page } from '@playwright/test'
import { sendGesture } from './gesture'
import { tidyUp } from './tidy'

/**
 * A MESA DESCARTÁVEL e os passos que chegam ao tabuleiro.
 *
 * Eles moram AQUI e não dentro de um spec porque **instrumento que mora dentro
 * de um chamador tem exatamente um chamador**: a alternativa era copiar
 * sessenta linhas de jornada, que divergem no primeiro dia em que um rótulo da
 * tela mudar.
 */

/**
 * O `test` de quem precisa de uma mesa só sua: `table` é o endereço dela, e a campanha é apagada no fim do caso,
 * levando a sessão e o tabuleiro junto. Abrir o tabuleiro numa sessão da semente mudaria o que os outros specs
 * encontram nela.
 *
 * @example test('…', async ({ page, table }) => { await setTheTable(page, table) })
 */
export const test = base.extend<{ table: string }>({
  table: async ({ page }, use) => {
    const name = `E2E Descartável ${Date.now()}-${Math.floor(Math.random() * 1e6)}`
    const created = await page.request.post('/api/campanhas', {
      data: { name, description: 'Criada e apagada pelo E2E.' },
    })
    expect(created.ok(), `criar a campanha descartável: ${created.status()}`).toBeTruthy()
    const campaign = (await created.json()).id as number
    const session = await page.request.post(`/api/campanhas/${campaign}/sessoes`, {
      data: { sessionNumber: 1, title: 'Sessão do E2E' },
    })
    expect(session.ok(), `criar a sessão descartável: ${session.status()}`).toBeTruthy()
    const { id } = (await session.json()) as { id: number }
    await use(`/campanhas/${campaign}/sessoes/${id}`)
    await tidyUp(`a campanha ${campaign}`, async () => {
      await page.request.delete(`/api/campanhas/${campaign}`)
    })
  },
})

type TableSetup = {
  /** O nome e o PV de cada um. Sem PV a linha da fila não desenha barra nem passos. */
  combatants?: Record<string, number>
  /** Põe todos no mapa. Sem peça, a camada de MOVER não é desenhada e nada cobre nada. */
  onTheMap?: boolean
  /** Começa a cena e a vez. Fora da iniciativa o mestre não propõe movimento: toda peça pousa direto. */
  inTurn?: boolean
}

/**
 * Deixa a mesa com o tabuleiro aberto e o que `setup` pedir, tudo por pedido, e abre a página uma vez.
 *
 * @example await setTheTable(page, table, { combatants: { Ogro: 30 }, onTheMap: true })
 */
export async function setTheTable(page: Page, table: string, setup: TableSetup = {}): Promise<void> {
  const does = async (path: string, data = {}) =>
    expect(await sendGesture(page, table + path, data), `${path} foi recusado`).toBe('')
  await does('/tabuleiro/abrir', { new_place: 'Taverna do E2E', new_ground: 'stone' })
  for (const [name, hp] of Object.entries(setup.combatants ?? {})) {
    await does('/iniciativa/adicionar', { new_name: name, new_initiative: 10, new_hp: hp, new_type: 'npc' })
  }
  if (setup.onTheMap) await does('/tabuleiro/pecas', { map_selection: (await combatantIds(page, table)).join(',') })
  if (setup.inTurn) {
    await does('/cena/iniciar/acao')
    await does('/iniciativa/proxima-vez')
  }
  await page.goto(table)
  // A CENA e não o PLANO: o plano é uma origem de tamanho zero, e o Playwright chama de invisível todo elemento sem
  // caixa. Quem tem o retângulo é a janela que recorta.
  await expect(page.locator('.board-scene'), 'o tabuleiro não abriu').toBeVisible()
  const tokens = setup.onTheMap ? Object.keys(setup.combatants ?? {}).length : 0
  await expect(page.locator('.board-token'), 'as peças não entraram no mapa').toHaveCount(tokens)
}

/** Os ids de quem está na fila, lidos da página do mestre. */
export async function combatantIds(page: Page, table: string): Promise<string[]> {
  const html = await (await page.request.get(table)).text()
  return [...new Set([...html.matchAll(/commandfor="combatant-([^"]+)"/g)].map((found) => found[1]))]
}

/**
 * Acrescenta UM combatente à fila pelo Adicionar do mestre.
 *
 * O `hp` é opcional porque o formulário o trata assim, e a diferença importa:
 * sem ele a linha não desenha barra de vital nenhuma, e um guarda que precise
 * ver o número mudar mediria uma linha que não tem número.
 *
 * Os campos vão pelo ID e não pelo rótulo: "Nome" e "PV" existem em mais de um
 * diálogo da mesa, e o `getByLabel` casaria todos.
 */
export async function putACombatantInTheTracker(
  page: Page,
  displayName: string,
  hp?: number,
): Promise<void> {
  await page.getByRole('button', { name: 'Adicionar à fila' }).first().click()
  const dialog = page.locator('#gm-add')
  await expect(dialog, 'o Adicionar não abriu').toHaveAttribute('open', '')
  await dialog.getByRole('button', { name: 'Combatente' }).click()
  await page.locator('#gm-new-name').fill(displayName)
  if (hp !== undefined) {
    await page.locator('#gm-new-hp').fill(String(hp))
  }
  await dialog.getByRole('button', { name: 'Adicionar à fila' }).click()
  await expect(dialog, 'o Adicionar não fechou').not.toHaveAttribute('open', '')
  // O diálogo fecha ANTES de o servidor responder, e quem segue sem a linha na tela mede uma fila sem ela.
  await expect(page.locator('#table-tracker').getByText(displayName).first(), 'a linha não chegou à fila').toBeVisible()
}

/**
 * Mostra o TABULEIRO do mestre nas larguras em que as superfícies se revezam
 * (abaixo de 1024 a mesa abre na Fila). No desktop as três estão à
 * vista, e a barra das superfícies nem aparece.
 */
export async function showTheBoard(page: Page): Promise<void> {
  const surface = page
    .getByRole('navigation', { name: 'Superfícies do mestre' })
    .getByRole('button', { name: 'Tabuleiro' })
  if (await surface.isVisible()) await surface.click()
}

/**
 * Escolhe um PINCEL de terreno: na mesa do mestre eles moram atrás do Terreno,
 * numa fileira que abre e fecha (ALE-522).
 */
export async function pickBrush(page: Page, label: string): Promise<void> {
  await page.getByRole('navigation', { name: 'Ferramentas do mapa' }).getByRole('button', { name: /^Terreno/ }).click()
  await page.getByRole('group', { name: 'Espécies de terreno' }).getByRole('button', { name: label }).click()
}
