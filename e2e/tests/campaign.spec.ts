import { expect, test } from '@playwright/test'

test.use({ storageState: '.auth/user.json' })

/**
 * Apertar o respiro por `max-height` casa DUAS situações diferentes: o
 * celular deitado, que é quem a consulta quer atender, e o celular EM PÉ com
 * o teclado virtual aberto (390x844 vira ~390x494). Estas folhas hospedam
 * campo de texto, então o respiro encolheria debaixo do dedo no meio da
 * digitação. É por isso que a regra da casa manda chavear por LARGURA.
 *
 * O teste afirma as DUAS metades de propósito: só a primeira passaria verde
 * com a tampa simplesmente APAGADA, que é o conserto errado. Medido no
 * deitado, com a tampa aparecem 89% do botão e sem ela apenas 31% — o limiar
 * de 0,8 fica com folga dos dois lados desse vão. `ratio: 1` seria exigir
 * zero pixel de sobra, que é asserção que depende da fonte instalada.
 *
 * Só e2e: em jsdom não há viewport e nenhuma media query resolve.
 */
test('o respiro da folha não muda quando o teclado abre, e o deitado continua cabendo', async ({
  page,
}) => {
  await page.goto('/campanhas/nova')
  await expect(page.getByRole('heading', { name: /Nova campanha/i })).toBeVisible()

  // A testemunha é o RESPIRO da folha, e ele se lê no valor computado e não
  // na posição de um filho. Tentei os dois caminhos posicionais e os dois
  // medem outra coisa: no vertical entram as margens automáticas que centram
  // o formulário (173px numa janela alta contra 34 numa baixa, com o mesmo
  // respiro nas duas), e no horizontal entra 1px de arredondamento de barra
  // de rolagem — ruído da ordem do sinal, que era de 24px para 16.
  const breathingRoom = () =>
    page
      .locator('.ds-camps-form')
      .evaluate(
        (el) =>
          `${getComputedStyle(el).paddingLeft}/${getComputedStyle(el.firstElementChild!).rowGap}`,
      )

  await page.setViewportSize({ width: 390, height: 844 })
  const noKeyboard = await breathingRoom()

  // O teclado virtual do celular não muda a largura, só a altura.
  await page.setViewportSize({ width: 390, height: 494 })
  const withKeyboard = await breathingRoom()

  expect(
    withKeyboard,
    'o respiro da folha encolheu quando o teclado abriu — ela está chaveando por ALTURA',
  ).toBe(noKeyboard)

  await page.setViewportSize({ width: 844, height: 390 })
  await expect(
    page.getByRole('button', { name: /Criar campanha/i }),
    'no celular deitado o botão que fecha a tarefa saiu da tela',
  ).toBeInViewport({ ratio: 0.8 })
})
