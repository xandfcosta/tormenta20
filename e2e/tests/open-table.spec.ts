import { type BrowserContext, expect, type Page, test } from '@playwright/test'
import { offCentre, ONE_SQUARE } from './support/board-centre'
import { expectNothingIsPaintedAndThenHidden, recordNodesBornShown } from './support/born-visible'
import { expectOneFocusRing } from './support/focus'
import { sendGesture } from './support/gesture'
import { expectKeyboardReachesEveryScroller } from './support/keyboard-scroll'
import { putACombatantInTheTracker } from './support/table'
import { expectNoHorizontalOverflow, VIEWPORTS } from './support/viewports'

/**
 * A MESA COM O COMBATE E O MAPA ABERTOS, dos dois lados. Nenhuma sessão da semente chega assim, então o registro de
 * cenas do `appearance.spec` não a alcança.
 *
 * O palco é montado PELA TELA, e é aqui que os diálogos de abrir o tabuleiro, de acrescentar e de pôr no mapa são
 * usados de verdade: o preparo dos outros specs vai por pedido.
 *
 * Numa mesa SÓ deste arquivo — a 11, do Clã do Machado Rubro, onde o jogador tem o Bárbaro Furioso.
 */
const MESA = '/campanhas/8/sessoes/11'
const OGRO = 'Ogro do Painel'

// Os casos dividem o palco, e em paralelo cada worker montaria o seu na mesma mesa.
test.describe.configure({ mode: 'default' })

let gm: BrowserContext
let player: BrowserContext

test.beforeAll(async ({ browser }) => {
  const viewport = { width: 1280, height: 800 }
  gm = await browser.newContext({ storageState: '.auth/user.json', viewport })
  player = await browser.newContext({ storageState: '.auth/player.json', viewport })
  const page = await gm.newPage()
  const does = async (path: string) =>
    expect(await sendGesture(page, MESA + path), `${path} foi recusado`).toBe('')
  await does('/iniciativa/por-no-mapa')
  await page.goto(MESA)
  await page.getByRole('button', { name: 'Abrir tabuleiro' }).click()
  // `exact` porque o `getByLabel` casa por pedaço, e o diálogo do acervo se chama "Lugares da campanha".
  await page.getByLabel('Lugar', { exact: true }).fill('Taverna do E2E')
  await page.getByRole('button', { name: 'Abrir', exact: true }).click()
  await expect(page.locator('.board-scene'), 'o tabuleiro não abriu').toBeVisible()

  await putACombatantInTheTracker(page, OGRO)
  await page.getByRole('button', { name: 'Pôr no mapa', exact: true }).first().click()
  // As fichas já vêm escolhidas neste diálogo; o ogro, que é NPC, não.
  const populate = page.locator('#populate')
  await populate.getByRole('button', { name: OGRO }).click()
  await populate.getByRole('button', { name: 'Pôr no mapa', exact: true }).click()
  await expect(page.locator('.board-token'), 'o ogro e o bárbaro não entraram no mapa').toHaveCount(2)
  await does('/cena/iniciar/acao')

  const watching = await player.newPage()
  await watching.goto(MESA)
  for (let turn = 0; turn < 4 && !(await watching.locator('.ds-your-turn').isVisible()); turn++) {
    await does('/iniciativa/proxima-vez')
    await watching.reload()
  }
  await expect(watching.locator('.ds-your-turn'), 'a vez não chegou ao bárbaro').toBeVisible()
  await Promise.all([page.close(), watching.close()])
})

test.afterAll(async () => {
  // O palco se desmonta: depois de uma falha o worker é outro, e ele monta tudo de novo nesta mesma mesa.
  const page = await gm.newPage()
  await page.goto(MESA)
  for (const path of ['/cena/encerrar', '/tabuleiro/encerrar', '/combate/reiniciar']) await sendGesture(page, MESA + path)
  await Promise.all([gm.close(), player.close()])
})

