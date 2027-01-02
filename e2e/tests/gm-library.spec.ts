import { expect, type Page } from '@playwright/test'
import { moduleOf } from './support/desk'
import { sendGesture } from './support/gesture'
import { setTheTable, test } from './support/table'

/**
 * A BIBLIOTECA do mestre (ver GLOSSARY).
 *
 * E2E pelo que o Go não vê: a busca e a escolha moram no navegador, o item vai ao mapa pelo ponteiro, e quem lê o arquivo é a
 * ilha.
 */
test.use({ storageState: '.auth/user.json', viewport: { width: 1440, height: 900 } })

const imageOf = (page: Page, name: string) => page.locator(`.board-token[aria-label^="${name}"] img`).first()

// O `scene.js` chega depois do resto de propósito: é a carga lenta, em que o filtro rodava antes da função que ele chama e
// morria até recarregar.
test('a busca da Biblioteca filtra mesmo quando o script da cena demora a chegar', async ({ page, table }) => {
  await page.route(/\/static\/scene\.js/, async (route) => {
    await new Promise((arrives) => setTimeout(arrives, 400))
    await route.continue()
  })
  await page.goto(`${table}/biblioteca`)
  await page.getByRole('searchbox', { name: 'Buscar imagem' }).fill('xyz')
  await expect(page.getByText('Nenhuma imagem com este nome.').filter({ visible: true })).toHaveCount(1)
})

test('achar uma imagem pronta sem o acento e pelo grupo, arrastá-la ao mapa e trocar a imagem da peça', async ({ page, table }) => {
  await setTheTable(page, table)
  await page.getByRole('button', { name: 'Biblioteca', exact: true }).click()
  const library = moduleOf(page, 'Biblioteca')
  await library.getByRole('button', { name: 'Objetos', exact: true }).click()
  await library.getByRole('searchbox', { name: 'Buscar imagem' }).fill('BAU')
  const furniture = library.getByRole('region', { name: 'Móveis e cenário' })
  const chest = furniture.getByRole('button', { name: 'Baú', exact: true })
  await expect(chest).toBeVisible()
  await expect(furniture.getByRole('button', { name: 'Barril', exact: true }), 'a busca não escondeu os outros').toBeHidden()

  const scene = page.locator('.board-scene').first()
  await chest.dragTo(scene, { targetPosition: { x: 250, y: 200 } })
  await expect(imageOf(page, 'Baú')).toHaveAttribute('src', /library\/wesnoth\/bau\.webp/)

  await library.getByRole('searchbox', { name: 'Buscar imagem' }).fill('xyz')
  await expect(library.getByText('Nenhuma imagem com este nome.').filter({ visible: true })).toHaveCount(1)
  await library.getByRole('searchbox', { name: 'Buscar imagem' }).fill('')

  await page.locator('.board-token[aria-label^="Baú"]').first().click({ button: 'right' })
  await page.getByRole('link', { name: 'Trocar a imagem de Baú' }).click()
  await expect(library.getByText('Escolhendo a imagem de Baú')).toBeVisible()
  await library.getByRole('button', { name: 'Criaturas', exact: true }).click()
  await library.getByRole('combobox', { name: 'Grupo de Criaturas' }).selectOption('Silhuetas')
  await expect(library.getByRole('region', { name: 'Goblinoides' }), 'o seletor não escondeu os outros grupos').toBeHidden()
  await library.getByRole('button', { name: 'Goblin', exact: true }).click()
  await expect(imageOf(page, 'Baú')).toHaveAttribute('src', /library\/goblin\.svg/)
  await expect(library.getByText('Escolhendo a imagem de')).toBeHidden()

  await library.getByRole('button', { name: 'Chãos', exact: true }).click()
  await library.getByRole('searchbox', { name: 'Buscar imagem' }).fill('gram')
  await library.getByRole('button', { name: 'Grama', exact: true }).click()
  await expect(library.getByRole('button', { name: 'Grama', exact: true })).toHaveAttribute('aria-pressed', 'true')
  await expect(page.locator('.board-texture').first()).toHaveCSS('background-image', /grass\.webp/)
  await expect(library.getByRole('group', { name: 'Chãos' }).getByRole('button').filter({ visible: true }), 'trocar o chão desfez a busca').toHaveCount(1)
})

