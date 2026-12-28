import { expect, type Page } from '@playwright/test'

/**
 * O endereço da ficha de um personagem da semente, pelo NOME: o id é de `autoincrement`, e uma linha a mais na
 * semente mudaria todos.
 *
 * @example await page.goto(`${await sheetOf(page, 'Tanque Placas Nv10')}?tab=bag`)
 */
export async function sheetOf(page: Page, name: string): Promise<string> {
  const cast = await (await page.request.get('/personagens')).text()
  const link = [...cast.matchAll(/<a\b[^>]*>/g)].find(([tag]) => tag.includes(`aria-label="Abrir ficha de ${name}"`))
  const sheet = link?.[0].match(/href="(\/personagens\/\d+)/)?.[1]
  expect(sheet, `a semente não tem ${name} no elenco`).toBeTruthy()
  return sheet as string
}
