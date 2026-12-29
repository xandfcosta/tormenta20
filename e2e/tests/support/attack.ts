import { expect, type Page } from '@playwright/test'
import { sendGesture } from './gesture'
import { test as base } from './table'
import { tidyUp } from './tidy'

const TARGET = 'Goblin Salteador'
/** O Porta-Estandarte da campanha 1: a oferta dele também é um pedido do mestre, e contaria no sino. */
const BANNER_BEARER = 47

type Duel = { table: string; player: Page; attack: () => Promise<void> }

/**
 * O `test` de quem precisa de um ATAQUE na mesa: `duel.table` é uma sessão nova da campanha 1, que tem mestre e
 * jogador, com o combate andando, e `duel.attack()` põe um golpe do JOGADOR (`duel.player`) esperando o mestre, que
 * é o `page`. A sessão é apagada no fim.
 *
 * CADA ARQUIVO ESCOLHE O SEU PERSONAGEM (`attacker`) entre os da campanha 1 que são do jogador da suíte, e roda um
 * caso depois do outro: a ação que o golpe gasta vale para o personagem em toda mesa, e dois arquivos em paralelo
 * com o mesmo recusariam o golpe um do outro.
 *
 * @example test.use({ attacker: 13 }); test('…', async ({ page, duel }) => { await page.goto(duel.table); await duel.attack() })
 */
export const test = base.extend<{ attacker: number; duel: Duel }>({
  attacker: [0, { option: true }],
  duel: async ({ page, browser, attacker }, use) => {
    const created = await page.request.post('/api/campanhas/1/sessoes', {
      data: { sessionNumber: 900 + Math.floor(Math.random() * 1e5), title: 'Duelo do E2E' },
    })
    expect(created.ok(), `criar a sessão: ${created.status()}`).toBeTruthy()
    const { id } = (await created.json()) as { id: number }
    const table = `/campanhas/1/sessoes/${id}`
    for (const [path, data] of [
      ['/cena/iniciar/acao', {}],
      [`/estandarte/${BANNER_BEARER}/pronto`, {}],
      [`/elenco/${attacker}/na-fila`, {}],
      // DO BESTIÁRIO, e não escrito à mão: a linha sem bloco não tem Defesa, e o ataque a recusa.
      ['/bestiario/enviar', { creature: 'goblin-salteador', entry_hp: 7, entry_initiative: 1, entry_copies: 1 }],
    ] as const) {
      expect(await sendGesture(page, table + path, data), `${path} foi recusado`).toBe('')
    }
    const target = await rowOf(page, table, TARGET)
    const seat = await browser.newContext({ storageState: '.auth/player.json', viewport: { width: 1440, height: 900 } })
    const player = await seat.newPage()
    await use({ table, player, attack: () => attackOnTurn({ gm: page, player }, table, target) })
    await seat.close()
    await tidyUp(`a sessão ${id}`, async () => {
      const gone = await page.request.delete(table)
      if (!gone.ok()) throw new Error(`apagar respondeu ${gone.status()}`)
    })
  },
})
test.use({ storageState: '.auth/user.json' })

/** O id da linha de `name` na fila, lido da folha dela na página do mestre. */
async function rowOf(page: Page, table: string, name: string): Promise<string> {
  await page.goto(table)
  const id = await page.evaluate((label) => {
    const sheet = [...document.querySelectorAll('dialog[id^="combatant-"]')].find((d) => d.querySelector('h2')?.textContent?.includes(label))
    return sheet?.id.replace(/^combatant-/, '') ?? ''
  }, name)
  expect(id, `o ${name} não entrou na fila`).not.toBe('')
  return id
}

/** Propõe o golpe contra `target`, passando a vez até ser a do personagem: são dois na fila. */
async function attackOnTurn({ gm, player }: { gm: Page; player: Page }, table: string, target: string): Promise<void> {
  let refusal = ''
  for (let turn = 0; turn < 3; turn++) {
    refusal = await sendGesture(player, `${table}/iniciativa/${target}/atacar`)
    if (refusal === '') return
    await sendGesture(gm, `${table}/iniciativa/proxima-vez`)
  }
  throw new Error(`o personagem não conseguiu atacar: ${refusal}`)
}
