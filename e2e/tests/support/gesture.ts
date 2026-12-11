import { expect, type Page } from '@playwright/test'

/**
 * Manda um gesto do Datastar pela API, como o clique mandaria, e devolve a frase da recusa — `''`
 * quando não houve.
 *
 * Para o PREPARO de um caso e para o gesto que não é o assunto dele (ver `docs/testing.md`). O
 * cabeçalho `datastar-request` é o que faz o servidor responder como responde ao clique. E a recusa
 * vem num sinal (`command_error`) com status 200: conferir só o `ok` daria por feito o gesto que o
 * servidor recusou, e é por isso que ela volta para quem chamou.
 *
 * @example expect(await sendGesture(page, `${table}/cena/iniciar/acao`)).toBe('')
 */
export async function sendGesture(page: Page, path: string, data: Record<string, unknown> = {}): Promise<string> {
  const reply = await page.request.post(path, { headers: { 'datastar-request': 'true' }, data })
  expect(reply.ok(), `${path} respondeu ${reply.status()}`).toBeTruthy()
  const found = /"command_error":"((?:[^"\\]|\\.)*)"/.exec(await reply.text())
  return found ? JSON.parse(`"${found[1]}"`) : ''
}
