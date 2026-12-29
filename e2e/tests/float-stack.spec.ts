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
