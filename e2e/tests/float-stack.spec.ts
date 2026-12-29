import { expect, type Locator, type Page } from '@playwright/test'
import { sendGesture } from './support/gesture'
import { test as base } from './support/table'
import { tidyUp } from './support/tidy'

/**
 * A PILHA DOS CARTÕES DO MESTRE quando dois não cabem (ver GLOSSARY, **cartão flutuante**).
 *
 * E2E porque tudo aqui é medida do navegador: o teto é o topo real das superfícies, abaixo das faixas, e o lugar tem
 * de sobreviver ao primeiro remendo do fluxo. A sessão é nova e da campanha 1, que tem quem porte o Estandarte.
 */
const test = base.extend<{ crowded: string }>({
  crowded: async ({ page }, use) => {
    const created = await page.request.post('/api/campanhas/1/sessoes', { data: { sessionNumber: 900 + Math.floor(Math.random() * 1e5), title: 'Pilha do E2E' } })
    expect(created.ok(), `criar a sessão: ${created.status()}`).toBeTruthy()
    const { id } = (await created.json()) as { id: number }
    const session = `/campanhas/1/sessoes/${id}`
    expect(await sendGesture(page, `${session}/cena/iniciar/acao`)).toBe('')
    expect(await sendGesture(page, `${session}/perigos/sala-esmagadora/abrir`)).toBe('')
    await use(session)
    await tidyUp(`a sessão ${id}`, async () => {
      const gone = await page.request.delete(session)
      if (!gone.ok()) throw new Error(`apagar respondeu ${gone.status()}`)
    })
  },
})
test.use({ storageState: '.auth/user.json' })

type Edges = { top: number; bottom: number }

async function edges(box: Locator): Promise<Edges> {
  const found = await box.boundingBox()
  if (!found) throw new Error('sem caixa na tela')
  return { top: Math.round(found.y), bottom: Math.round(found.y + found.height) }
}

/** Abre a mesa com o fluxo já ligado: é o primeiro remendo dele que apagava o lugar dos cartões. */
async function opensTheTable(page: Page, table: string, size: { width: number; height: number }) {
  await page.setViewportSize(size)
  const stream = page.waitForResponse((r) => r.url().includes('/fluxo'))
  await page.goto(table)
  await stream
  const cards = { banner: page.locator('#table-banner'), marks: page.locator('#table-extended-marks') }
  await expect(cards.banner).toBeVisible()
  await expect(cards.marks).toBeVisible()
  return cards
}

/** Os dois cartões entre a faixa do perigo e a linha do turno, sem um pousar no outro. */
async function expectTheStackFits(page: Page): Promise<void> {
  await expect(async () => {
    const strip = await edges(page.locator('#table-extended'))
    const floor = await edges(page.locator('[data-float-floor]'))
    const stack = [await edges(page.locator('#table-banner')), await edges(page.locator('#table-extended-marks'))].sort((a, b) => a.top - b.top)
    expect(stack[0].top, 'o cartão de cima cobre a faixa do perigo').toBeGreaterThanOrEqual(strip.bottom)
    expect(stack[1].top, 'um cartão pousou em cima do outro').toBeGreaterThanOrEqual(stack[0].bottom)
    expect(stack[1].bottom, 'o cartão de baixo cobre a linha do turno').toBeLessThanOrEqual(floor.top)
  }).toPass({ timeout: 5000 })
}

test('os cartões que já estavam abertos ao carregar guardam o lugar depois do primeiro remendo', async ({ page, crowded }) => {
  await opensTheTable(page, crowded, { width: 1440, height: 1400 })
  await expectTheStackFits(page)
})

