import { expect } from '@playwright/test'
import { sendGesture } from './support/gesture'
import { setTheTable, test } from './support/table'

test('peças vizinhas de gente têm folga entre elas, e o objeto enche a casa', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { Ogro: 30, Goblin: 10 }, onTheMap: true })
  await putsObject(page, table, 'Porta', 0)
  await putsObject(page, table, 'Baú', 1)
  const box = async (name: string) => (await page.locator(`.board-token[aria-label^="${name} em"] .board-body`).boundingBox())!
  const [ogre, goblin, door, chest] = [await box('Ogro'), await box('Goblin'), await box('Porta'), await box('Baú')]
  const [left, right] = ogre.x < goblin.x ? [ogre, goblin] : [goblin, ogre]
  expect(right.x - (left.x + left.width), 'as duas peças se encostam').toBeGreaterThan(3)
  expect(Math.abs(chest.x - (door.x + door.width)), 'o objeto deixou um vão na casa').toBeLessThan(1)
})

test('o mestre abre e fecha o baú pelo menu da peça', async ({ page, table }) => {
  await setTheTable(page, table)
  await putsObject(page, table, 'Baú', 1)
  const chest = page.locator('.board-token[aria-label^="Baú em"]')
  for (const [verb, picture] of [['Abrir', /bau-aberto\./], ['Fechar', /bau\./]] as const) {
    await chest.click({ button: 'right' })
    await page.getByRole('button', { name: `${verb} Baú` }).click()
    await expect(chest.locator('img')).toHaveAttribute('src', picture)
  }
})

async function putsObject(page: Parameters<typeof setTheTable>[0], table: string, name: string, x: number) {
  const piece = { from: { x, y: 4 }, new_token_name: name, new_token_size: 'Médio', new_token_look: 'object' }
  expect(await sendGesture(page, `${table}/tabuleiro/pecas/nova`, piece), `${name} não entrou`).toBe('')
  await page.reload()
  await expect(page.locator(`.board-token[aria-label^="${name} em"]`)).toBeVisible()
}

test('o alvo do golpe tem o anel vermelho, e não o roxo do foco', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { Ogro: 30 }, onTheMap: true })
  // A classe à mão: o que se mede é a cor que vence na folha, e não o golpe que a acende.
  const color = await page.locator('.board-token').evaluate((token) => {
    token.classList.add('board-token-targeted')
    const probe = token.appendChild(document.createElement('i'))
    probe.style.color = 'var(--ds-map-danger-ink)'
    return { ring: getComputedStyle(token.querySelector('.board-body')!).outlineColor, red: getComputedStyle(probe).color }
  })
  expect(color.ring).toBe(color.red)
})
