import { expect, test } from '@playwright/test'
import { medeOContraste } from './support/contrast'
import { measureDsTouchTargets } from './support/ds-floors'

/**
 * O BUSCADOR DO LIVRO: ⌃K abre uma caixa que procura nas 1.072 entradas do
 * livro de uma vez, em qualquer cena (ALE-264).
 *
 * E2E porque a garantia é de TECLADO, e teclado só o navegador de verdade mede.
 * Por CDP, `element.focus()` move o `document.activeElement` sem disparar o
 * evento `focus` quando a janela não tem foco do sistema — automação de aba mede
 * silêncio e parece medir ausência de comportamento. Foi assim que este mesmo
 * atalho pareceu quebrado durante a implementação: o ⌃K por CDP não chegava à
 * página, e um evento sintético provou que o ouvinte estava certo o tempo todo.
 *
 * O que ele NÃO precisa medir aqui: o ranqueamento e o corte, que são regra e
 * moram em `web/finder/finder_test.go` — a camada mais barata que os segura.
 */
test.use({ storageState: '.auth/user.json' })

const CAIXA = '#finder'
const CAMPO = '#finder-field'
const ACHADO = '[data-resultado]'

// AMOSTRAGEM e não enumeração: o atalho mora na CASCA, então provar que ele
// funciona em duas cenas de formas diferentes — o Hub (casca título) e o
// bestiário (casca densa, e que já tem busca própria) — vale para as vinte.
const CENAS = [
  { nome: 'hub', url: '/' },
  { nome: 'bestiário', url: '/mestre/bestiario' },
]

for (const scene of CENAS) {
  test(`⌃K abre o buscador na cena de ${scene.nome}`, async ({ page }) => {
    await page.setViewportSize({ width: 1400, height: 900 })
    await page.goto(scene.url)

    // O CONTROLE: a caixa existe no documento e está FECHADA. Sem ele, "abriu"
    // seria verdade sobre uma caixa que nasce aberta, e a asserção não mediria
    // o atalho.
    await expect(page.locator(CAIXA)).toHaveCount(1)
    expect(await page.locator(CAIXA).evaluate((d: HTMLDialogElement) => d.open)).toBe(false)

    await page.keyboard.press('Control+k')

    expect(await page.locator(CAIXA).evaluate((d: HTMLDialogElement) => d.open)).toBe(true)
    // O foco tem de cair no CAMPO: uma caixa que abre e não recebe o que se
    // digita é pior que caixa nenhuma — a próxima tecla iria para a cena atrás.
    await expect(page.locator(CAMPO)).toBeFocused()
  })
}

// No celular o ⌃K não existe: a lupa da barra do topo é o único caminho. A
// FICHA porque é a barra mais cheia, e onde a lupa a mais pode quebrar a linha.
test('no celular, a lupa da barra do topo abre o buscador na ficha', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto('/personagens/1')
  const bar = page.locator('header').first()
  const lupa = bar.getByRole('button', { name: 'Buscar no livro' })
  const menu = bar.getByRole('button', { name: 'Quem é, nível e aparência' })

  // A barra segue numa linha só: a lupa e o ⋯ no mesmo topo. Quebrada, o ⋯
  // desceria para baixo do nome.
  const [lupaBox, menuBox] = [await lupa.boundingBox(), await menu.boundingBox()]
  expect(lupaBox?.y, 'a lupa e o ⋯ da ficha têm de ficar na mesma linha').toBe(menuBox?.y)

  expect(await page.locator(CAIXA).evaluate((d: HTMLDialogElement) => d.open)).toBe(false)
  await lupa.click()
  expect(await page.locator(CAIXA).evaluate((d: HTMLDialogElement) => d.open)).toBe(true)
  await expect(page.locator(CAMPO)).toBeFocused()
  await page.keyboard.type('lobo')
  await expect(page.locator(ACHADO).first()).toHaveText(/Lobo/)
})

test('a seta desce do campo para o primeiro achado e o Enter abre a cena', async ({ page }) => {
  await page.setViewportSize({ width: 1400, height: 900 })
  await page.goto('/')
  await page.keyboard.press('Control+k')
  await page.keyboard.type('abalado')

  const first = page.locator(ACHADO).first()
  await expect(first).toHaveText(/Abalado/)

  await page.keyboard.press('ArrowDown')
  await expect(first).toBeFocused()

  await page.keyboard.press('Enter')
  // `waitForURL` e NUNCA `networkidle` depois de uma tecla que navega: o
  // segundo volta ANTES de a navegação começar, e a asserção leria a URL velha.
  await page.waitForURL(/\/mestre\/condicoes\?/)
  await expect(page.locator('#finder')).toHaveCount(1)
})

test('o Enter no campo abre o primeiro achado sem passar pelas setas', async ({ page }) => {
  await page.setViewportSize({ width: 1400, height: 900 })
  await page.goto('/')
  await page.keyboard.press('Control+k')
  await page.keyboard.type('lobo')

  await expect(page.locator(ACHADO).first()).toHaveText(/Lobo/)
  await page.keyboard.press('Enter')

  await page.waitForURL(/\/mestre\/bestiario\?criatura=/)
})