test('enviar várias imagens de uma vez, pôr uma em pé e de fundo, e apagá-la com aviso', async ({ page, table }) => {
  await setTheTable(page, table)
  await page.getByRole('button', { name: 'Biblioteca', exact: true }).click()
  const library = moduleOf(page, 'Biblioteca')
  await library.getByRole('button', { name: 'Minhas', exact: true }).click()
  const name = `Moinho do E2E ${Date.now()}`
  const png = async (colour: string) =>
    Buffer.from(
      (
        await page.evaluate((fill) => {
          const canvas = Object.assign(document.createElement('canvas'), { width: 600, height: 400 })
          const pen = canvas.getContext('2d')
          if (!pen) throw new Error('sem canvas')
          pen.fillStyle = fill
          pen.fillRect(0, 0, 600, 400)
          pen.fillText(String(Math.random()), 20, 20)
          return canvas.toDataURL('image/png')
        }, colour)
      ).split(',')[1],
      'base64',
    )
  await library.locator('[data-upload-file]').setInputFiles([
    { name: `${name} A.png`, mimeType: 'image/png', buffer: await png('#3a6b4a') },
    { name: 'notas.pdf', mimeType: 'application/pdf', buffer: Buffer.from('oi') },
    { name: `${name} B.png`, mimeType: 'image/png', buffer: await png('#6b4a3a') },
  ])
  await expect(library.getByRole('button', { name: `${name} A` })).toBeVisible()
  await expect(library.getByRole('button', { name: `${name} B` })).toBeVisible()
  await expect(library.getByRole('alert').filter({ hasText: 'notas.pdf' })).toBeVisible()

  try {
    await library.getByRole('button', { name: `${name} A` }).click()
    await library.getByRole('button', { name: 'Pôr como peça' }).click()
    await page.locator('.board-scene').click({ position: { x: 250, y: 300 } })
    await expect(imageOf(page, `${name} A`)).toBeVisible()
    await library.getByRole('button', { name: 'Borda e altura' }).click()
    const dialog = page.getByRole('dialog', { name: 'Imagem no mapa' })
    await dialog.getByRole('switch', { name: /Sem borda/ }).click()
    await expect(dialog.getByText('A imagem tem fundo'), 'a imagem cheia não foi avisada').toBeVisible()
    await dialog.getByRole('button', { name: 'Guardar' }).click()
    await expect(page.locator(`.board-token[aria-label^="${name} A"]`), 'a peça do mapa aberto não ficou em pé').toHaveAttribute('data-doll', '')
    await library.getByRole('button', { name: 'Pôr de fundo' }).click()
    await expect(page.locator('.board-map > img').first()).toBeVisible()
    await library.getByRole('button', { name: 'Apagar', exact: true }).click()
    await expect(library.getByText(/Em uso em: .*mesa da sessão/)).toBeVisible()
    await library.getByRole('button', { name: 'Apagar mesmo assim' }).click()
    await expect(library.getByRole('button', { name: `${name} A` })).toHaveCount(0)
    await expect(page.locator('.board-map > img')).toHaveCount(0)
    await expect(page.locator(`.board-token[aria-label^="${name} A"]`), 'a peça sumiu junto com a imagem').toHaveCount(1)
  } finally {
    // Lidas de uma vez: cada apagar encolhe a lista, e a espera pela que já saiu esconderia o erro do caso.
    const left = library.locator('[data-library-piece*="picture:"]').filter({ hasText: name })
    for (const piece of await left.evaluateAll((pieces) => pieces.map((found) => found.getAttribute('data-library-piece') ?? '{}'))) {
      await sendGesture(page, `${table}/biblioteca/imagens/${JSON.parse(piece).image.replace('picture:', '')}/apagar`, {})
    }
  }
})

test('no rascunho, a Biblioteca arrasta no desktop e põe a peça com dois toques no celular', async ({ page }) => {
  const created = await page.request.post('/api/campanhas', { data: { name: `E2E biblioteca ${Date.now()}`, description: '' } })
  const campaign = (await created.json()).id as number
  try {
    const place = await page.request.post(`/campanhas/${campaign}/lugares/novo`, { form: { name: 'Clareira do E2E', ground: 'stone' }, maxRedirects: 0 })
    await page.goto(place.headers().location)
    await page.getByRole('button', { name: 'Biblioteca', exact: true }).click()
    const library = page.getByRole('complementary', { name: 'Biblioteca' })
    await library.getByRole('button', { name: 'Bugbear', exact: true }).dragTo(page.locator('.board-scene'), { targetPosition: { x: 300, y: 250 } })
    await expect(imageOf(page, 'Bugbear')).toHaveAttribute('src', /library\/allen\/bugbear\.webp/)

    await page.locator('.board-token[aria-label^="Bugbear"]').click({ button: 'right' })
    await page.getByRole('button', { name: 'Trocar a imagem de Bugbear' }).click()
    await library.getByRole('button', { name: 'Ogro jovem', exact: true }).click()
    await expect(imageOf(page, 'Bugbear')).toHaveAttribute('src', /library\/wesnoth\/ogro-jovem\.webp/)

    await page.setViewportSize({ width: 390, height: 800 })
    await library.getByRole('button', { name: 'Troll', exact: true }).click()
    await expect(library, 'o painel ficou por cima do mapa').toBeHidden()
    await expect(page.getByRole('status').filter({ hasText: 'Toque na casa onde entra' })).toContainText('Troll')
    await page.locator('.board-scene').click({ position: { x: 200, y: 200 } })
    await expect(imageOf(page, 'Troll')).toBeVisible()
  } finally {
    await page.request.delete(`/api/campanhas/${campaign}`)
  }
})