for (const [side, contextOf] of [
  ['o mestre', () => gm],
  ['o jogador', () => player],
] as Array<[string, () => BrowserContext]>) {
  test(`para ${side}, a mesa em combate chega sem piscar, acende um foco só e cabe em todo formato`, async () => {
    const page: Page = await contextOf().newPage()
    await recordNodesBornShown(page)
    await page.goto(MESA)
    await expect(page.locator('.board-token-on-turn'), 'o mapa não chegou com a vez').toHaveCount(1)
    await expectNothingIsPaintedAndThenHidden(page, `na mesa em combate, para ${side}`)
    await expectOneFocusRing(page, `na mesa em combate, para ${side}`, 6)
    await expectNoHorizontalOverflow(page, VIEWPORTS)
    await page.setViewportSize({ width: 1200, height: 700 })
    await expectKeyboardReachesEveryScroller(page, `na mesa em combate, para ${side}`)
    await page.close()
  })
}

// O bárbaro e o ogro ocupam nove casas, que cabem em 1280px e não em 390px.
for (const [width, height, middle, selector] of [
  [1280, 800, 'com o grupo no meio, que cabe na tela', '.board-token'],
  [390, 844, 'na peça dele, porque o grupo não cabe na tela', '.board-token-on-turn'],
] as const) {
  test(`para o jogador, em ${width}px o mapa abre ${middle}`, async () => {
    const page = await player.newPage()
    await page.setViewportSize({ width, height })
    await page.goto(MESA)
    await page.getByRole('button', { name: 'Tabuleiro', exact: true }).click()
    await expect.poll(() => offCentre(page, selector)).toBeLessThanOrEqual(ONE_SQUARE)
    await page.close()
  })
}

/**
 * AGIR NO TABULEIRO: tocar na peça de outro escolhe o alvo da vez e abre o painel das ações.
 *
 * O gesto é de PONTEIRO numa peça do mapa, e o painel é a superfície Ações posta por cima do tabuleiro pelo CSS
 * (`ds-board-panel`). O Go confere os atributos no HTML; só o navegador diz se o toque chega à peça, se o painel
 * aparece onde a pessoa está, e se o ✕ o fecha sem desfazer o alvo.
 */
test('tocar na peça de outro escolhe o alvo da vez e abre o painel das ações', async () => {
  const page = await player.newPage()
  await page.goto(MESA)
  // O GESTO, pela tela: a aba Tabuleiro, o enquadrar e o toque na peça do ogro.
  await page.getByRole('navigation', { name: 'Superfícies da sessão' }).getByRole('button', { name: 'Tabuleiro' }).click()
  await page.getByRole('group', { name: 'Enquadrar o mapa' }).getByRole('button').first().click()
  await page.getByRole('button', { name: new RegExp(`^${OGRO} em `) }).click()

  const head = page.locator('.ds-board-target-head')
  await expect(head, 'o toque na peça não abriu o painel').toBeVisible()
  await expect(head).toContainText(OGRO)
  await expect(head, 'o cabeçalho não diz a distância').toContainText(/a \d+,\dm · /)
  const strike = page.locator('.ds-board-panel .ds-turn-action', { hasText: 'Atacar' }).first()
  await expect(strike, 'o painel não traz o golpe').toBeVisible()
  await expect(strike.getByRole('button', { name: 'Rolar' }), 'o golpe contra o alvo escolhido não está pronto').toBeEnabled()
  await expect(page.locator('.ds-board-panel').getByText('Mover', { exact: true }), 'o painel trouxe o que não pede alvo').toBeHidden()

  // O ✕ SÓ FECHA (decisão do dono): o alvo continua escolhido.
  await page.getByRole('button', { name: 'Fechar o painel' }).click()
  await expect(head, 'o ✕ não fechou o painel').toBeHidden()
  await expect(page.locator('.ds-board-panel'), 'o ✕ não fechou o painel').toBeHidden()
  const chosen = await page.locator('#table-turn-target select').inputValue()
  expect(chosen, 'o ✕ desfez o alvo escolhido').not.toBe('')
})
