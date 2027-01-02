import { expect, type Locator, type Page } from '@playwright/test'
import { setTheTable, showTheBoard, test } from './support/table'

/**
 * A VISTA 2,5D: o mapa inclinado, com as peças em pé.
 *
 * E2E porque o que pode quebrar é a conta entre a tela e o chão, e só o navegador projeta um no outro. Quem confere a conta é a
 * projeção DELE: o que se pôs na casa tem de aparecer debaixo do ponto em que se clicou.
 */
test.use({ storageState: '.auth/user.json' })

const tiltButton = (page: Page) => page.getByRole('button', { name: 'Vista 2,5D' })

async function tilts(page: Page): Promise<void> {
  await tiltButton(page).click()
  await expect(tiltButton(page)).toHaveAttribute('aria-pressed', 'true')
  await settles(page)
}

/** Espera o giro do chão acabar: no meio dele a casa ainda está andando na tela. */
const settles = (page: Page) =>
  page.locator('.board-floor').evaluate((floor) => Promise.all(floor.getAnimations().map((turn) => turn.finished)))

/** O meio da caixa na tela. */
async function middleOf(target: Locator): Promise<{ x: number; y: number }> {
  const box = await target.boundingBox()
  if (!box) throw new Error('sem caixa na tela')
  return { x: box.x + box.width / 2, y: box.y + box.height / 2 }
}

test('a vista começa em 2D, inclina no botão, e o aparelho lembra', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 30 }, onTheMap: true })
  const floor = page.locator('.board-floor')
  await expect(floor, 'a vista padrão é a 2D').toHaveCSS('transform', 'none')
  await tilts(page)
  await expect(floor).toHaveCSS('transform', /matrix3d/)
  await page.reload()
  await expect(tiltButton(page), 'o aparelho esqueceu a vista').toHaveAttribute('aria-pressed', 'true')
  await tiltButton(page).click()
  await expect(floor, 'o botão não volta para o 2D').toHaveCSS('transform', 'none')
})

test('na vista inclinada o clique cai na casa debaixo do dedo, perto e longe', async ({ page, table }) => {
  await setTheTable(page, table)
  await tilts(page)
  await page.getByRole('navigation', { name: 'Ferramentas do mapa' }).getByRole('button', { name: 'Marcar' }).click()
  const markers = page.locator('button.board-marker')
  const clicksAt = async (across: number, down: number) => {
    const scene = await page.locator('.board-scene').boundingBox()
    if (!scene) throw new Error('o mapa não tem caixa')
    const [x, y] = [scene.x + scene.width * across, scene.y + scene.height * down]
    const placed = await markers.count()
    await page.mouse.click(x, y)
    await expect(markers).toHaveCount(placed + 1)
    const box = await markers.nth(placed).boundingBox()
    if (!box) throw new Error('o marcador não tem caixa')
    const where = `clicar em ${across}, ${down} pôs o marcador em outro lugar`
    expect(Math.abs(x - box.x - box.width / 2), where).toBeLessThanOrEqual(box.width / 2 + 1)
    expect(Math.abs(y - box.y - box.height / 2), where).toBeLessThanOrEqual(box.height / 2 + 1)
  }
  for (const [across, down] of [[0.3, 0.3], [0.8, 0.35], [0.5, 0.5], [0.25, 0.8]]) await clicksAt(across, down)
  for (let i = 0; i < 2; i++) await page.getByRole('button', { name: 'Afastar a mesa' }).click()
  for (const [across, down] of [[0.65, 0.4], [0.7, 0.75]]) await clicksAt(across, down)
})

