import { expect, type Page, test } from '@playwright/test'
import { tidyUp } from './support/tidy'

/**
 * O MAPA DE FUNDO: escolher o arquivo, encaixar na grade e guardar.
 *
 * E2E porque quem lê, reduz e arrasta é o navegador. O que o servidor aceita, de quem é a imagem e o que o jogador vê estão
 * presos em Go. Na mesa e no rascunho o mapa e o cartão são os mesmos componentes: aqui se usa o rascunho, que é só deste
 * teste.
 */
test.use({ storageState: '.auth/user.json' })

async function anEmptyPlace(page: Page): Promise<{ address: string; remove: () => Promise<void> }> {
  const created = await page.request.post('/api/campanhas', {
    data: { name: `E2E mapa ${Date.now()}-${Math.floor(Math.random() * 1e6)}`, description: 'mapa de fundo' },
  })
  expect(created.ok(), `criar a campanha: ${created.status()}`).toBeTruthy()
  const campaign = (await created.json()).id as number
  const place = await page.request.post(`/campanhas/${campaign}/lugares/novo`, {
    form: { name: 'Moinho do E2E', ground: 'stone' },
    maxRedirects: 0,
  })
  return {
    address: place.headers().location,
    remove: async () => void (await page.request.delete(`/api/campanhas/${campaign}`)),
  }
}

/** Um mapa do dobro de largo que de alto, maior que o lado que se guarda. */
async function aWideMap(page: Page): Promise<Buffer> {
  const address = await page.evaluate(() => {
    const canvas = Object.assign(document.createElement('canvas'), { width: 5000, height: 2500 })
    const pen = canvas.getContext('2d')
    if (!pen) throw new Error('sem canvas')
    pen.fillStyle = '#3a6b4a'
    pen.fillRect(0, 0, 5000, 2500)
    return canvas.toDataURL('image/png')
  })
  return Buffer.from(address.split(',')[1], 'base64')
}

const mapImage = (page: Page) => page.locator('.board-plane-ground .board-map > img')

/** Espera o servidor responder ao gesto: antes disso, recarregar cancelaria a gravação. */
const saved = (page: Page, gesture: string) =>
  page.waitForResponse((answer) => answer.url().endsWith(gesture) && answer.request().method() === 'POST').then((answer) => answer.finished())

test('o mestre envia um mapa, encaixa na grade, e o encaixe fica gravado', async ({ page }) => {
  const place = await anEmptyPlace(page)
  try {
    await page.goto(place.address)
    await page.getByRole('button', { name: 'Mapa de fundo' }).click()
    const card = page.getByRole('region', { name: 'Mapa de fundo' })
    const chooser = card.locator('[data-upload-file]')
    await chooser.setInputFiles({ name: 'mapa.pdf', mimeType: 'application/pdf', buffer: Buffer.from('oi') })
    await expect(card.getByRole('status')).toContainText('“mapa.pdf” não é uma imagem')

    await chooser.setInputFiles({ name: 'moinho.png', mimeType: 'image/png', buffer: await aWideMap(page) })
    await expect(card.getByText('16 casas · 24 m')).toBeVisible()
    const pixelsAt = (address: 'src' | 'currentSrc') =>
      mapImage(page).evaluate(async (node, which) => {
        const answer = await fetch((node as HTMLImageElement)[which])
        const served = await createImageBitmap(await answer.blob())
        return [served.width, served.height]
      }, address)
    expect(await pixelsAt('src'), 'o navegador reduz antes de enviar, com a proporção').toEqual([4096, 2048])
    // O mapa ocupa 704px na tela: a versão que o navegador escolhe é a de 1024, quando o servidor acaba de fazê-la.
    await expect.poll(() => pixelsAt('currentSrc'), { timeout: 15_000 }).toEqual([1024, 512])

    // ARRASTAR: duas casas e meia para a direita, uma para baixo.
    const square = 44
    const before = await mapImage(page).boundingBox()
    if (!before) throw new Error('o mapa não tem caixa')
    const grab = { x: before.x + 200, y: before.y + 120 }
    await page.mouse.move(grab.x, grab.y)
    await page.mouse.down()
    await page.mouse.move(grab.x + square * 2.5, grab.y + square, { steps: 6 })
    const placed = saved(page, '/fundo/ajustar')
    await page.mouse.up()
    await placed
    const moved = await mapImage(page).boundingBox()
    expect(moved?.x).toBeCloseTo(before.x + square * 2.5, 0)
    expect(moved?.y).toBeCloseTo(before.y + square, 0)

    // AS SETAS movem um décimo de casa, sem tirar o canto do lugar.
    const frame = page.getByRole('group', { name: /Mapa de fundo: arraste/ })
    await frame.focus()
    const nudged = saved(page, '/fundo/ajustar')
    await page.keyboard.press('ArrowLeft')
    await nudged
    expect((await mapImage(page).boundingBox())?.x).toBeCloseTo(before.x + square * 2.4, 0)

    // A LARGURA: o canto estica com fração, e o botão volta à casa inteira.
    const corner = await page.locator('.board-map-corner').evaluate((node) => {
      const box = node.getBoundingClientRect()
      const scene = document.querySelector('.board-scene')?.getBoundingClientRect()
      return { x: box.x + box.width / 2, y: box.y + box.height / 2, inside: !!scene && box.right < scene.right }
    })
    expect(corner.inside, 'o canto do mapa saiu da tela, e o gesto não o alcança').toBe(true)
    await page.mouse.move(corner.x, corner.y)
    await page.mouse.down()
    await page.mouse.move(corner.x - square * 2.7, corner.y, { steps: 6 })
    const stretched = saved(page, '/fundo/ajustar')
    await page.mouse.up()
    await stretched
    await expect(card.getByText('13,3 casas · 20 m')).toBeVisible()
    const narrower = saved(page, '/fundo/ajustar')
    await card.getByRole('button', { name: 'Menos uma casa' }).click()
    await narrower
    await expect(card.getByText('12 casas · 18 m')).toBeVisible()

    const faded = saved(page, '/fundo/ajustar')
    await card.getByLabel('Linhas da grade').fill('0')
    await card.getByLabel('Linhas da grade').dispatchEvent('change')
    await faded
    await expect(page.locator('.board-grid')).toHaveCSS('opacity', '0')
    await card.getByRole('button', { name: 'Pronto' }).click()
    await expect(frame, 'pronto, o clique volta a ser do tabuleiro').toBeHidden()

    await page.reload()
    await expect(mapImage(page)).toHaveCSS('width', `${12 * square}px`)
    await expect(page.locator('.board-grid')).toHaveCSS('opacity', '0')

    // TIRADO do lugar, ele continua na conta e volta num toque.
    await page.getByRole('button', { name: 'Mapa de fundo' }).click()
    await card.getByRole('button', { name: 'Tirar' }).click()
    await expect(mapImage(page)).toHaveCount(0)
    await expect(card.getByRole('status'), 'o aviso do envio anterior não volta').toBeHidden()
    await card.getByRole('button', { name: 'Usar moinho' }).first().click()
    await expect(mapImage(page)).toBeVisible()
  } finally {
    await tidyUp('a campanha do mapa', place.remove)
  }
})
