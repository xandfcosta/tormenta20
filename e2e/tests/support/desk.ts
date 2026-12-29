import { expect, type Locator, type Page } from '@playwright/test'

/** Os passos da MESA INFINITA do mestre que mais de um spec dá. */

/** O módulo pelo nome, na mesa ou aberto numa borda. */
export const moduleOf = (page: Page, name: string) => page.getByRole('region', { name, exact: true })
export const headOf = (page: Page, name: string) => moduleOf(page, name).locator('> .ds-desk-head')

export type Box = { x: number; y: number; width: number; height: number }

/** A caixa PARADA: o módulo anda até a vaga, e a mesa voa. */
export async function boxOf(target: Locator): Promise<Box> {
  let last = ''
  await expect
    .poll(async () => {
      const now = JSON.stringify(await target.boundingBox())
      const still = now === last
      last = now
      return still && now !== 'null'
    })
    .toBe(true)
  return JSON.parse(last)
}

/**
 * Arrasta `from` por `dx` e `dy`, pegando no ponto `at` da caixa dele.
 *
 * @example await dragBy(page, headOf(page, 'Fila'), 132, 0)
 */
export async function dragBy(page: Page, from: Locator, dx: number, dy: number, at = { x: 90, y: 16 }): Promise<void> {
  const box = await boxOf(from)
  await page.mouse.move(box.x + at.x, box.y + at.y)
  await page.mouse.down()
  await page.mouse.move(box.x + at.x + dx, box.y + at.y + dy, { steps: 6 })
  await page.mouse.up()
}