test('numa tela média, os dois cartões ficam abertos e o mais alto encolhe', async ({ page, crowded }) => {
  const { banner, marks } = await opensTheTable(page, crowded, { width: 1440, height: 900 })
  await expectTheStackFits(page)
  await expect(banner).not.toHaveAttribute('data-folded')
  await expect(marks).not.toHaveAttribute('data-folded')
  expect(await marks.evaluate((el) => el.scrollHeight - el.clientHeight), 'o cartão menor encolheu à toa').toBeLessThanOrEqual(0)
  // O que encolheu ainda se alcança, rolando por dentro.
  await banner.getByRole('button', { name: /^Pronto/ }).click({ trial: true })
})

test('numa tela baixa, o mais alto recolhe, e reabri-lo recolhe o outro', async ({ page, crowded }) => {
  const { banner, marks } = await opensTheTable(page, crowded, { width: 1280, height: 720 })
  const fold = (card: Locator) => card.locator('[data-float-fold]')
  await expect(fold(banner)).toHaveAttribute('aria-expanded', 'false')
  await expect(fold(marks)).toHaveAttribute('aria-expanded', 'true')
  await expectTheStackFits(page)

  await fold(banner).click()
  await expect(fold(banner), 'a seta não reabriu o cartão').toHaveAttribute('aria-expanded', 'true')
  await expect(fold(marks)).toHaveAttribute('aria-expanded', 'false')
  await expectTheStackFits(page)

  // Quem recolheu foi a falta de espaço, e não o mestre: sobrando espaço, os dois voltam abertos.
  await page.setViewportSize({ width: 1440, height: 1400 })
  await expect(fold(marks)).toHaveAttribute('aria-expanded', 'true')
  await expect(fold(banner)).toHaveAttribute('aria-expanded', 'true')
  await expectTheStackFits(page)
})

test('o cartão arrastado para fora da pilha volta ao tamanho dele', async ({ page, crowded }) => {
  const { banner } = await opensTheTable(page, crowded, { width: 1440, height: 900 })
  await expectTheStackFits(page)
  const before = await edges(banner)
  const grip = await banner.locator('[data-float-grip]').boundingBox()
  if (!grip) throw new Error('o cartão não tem alça')
  await page.mouse.move(grip.x + 5, grip.y + 5)
  await page.mouse.down()
  await page.mouse.move(200, 400, { steps: 5 })
  await page.mouse.up()
  await expect.poll(async () => {
    const now = await edges(banner)
    return now.bottom - now.top
  }, 'solto fora da pilha, o cartão continuou encolhido').toBeGreaterThan(before.bottom - before.top + 100)
})

test('a atualização da mesa não mexe na rolagem do cartão encolhido nem na seta do recolhido', async ({ page, crowded }) => {
  const { banner, marks } = await opensTheTable(page, crowded, { width: 1440, height: 900 })
  await expectTheStackFits(page)
  const scrolled = await banner.evaluate((el) => {
    el.scrollTop = el.scrollHeight
    return el.scrollTop
  })
  expect(scrolled, 'o cartão encolhido não rola').toBeGreaterThan(0)
  const patches = async () => {
    const before = await marks.innerText()
    await marks.locator('button', { hasText: '✓' }).first().click()
    await expect.poll(() => marks.innerText(), 'a marca não chegou ao cartão').not.toBe(before)
    await page.evaluate(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))))
  }
  await patches()
  expect(await banner.evaluate((el) => el.scrollTop), 'a atualização devolveu a rolagem ao começo').toBe(scrolled)

  await page.setViewportSize({ width: 1280, height: 720 })
  await expect(banner.locator('[data-float-fold]')).toHaveAttribute('aria-expanded', 'false')
  // O giro do próprio recolher termina antes de se escutar.
  await banner.evaluate((el) => Promise.all(el.getAnimations({ subtree: true }).map((a) => a.finished)))
  // A contagem mora no `body`, que nunca é remendado.
  await page.evaluate(() => document.addEventListener('transitionrun', (e) => {
    if ((e.target as Element).closest('#table-banner')) document.body.dataset.spun = 'sim'
  }))
  await patches()
  expect(await page.locator('body').getAttribute('data-spun'), 'a seta girou de novo sem ninguém tocar nela').toBeNull()
})
