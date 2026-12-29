import { expect, type Page } from '@playwright/test'
import { test } from './support/attack'
import { sendGesture } from './support/gesture'

/**
 * AS NOTIFICAÇÕES DO MESTRE (ver GLOSSARY, **notificações**, **sino** e **aviso do pedido**).
 *
 * E2E porque o aviso é do navegador: ele nasce quando o fluxo remenda o pedido, some por tempo e guarda o que o
 * mestre abriu num invólucro que o remendo tem de deixar em paz. O que o sino conta é do servidor
 * (`table_gm_inbox_test.go`).
 */

const DESKTOP = { width: 1440, height: 900 }

/** Abre a mesa com o fluxo já ligado: sem ele o pedido chegaria antes de haver quem o anunciasse. */
async function opensTheTable(page: Page, table: string) {
  const stream = page.waitForResponse((r) => r.url().includes('/fluxo'))
  await page.goto(table)
  await stream
  return {
    attack: page.locator('[data-request="attack"]'),
    bell: page.getByRole('button', { name: /^Notificações:/ }),
    inbox: page.locator('#gm-inbox'),
  }
}

test.describe.configure({ mode: 'default' })
test.use({ attacker: 13 })

test('o golpe que chega avisa acima do sino, abre ali mesmo e continua aberto no passo seguinte', async ({ page, duel }) => {
  await page.setViewportSize(DESKTOP)
  const { attack, bell } = await opensTheTable(page, duel.table)
  await expect(attack).toBeHidden()

  await duel.attack()
  await expect(attack.getByText('Para julgar')).toBeVisible()
  await expect(attack.getByRole('button', { name: 'Acertou' }), 'o aviso mostra só a cabeça').toBeHidden()
  await expect(bell).toHaveAccessibleName('Notificações: 1 esperando')
  const [notice, ring] = [await attack.boundingBox(), await bell.boundingBox()]
  if (!notice || !ring) throw new Error('falta caixa ao aviso ou ao sino')
  expect(notice.y + notice.height, 'o aviso cobre o sino').toBeLessThanOrEqual(ring.y)

  await attack.getByText('Para julgar').click()
  await attack.getByRole('button', { name: 'Acertou' }).click()
  // O REMENDO QUE MUDA O PRÓPRIO PEDIDO: a cabeça trocar é o controle de que ele chegou.
  await expect(attack.getByText('Esperando o dano')).toBeVisible()
  await expect(attack.getByText('rola o dano'), 'o remendo recolheu o pedido que o mestre estava lendo').toBeVisible()
  await expect(bell, 'o dano é de quem atacou, e não espera o mestre').toHaveAccessibleName('Notificações: nada esperando')
})

test('o aviso some sozinho, o ponteiro em cima o segura, e o pedido continua no painel do sino', async ({ page, duel }) => {
  await page.setViewportSize(DESKTOP)
  // O RELÓGIO É O DO TESTE: esperar de verdade os segundos do aviso não mede nada a mais.
  await page.clock.install()
  const { attack, bell, inbox } = await opensTheTable(page, duel.table)
  await duel.attack()
  await expect(attack).toBeVisible()

  await attack.hover()
  await page.clock.runFor(20_000)
  await expect(attack, 'o aviso sumiu debaixo do ponteiro').toBeVisible()
  await page.mouse.move(DESKTOP.width - 5, 5)
  await page.clock.runFor(9_000)
  await expect(attack).toBeHidden()
  await expect(bell).toHaveAccessibleName('Notificações: 1 esperando')

  await bell.click()
  await expect(inbox.getByText('Esperando você', { exact: true })).toBeVisible()
  await expect(attack.getByRole('button', { name: 'Acertou' }), 'o painel abre com o primeiro pedido aberto').toBeVisible()
  await bell.click()
  await expect(attack).toBeHidden()
})

test('fechar o aviso não responde o pedido, e recarregar não o anuncia de novo', async ({ page, duel }) => {
  await page.setViewportSize(DESKTOP)
  const { attack, bell } = await opensTheTable(page, duel.table)
  await duel.attack()
  await attack.getByRole('button', { name: /^Fechar o aviso/ }).click()
  await expect(attack).toBeHidden()
  await expect(bell).toHaveAccessibleName('Notificações: 1 esperando')

  await opensTheTable(page, duel.table)
  await expect(bell).toHaveAccessibleName('Notificações: 1 esperando')
  await expect(attack).toBeHidden()
})

test('com o painel aberto, o que abre fica em andamento e não conta no sino', async ({ page, table }) => {
  await page.setViewportSize(DESKTOP)
  const { bell, inbox } = await opensTheTable(page, table)
  await bell.click()
  await expect(inbox.getByText('Nada esperando você.')).toBeVisible()

  expect(await sendGesture(page, `${table}/teste-estendido/abrir`, { ext_name: 'Atravessar o Pântano', ext_required: 5, ext_each: false })).toBe('')
  await expect(inbox.getByText('Em andamento')).toBeVisible()
  await expect(inbox.getByText('Esperando você', { exact: true })).toBeHidden()
  await expect(bell).toHaveAccessibleName('Notificações: nada esperando')
  await inbox.getByRole('button', { name: 'Marcar um sucesso', exact: true }).click()
  await expect(inbox.locator('.ds-float-count')).toHaveText('1/5')
})

test('no celular não há sino nem painel: o ataque fica no fluxo, com a cabeça à vista', async ({ page, duel }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  const { attack, bell } = await opensTheTable(page, duel.table)
  await duel.attack()
  const card = page.locator('#table-attack')
  await expect(card.getByText('Para julgar')).toBeVisible()
  await expect(bell).toBeHidden()
  await expect(attack.getByRole('button', { name: /^Fechar o aviso/ })).toBeHidden()
  expect((await card.boundingBox())?.height ?? 0, 'só a cabeça fica à vista').toBeLessThan(100)

  await card.getByRole('button', { name: 'Abrir o ataque' }).click()
  await expect(page.locator('#attack-sheet').getByRole('button', { name: 'Acertou' })).toBeVisible()
})