test('a peça pega pela cabeça acompanha o dedo e pousa onde foi solta', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 30 }, onTheMap: true })
  await page.getByLabel('Centralizar nas peças').click()
  await tilts(page)
  const token = page.locator('.board-token').first()
  const foot = await middleOf(token)
  const head = await middleOf(token.locator('.board-disc'))
  expect(head.y, 'o papel não está em pé na casa').toBeLessThan(foot.y - 5)
  await page.mouse.move(head.x, head.y)
  await page.mouse.down()
  await page.mouse.move(head.x + 130, head.y - 90, { steps: 5 })
  const near = async (slack: number, message: string) =>
    expect
      .poll(async () => {
        const now = await middleOf(token)
        return Math.max(Math.abs(now.x - foot.x - 130), Math.abs(now.y - foot.y + 90))
      }, { message })
      .toBeLessThan(slack)
  await near(3, 'a peça não acompanha o dedo')
  await page.mouse.up()
  // Solta, ela vai para a casa mais perto: no máximo meia casa de distância.
  await near(26, 'a peça pousou longe do dedo')
})

test('arrastar a vista inclinada mantém o chão debaixo do dedo', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 30 }, onTheMap: true })
  await page.getByLabel('Centralizar nas peças').click()
  await tilts(page)
  await page.getByRole('navigation', { name: 'Ferramentas do mapa' }).getByRole('button', { name: 'Vista' }).click()
  const token = page.locator('.board-token').first()
  const grabbed = await middleOf(token)
  await page.mouse.move(grabbed.x, grabbed.y)
  await page.mouse.down()
  await page.mouse.move(grabbed.x - 120, grabbed.y - 100, { steps: 5 })
  await page.mouse.up()
  const now = await middleOf(token)
  expect(Math.hypot(now.x - grabbed.x + 120, now.y - grabbed.y + 100), 'o chão escorregou debaixo do dedo').toBeLessThan(4)
})

test('no celular, o menu da peça no fundo do mapa cabe na tela e não encolhe', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 30 }, onTheMap: true })
  await page.setViewportSize({ width: 390, height: 844 })
  await showTheBoard(page)
  const token = page.locator('.board-token').first()
  const verbs = page.getByRole('group', { name: 'O que fazer com Ogro do E2E' }).getByRole('button')
  const opensTheMenu = async () => {
    await page.getByLabel('Centralizar nas peças').click()
    await page.locator('.board-scene').hover({ position: { x: 100, y: 400 } })
    await page.mouse.wheel(0, 130)
    await token.click({ button: 'right' })
    await expect(verbs.first()).toBeVisible()
    return Promise.all((await verbs.all()).map((verb) => verb.boundingBox()))
  }
  const flat = await opensTheMenu()
  await page.getByRole('button', { name: 'Fechar o menu de Ogro do E2E' }).click()
  await tilts(page)
  for (const [i, box] of (await opensTheMenu()).entries()) {
    if (!box) throw new Error('o verbo não tem caixa')
    const name = await verbs.nth(i).getAttribute('aria-label')
    expect(box.x, `${name} saiu pela esquerda`).toBeGreaterThanOrEqual(0)
    expect(box.x + box.width, `${name} saiu pela direita`).toBeLessThanOrEqual(390)
    expect(box.width, `${name} mudou de tamanho com a distância`).toBeCloseTo(flat[i]?.width ?? 0, 0)
    expect(box.height, `${name} mudou de tamanho com a distância`).toBeCloseTo(flat[i]?.height ?? 0, 0)
  }
  await page.getByRole('button', { name: 'Fechar o menu de Ogro do E2E' }).click()
  await expect(verbs.first(), 'o menu não respondeu ao toque').toBeHidden()
})

test('na Tela da mesa o botão só aparece enquanto o mouse se mexe', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 30 }, onTheMap: true })
  await page.goto(`${table}/tela`)
  const float = page.locator('.ds-display-tilt')
  await expect(float).toHaveCSS('opacity', '0')
  await page.mouse.move(300, 300)
  await page.mouse.move(340, 320)
  await expect(float).toHaveCSS('opacity', '1')
  await tilts(page)
  await expect(page.locator('.board-floor')).toHaveCSS('transform', /matrix3d/)
  await expect(float, 'o botão ficou em cima do mapa').toHaveCSS('opacity', '0')
})
