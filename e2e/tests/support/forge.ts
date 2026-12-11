import { expect, type Page } from '@playwright/test'

/**
 * Forja um herói pelo POST da forja, o mesmo que o botão Forjar manda, e devolve
 * o endereço da ficha.
 *
 * Para o caso cujo assunto é a FICHA: montar o herói clicando pela forja custa
 * um diálogo por escolha, e a forja já tem casos próprios que a medem pela tela.
 * Os campos são os do formulário — `race`, `class`, `origin`, `god`, as armas,
 * a armadura e um por atributo (`strength`, ...), com os ids do catálogo.
 *
 * @example const sheet = await forgeAHero(page, { name: 'Herói', race: 'humano', class: 'Guerreiro', origin: 'acolito' })
 */
export async function forgeAHero(page: Page, form: Record<string, string>): Promise<string> {
  const reply = await page.request.post('/personagens/nova', { form, maxRedirects: 0 })
  const sheet = reply.headers().location ?? ''
  expect(
    reply.status(),
    `a forja recusou ${JSON.stringify(form)}: ${(await reply.text()).slice(0, 300)}`,
  ).toBe(303)
  expect(sheet, 'a forja não levou à ficha').toMatch(/^\/personagens\/\d+$/)
  return sheet
}
