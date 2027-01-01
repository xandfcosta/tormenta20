import { expect, type Page, test } from '@playwright/test'
import { sheetOf } from './support/characters'
import { tidyUp } from './support/tidy'

/**
 * O BONECO: a imagem da peça que fica em pé, sem borda.
 *
 * E2E porque quem acha o desenho dentro do arquivo, corta a margem e percebe o fundo é o canvas do navegador. Quem pode pôr, e em
 * que mapas ela aparece, está preso em Go.
 */
test.use({ storageState: '.auth/user.json' })

/** Um personagem do mestre que nenhum outro spec abre. */
const NECROMANCER = 'Necromante Nv12 Magias'

/** Um arquivo PNG de 400×400: o boneco é uma faixa verde de 100×200 no meio, e o resto é transparente ou `background`. */
async function greenFigure(page: Page, background = ''): Promise<Buffer> {
  const address = await page.evaluate((behind) => {
    const canvas = Object.assign(document.createElement('canvas'), { width: 400, height: 400 })
    const pen = canvas.getContext('2d')
    if (!pen) throw new Error('sem canvas')
    if (behind) {
      pen.fillStyle = behind
      pen.fillRect(0, 0, 400, 400)
    }
    pen.fillStyle = '#00c000'
    pen.beginPath()
    pen.ellipse(200, 200, 50, 100, 0, 0, Math.PI * 2)
    pen.fill()
    return canvas.toDataURL('image/png')
  }, background)
  return Buffer.from(address.split(',')[1], 'base64')
}

test('o dono põe um boneco na peça: a margem sai, o fundo avisa, e a altura muda sem enviar de novo', async ({ page }) => {
  await page.goto(await sheetOf(page, NECROMANCER))
  const face = page.getByRole('button', { name: new RegExp(`a? imagem (em|de) ${NECROMANCER}`) })
  const dialog = page.getByRole('dialog', { name: 'Imagem do personagem' })
  const opensTheMap = async () => {
    await face.click()
    await dialog.getByRole('button', { name: 'No mapa' }).click()
  }
  await opensTheMap()
  await dialog.getByRole('button', { name: 'Outra imagem' }).click()
  const keep = dialog.getByRole('button', { name: 'Guardar' })
  await expect(keep, 'sem imagem não há o que guardar').toBeDisabled()

  const chooser = dialog.locator('#piece-file')
  const warning = dialog.getByText('A imagem tem fundo')
  await chooser.setInputFiles({ name: 'retrato.png', mimeType: 'image/png', buffer: await greenFigure(page, '#ffffff') })
  await expect(warning).toBeVisible()
  await expect(keep, 'o fundo avisa, e não impede').toBeEnabled()
  await chooser.setInputFiles({ name: 'boneco.png', mimeType: 'image/png', buffer: await greenFigure(page) })
  await expect(warning).toBeHidden()

  const figure = dialog.locator('.ds-doll-stage .ds-doll-figure')
  const height = dialog.getByRole('slider', { name: 'Altura' })
  const shown = async () => (await figure.boundingBox())!.height
  const middle = await shown()
  await height.fill('1')
  expect(await shown(), 'a altura não cresceu no palco').toBeGreaterThan(middle * 1.15)
  const sent = page.waitForRequest((request) => request.url().includes('/imagem/peca'))
  await keep.click()

  try {
    const posted = (await sent).postDataJSON()
    const size = await page.evaluate(async (address) => {
      const image = new Image()
      image.src = address
      await image.decode()
      return [image.naturalWidth, image.naturalHeight]
    }, posted.picture_data)
    expect(size[0], `a margem transparente ficou: ${size}`).toBeLessThan(110)
    expect(size[1]).toBeLessThan(210)
    await expect(dialog).toBeHidden()

    await opensTheMap()
    await expect(height).toHaveValue('1')
    await expect(figure).toBeVisible()
    const again = page.waitForRequest((request) => request.url().includes('/imagem/peca'))
    await height.fill('0')
    await keep.click()
    expect((await again).postDataJSON().picture_data, 'mudar a altura reenviou a imagem').toBe('')
    await expect(dialog).toBeHidden()
  } finally {
    await tidyUp(`o boneco de ${NECROMANCER}`, async () => {
      await opensTheMap()
      await dialog.getByRole('button', { name: 'A da ficha' }).click()
      await dialog.getByRole('button', { name: 'Guardar' }).click()
      await expect(dialog).toBeHidden()
    })
  }
})
