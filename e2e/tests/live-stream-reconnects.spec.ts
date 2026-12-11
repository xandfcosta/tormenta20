import { expect, test } from '@playwright/test'

/**
 * O FLUXO DA MESA SEMPRE VOLTA, e em cerca de um segundo (ALE-636).
 *
 * Desde a 1.0.5, o Datastar conta as novas tentativas pela vida inteira do `@get`, e não mais desde a
 * última conexão aceita: a espera dobra a cada queda até 30 s, e depois da décima o fluxo desiste até
 * alguém recarregar a página. Uma sessão de horas tem quedas de sobra — o deploy no meio do jogo derruba
 * o fluxo de propósito, e o Wi-Fi do celular pisca. Quem abre um fluxo longo passa pelo
 * `ui.LiveStream`, que tira o teto e o recuo.
 *
 * E2E porque a reconexão é do runtime do navegador; o Go só vê o texto do `@get`. As quedas são as
 * tentativas que a rota ABORTA, e cada uma conta como falha de rede, como o servidor fora do ar num
 * deploy. Não dá para derrubar uma conexão já aberta daqui (o `setOffline` do Chromium não corta um
 * fluxo em curso), então as doze primeiras tentativas caem, a inicial inclusive. Com o padrão da 1.0.5,
 * a décima primeira nunca sairia, e as dez primeiras já levariam minutos.
 *
 * O RELÓGIO É FALSO: depois de cada queda o caso avança 1,1 s, e a próxima tentativa tem de sair nesse
 * passo. Isso mede o "cerca de um segundo" de cada espera — com o recuo de volta, a segunda espera já
 * seria de 2 s e o caso pararia nela —, sem pagar doze segundos de relógio de verdade.
 */

const MESA = '/campanhas/1/sessoes/5'
const QUEDAS = 12

test('o fluxo da mesa volta depois de doze quedas seguidas, em cerca de um segundo cada', async ({ page }) => {
  let attempts = 0
  await page.route(/\/fluxo(\?|$)/, async (route) => {
    attempts++
    if (attempts <= QUEDAS) {
      await route.abort('connectionreset')
      return
    }
    await route.continue()
  })
  // PARADO, e não só instalado: instalado, o relógio falso anda no ritmo do de verdade, e a espera dobrada
  // passaria nos segundos que a sonda leva entre um passo e outro.
  const start = new Date('2026-01-01T12:00:00')
  await page.clock.install({ time: start })
  await page.clock.pauseAt(new Date(start.getTime() + 1000))
  await page.goto(MESA)
  for (let attempt = 1; attempt <= QUEDAS; attempt++) {
    await expect
      .poll(() => attempts, { message: `a tentativa ${attempt} não saiu um segundo depois da anterior` })
      .toBeGreaterThanOrEqual(attempt)
    await page.clock.runFor(1100)
  }
  await expect
    .poll(() => attempts, { message: `o fluxo não chegou à tentativa ${QUEDAS + 1}` })
    .toBeGreaterThan(QUEDAS)
})
