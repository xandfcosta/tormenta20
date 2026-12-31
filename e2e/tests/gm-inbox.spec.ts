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

/** A mesa a 390 px, com a caixa do pedido e a da linha do turno, que é o que ele não pode cobrir. */
async function opensOnThePhone(page: Page, table: string) {
  await page.setViewportSize({ width: 390, height: 844 })
  const opened = await opensTheTable(page, table)
  return { ...opened, turn: page.locator('#table-commands'), bar: page.getByRole('navigation', { name: 'Superfícies do mestre' }) }
}

test('no celular o golpe sobe aberto acima da linha do turno, e responder o tira da frente', async ({ page, duel }) => {
  const { attack, bell, turn } = await opensOnThePhone(page, duel.table)
  await expect(bell, 'sem pedido nenhum, o sino só tomaria o lugar da faixa').toBeHidden()

  await duel.attack()
  await expect(attack.getByRole('button', { name: 'Acertou' })).toBeVisible()
  await expect(attack.getByText(/contra Defesa \d+\. O livro sugere (acerto|erro|crítico)[.:]/)).toBeVisible()
  await expect(bell).toHaveAccessibleName('Notificações: 1 esperando')
  const [card, line] = [await attack.boundingBox(), await turn.boundingBox()]
  expect(card && line && card.y + card.height <= line.y + 1, `o pedido cobre a linha do turno: ${JSON.stringify({ card, line })}`).toBeTruthy()

  await attack.getByRole('button', { name: 'Acertou' }).click()
  await expect(attack, 'respondido, ele continua tomando o mapa').toBeHidden()
  await expect(bell, 'o golpe espera o dano, e só o sino leva a ele').toHaveAccessibleName('Notificações: nada esperando')
})

test('no celular, recolher o golpe o deixa no sino, que o traz de volta em qualquer superfície', async ({ page, duel }) => {
  const { attack, bell, bar } = await opensOnThePhone(page, duel.table)
  await duel.attack()
  await attack.getByRole('button', { name: /^Abrir ou recolher o ataque/ }).click()
  await expect(attack).toBeHidden()
  await expect(bell).toHaveAccessibleName('Notificações: 1 esperando')

  await bar.getByRole('button', { name: 'Grupo' }).click()
  await bell.click()
  await expect(attack.getByRole('button', { name: 'Errou' })).toBeVisible()
  await expect(bell).toHaveAttribute('aria-expanded', 'true')
  await attack.getByRole('button', { name: 'Detalhes' }).click()
  await page.getByRole('dialog', { name: 'Detalhes do ataque' }).getByRole('button', { name: 'Cancelar o ataque' }).click()
  await expect(attack).toBeHidden()
  await expect(bell, 'sem pedido, o sino e o painel vazio ficaram na tela').toBeHidden()
  await expect(page.getByText('Nada esperando você.')).toBeHidden()
})
