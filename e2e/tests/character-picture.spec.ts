import { expect, type Page, test } from '@playwright/test'
import { sheetOf } from './support/characters'
import { tidyUp } from './support/tidy'

/**
 * A IMAGEM DO PERSONAGEM: escolher, enquadrar e guardar.
 *
 * E2E porque o recorte é do navegador: quem abre o arquivo, o arrasta e escreve o quadrado reduzido é o canvas. Quem pode
 * trocar e o que se aceita estão presos em Go.
 */
test.use({ storageState: '.auth/user.json' })

/** Um personagem do mestre que nenhum outro spec abre. */
const INVENTOR = 'Inventor Genial Nv6'

/** Uma imagem deitada, a metade esquerda vermelha e a direita azul: a cor do centro diz para onde o recorte andou. */
async function redAndBlue(page: Page): Promise<Buffer> {
  const address = await page.evaluate(() => {
    const canvas = document.createElement('canvas')
    canvas.width = 800
    canvas.height = 400
    const pen = canvas.getContext('2d')
    if (!pen) throw new Error('sem canvas')
    pen.fillStyle = '#ff0000'
    pen.fillRect(0, 0, 400, 400)
    pen.fillStyle = '#0000ff'
    pen.fillRect(400, 0, 400, 400)
    return canvas.toDataURL('image/png')
  })
  return Buffer.from(address.split(',')[1], 'base64')
}

/** A cor do meio da imagem que a ficha mostra, e o lado dela em pixels. */
async function shownFace(page: Page): Promise<{ red: number; blue: number; side: number }> {
  return page.locator('.ds-sheet-head .ds-avatar .ds-face').evaluate(async (node) => {
    const image = node as HTMLImageElement
    await image.decode()
    const canvas = document.createElement('canvas')
    canvas.width = canvas.height = 1
    const pen = canvas.getContext('2d')
    pen?.drawImage(image, image.naturalWidth / 2, image.naturalHeight / 2, 1, 1, 0, 0, 1, 1)
    const [red, , blue] = pen?.getImageData(0, 0, 1, 1).data ?? [0, 0, 0]
    return { red, blue, side: image.naturalWidth }
  })
}

test('o dono enquadra uma imagem arrastando, e a ficha mostra o recorte dela', async ({ page }) => {
  await page.goto(await sheetOf(page, INVENTOR))
  await page.getByRole('button', { name: `Pôr uma imagem em ${INVENTOR}` }).click()
  const dialog = page.getByRole('dialog', { name: 'Imagem do personagem' })
  const keep = dialog.getByRole('button', { name: 'Guardar' })
  await expect(keep, 'sem imagem escolhida não há o que guardar').toBeDisabled()

  const chooser = dialog.locator('#picture-file')
  await chooser.setInputFiles({ name: 'anotacoes.txt', mimeType: 'text/plain', buffer: Buffer.from('oi') })
  await expect(dialog.locator('[data-picture-crop=sheet] [data-picture-problem]')).toContainText('“anotacoes.txt” não é uma imagem')
  await chooser.setInputFiles({ name: 'enorme.png', mimeType: 'image/png', buffer: Buffer.alloc(11 * 1024 * 1024) })
  await expect(dialog.locator('[data-picture-crop=sheet] [data-picture-problem]')).toContainText('tem 11 MB, e o limite são 10 MB')

  await chooser.setInputFiles({ name: 'metades.png', mimeType: 'image/png', buffer: await redAndBlue(page) })
  await expect(keep).toBeEnabled()
  await expect(dialog.locator('[data-picture-crop=sheet] [data-picture-problem]')).toBeHidden()

  // Puxar a imagem para a direita traz para o centro o que estava à esquerda: o vermelho.
  const frame = await dialog.locator('[data-picture-crop=sheet] [data-picture-frame]').boundingBox()
  if (!frame) throw new Error('o recorte não tem caixa')
  const [x, y] = [frame.x + frame.width / 2, frame.y + frame.height / 2]
  await page.mouse.move(x, y)
  await page.mouse.down()
  await page.mouse.move(x + frame.width * 0.4, y, { steps: 5 })
  await page.mouse.up()
  await keep.click()

  try {
    await expect(page.locator('.ds-sheet-head .ds-avatar .ds-face')).toBeVisible()
    await expect(dialog).toBeHidden()
    const face = await shownFace(page)
    expect(face.red, `o centro do recorte saiu ${JSON.stringify(face)}`).toBeGreaterThan(200)
    expect(face.blue).toBeLessThan(60)
    expect(face.side).toBe(512)
  } finally {
    await tidyUp(`a imagem de ${INVENTOR}`, async () => {
      await page.getByRole('button', { name: `Trocar a imagem de ${INVENTOR}` }).click()
      await dialog.getByRole('button', { name: 'Tirar imagem' }).click()
      await expect(page.getByRole('button', { name: `Pôr uma imagem em ${INVENTOR}` })).toBeVisible()
    })
  }
})
