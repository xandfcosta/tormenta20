import { expect, type Page } from '@playwright/test'
import { setTheTable, test } from './support/table'

/**
 * OS GESTOS DO TABULEIRO COM A MESA INFINITA FORA DE 100%.
 *
 * E2E porque a conta é do navegador: o `clientX` do ponteiro é medido na TELA, e a casa é medida no MAPA, que a mesa
 * encolhe junto com o módulo. Sem a escala no meio, a peça para onde o dedo não soltou e a conta do deslocamento sai
 * errada, sem erro em lugar nenhum.
 */
test.use({ storageState: '.auth/user.json' })

/** Afasta a mesa infinita até perto da metade. */
async function shrink(page: Page): Promise<void> {
  for (let i = 0; i < 4; i++) await page.getByRole('button', { name: 'Afastar a mesa' }).click()
  await expect(page.getByRole('button', { name: /^Zoom da mesa/ })).toHaveText('48%')
}

/** Onde o MAPA está e quanto vale uma casa dele, na tela. */
async function measured(page: Page): Promise<{ x: number; y: number; square: number; scale: number; left: number; top: number }> {
  return page.evaluate(() => {
    const scene = document.querySelector('.board-scene') as HTMLElement
    const read = (name: string) => Number.parseFloat(getComputedStyle(scene).getPropertyValue(name))
    const box = scene.getBoundingClientRect()
    const scale = box.width / scene.offsetWidth
    return { scale, x: read('--vista-x'), y: read('--vista-y'), square: read('--quadrado') * scale, left: box.left, top: box.top }
  })
}

test('arrastar a peça com a mesa encolhida para na casa debaixo do dedo', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 0 }, onTheMap: true, inTurn: true })
  await page.getByLabel('Centralizar nas peças').click()
  await shrink(page)
  const token = page.locator('.board-token').first()
  const box = await token.boundingBox()
  if (!box) throw new Error('a peça não tem caixa')
  const [x, y] = [box.x + box.width / 2, box.y + box.height / 2]
  const { square } = await measured(page)
  const start = await token.evaluate((node) => Number(getComputedStyle(node).getPropertyValue('--col')))
  await page.mouse.move(x, y)
  await page.mouse.down()
  for (let i = 1; i <= 3; i++) await page.mouse.move(x + i * square, y)
  await expect
    .poll(async () => Math.round(((await token.boundingBox())?.x ?? 0) - box.x), { message: 'a peça não acompanha o dedo' })
    .toBe(Math.round(3 * square))
  const proposed = page.waitForRequest((r) => r.url().endsWith('/parada'))
  await page.mouse.up()
  const from = JSON.parse((await proposed).postData() ?? '{}').from as { x: number }
  expect(from.x - start, 'a parada proposta não é a casa debaixo do dedo').toBe(3)
})

test('andar e aproximar o mapa com a mesa encolhida seguem o ponteiro', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 0 }, onTheMap: true })
  await shrink(page)
  await page.getByRole('navigation', { name: 'Ferramentas do mapa' }).getByRole('button', { name: 'Vista' }).click()
  const before = await measured(page)
  const [x, y] = [before.left + 250, before.top + 150]
  await page.mouse.move(x, y)
  await page.mouse.down()
  await page.mouse.move(x + 40, y + 20, { steps: 4 })
  await page.mouse.up()
  const panned = await measured(page)
  expect(before.x - panned.x, 'o mapa não andou o que o dedo andou').toBeCloseTo(40 / before.scale, 0)
  expect(before.y - panned.y, 'o mapa não andou o que o dedo andou').toBeCloseTo(20 / before.scale, 0)

  /** A casa, com fração, que está debaixo do ponteiro. */
  const under = (m: typeof panned) => ((x - m.left) / m.scale + m.x) / (m.square / m.scale)
  await page.mouse.move(x, y)
  await page.keyboard.down('Control')
  await page.mouse.wheel(0, -100)
  await page.keyboard.up('Control')
  await expect.poll(async () => (await measured(page)).square).toBeGreaterThan(panned.square)
  expect(under(await measured(page)), 'aproximar tirou a casa de debaixo do ponteiro').toBeCloseTo(under(panned), 1)
})

test('a mesa ampliada pede o mapa de fundo numa versão maior', async ({ page, table }) => {
  await setTheTable(page, table, { combatants: { 'Ogro do E2E': 0 }, onTheMap: true })
  await page.getByRole('button', { name: 'Mapa de fundo' }).click()
  const map = await page.evaluate(() => {
    const canvas = Object.assign(document.createElement('canvas'), { width: 3000, height: 1500 })
    return canvas.toDataURL('image/png')
  })
  await page
    .locator('[data-upload-file]')
    .setInputFiles({ name: 'moinho.png', mimeType: 'image/png', buffer: Buffer.from(map.split(',')[1], 'base64') })
  const chosen = () =>
    page.locator('.board-map > img').first().evaluate((node) => new URL((node as HTMLImageElement).currentSrc).search)
  await expect.poll(chosen, 'a 100%, o mapa de 704px').toBe('?largura=1024')
  for (let i = 0; i < 3; i++) await page.getByRole('button', { name: 'Aproximar a mesa' }).click()
  await expect.poll(chosen, 'a 173%, o mapa de 1217px').toBe('?largura=2048')
})