test('o Esc fecha a caixa e devolve a cena', async ({ page }) => {
  await page.setViewportSize({ width: 1400, height: 900 })
  // Uma cena COM `data-voltar`: é o que dá ao Esc um lugar para onde levar, e é
  // isso que o caso protege. O bestiário, que ele usava, não tem, e lá o Esc não
  // navegava nunca — a asserção não tinha como falhar.
  await page.goto('/campanhas/nova')
  await expect(
    page.locator('[data-slot="scene-shell"]'),
    'a cena perdeu o data-voltar: o Esc não teria para onde levar, e o caso não mediria nada',
  ).toHaveAttribute('data-voltar', '/campanhas')
  await page.keyboard.press('Control+k')
  await page.keyboard.type('abal')
  await expect(page.locator(ACHADO).first()).toBeVisible()

  // E a cena continua onde estava: o Esc do diálogo não pode subir para o
  // `data-voltar` da casca e levar a pessoa para o Hub. Ler o endereço não
  // basta: logo depois do Esc a navegação já SAIU, mas o endereço ainda é o
  // velho. O que a denuncia é o pedido de documento, que o `onEscape` dispara
  // dentro do próprio `keydown`.
  const navigations: string[] = []
  page.on('request', (r) => {
    if (r.isNavigationRequest() && r.frame() === page.mainFrame()) navigations.push(r.url())
  })
  await page.keyboard.press('Escape')

  await expect(page.locator(CAIXA)).not.toHaveAttribute('open')
  expect(navigations, 'o Esc da caixa subiu para a casca e navegou').toEqual([])
  expect(page.url()).toContain('/campanhas/nova')
})

/**
 * A caixa da busca tem o fundo de diálogo, e não o da página: o `scene-ds` que ela leva para
 * valer nas telas não migradas também traz o fundo da página, e venceria o dela.
 */
test('a busca tem o fundo de diálogo, como as outras caixas', async ({ page }) => {
  await page.setViewportSize({ width: 1400, height: 900 })
  await page.goto('/')
  const dialogPaint = (id: string) =>
    page.locator(`#${id}`).evaluate((e) => getComputedStyle(e).backgroundColor)
  // O CONTROLE é o diálogo do kit na mesma tela, escrito sem o `scene-ds` próprio.
  expect(await dialogPaint('finder')).toBe(await dialogPaint('entry-in-dialog'))
  expect(await dialogPaint('book-in-dialog')).toBe(await dialogPaint('entry-in-dialog'))
})

test('o achado selecionado é só o fundo, sem contorno', async ({ page }) => {
  await page.setViewportSize({ width: 1400, height: 900 })
  await page.goto('/')
  await page.keyboard.press('Control+k')
  await page.keyboard.type('abalado')
  const first = page.locator(ACHADO).first()
  await expect(first).toHaveText(/Abalado/)

  // O CONTROLE é o fundo da caixa: sem ele, "tem fundo" seria verdade sobre o de sempre, e o
  // mostrador não testemunharia a seleção.
  const resting = await page.locator(CAIXA).evaluate((e) => getComputedStyle(e).backgroundColor)

  await page.keyboard.press('ArrowDown')
  await expect(first).toBeFocused()
  const measure = await first.evaluate((e) => ({
    outline: getComputedStyle(e).outlineStyle,
    shadow: getComputedStyle(e).boxShadow,
    background: getComputedStyle(e).backgroundColor,
  }))
  expect(measure.outline, 'o selecionado desenhou contorno').toBe('none')
  expect(measure.shadow, 'o selecionado desenhou borda por sombra').toBe('none')
  expect(measure.background, 'o selecionado não muda de fundo').not.toBe(resting)
})

/**
 * Com a busca aberta, o que ela desenha passa nos pisos do Tempestade. O laço de aparência
 * só mede a página com a caixa FECHADA, e um guarda só mede o que ele visita.
 */
test.describe('os pisos com a busca aberta', () => {
  test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true })

  for (const colorScheme of ['light', 'dark'] as const) {
    test(`a busca aberta passa nos pisos em ${colorScheme}`, async ({ page }) => {
      await page.emulateMedia({ colorScheme })
      await page.goto('/')
      await page.waitForLoadState('networkidle')
      await page.evaluate(() => {
        ;(document.getElementById('finder') as HTMLDialogElement).showModal()
      })
      await page.locator(CAMPO).fill('fogo')
      await expect(page.locator(ACHADO).first()).toBeVisible()

      const contrast = await medeOContraste(page)
      expect(contrast.medidos, 'o medidor quase não achou texto').toBeGreaterThan(10)
      expect(contrast.falhas, 'texto abaixo do AA com a busca aberta').toEqual([])
      const touch = await measureDsTouchTargets(page)
      expect(touch.falhas, 'alvo menor que 44×44 na busca').toEqual([])
    })
  }
})
