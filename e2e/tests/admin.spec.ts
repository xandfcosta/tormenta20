import { expect, test } from '@playwright/test'

test.describe('Administração', () => {
  // A tela é do ADMIN, então o estado de login é o do mestre — o `requireAdmin`
  // responde 403 para o jogador, e é o servidor que decide, não a tela.
  test.use({ storageState: '.auth/user.json' })

  /**
   * O LINK DE UMA PESSOA NÃO PODE APARECER SOB O NOME DE OUTRA.
   *
   * O token chega por remendo do servidor num `<div>` fixo (`#reset-link`), e o
   * diálogo é UM só reaproveitado por todas as linhas. Sem limpar ao abrir,
   * gerar o link da primeira conta, fechar, e abrir a caixa da segunda mostra o
   * link da PRIMEIRA sob o nome da SEGUNDA — e quem estiver com pressa entrega
   * a chave da conta errada.
   *
   * E2E porque a garantia é de ESTADO DE DOM ATRAVESSANDO duas aberturas de um
   * `<dialog>` nativo: em jsdom não há `showModal`, e o guarda em Go só
   * consegue afirmar que a limpeza está escrita no marcador, não que ela
   * acontece.
   *
   * Ele grava uma linha em `password_resets`, e isso é aceitável: nenhuma tela
   * a lista e nenhuma asserção a conta. A garantia de cunhar CONVITE ficou em Go,
   * porque é regra de handler.
   */
  test('o link de redefinição não vaza para a caixa do jogador seguinte', async ({ page }) => {
    await page.goto('/admin')
    const triggers = page.getByRole('button', { name: /^Redefinir a senha de/ })
    await expect(triggers.first()).toBeVisible()

    await triggers.first().click()
    await page.getByRole('button', { name: 'Gerar link' }).click()
    const field = page.locator('#reset-url')
    await expect(field).toBeVisible()
    const first = await field.inputValue()
    expect(first, 'o link nasceu sem token').toContain('token=')
    // A origem é a do NAVEGADOR, e não a do servidor: com o `r.Host` o link
    // nasceria apontando para a porta errada atrás de qualquer intermediário.
    expect(first).toContain(new URL(page.url()).origin)

    await page.getByRole('button', { name: 'Fechar' }).click()
    await triggers.nth(1).click()

    await expect(page.locator('dialog#reset')).toBeVisible()
    await expect(field, 'o link do primeiro jogador sobreviveu na caixa do segundo').toHaveCount(0)
  })

  /**
   * A confirmação do DESTRUTIVO é um modal de verdade.
   *
   * O guarda afirma as quatro propriedades do `<dialog>` nativo: ele é `:modal`
   * (o resto da página fica inerte), o foco entra nele, ele tem nome acessível,
   * e ao fechar o foco VOLTA para o gatilho.
   *
   * E2E porque nada disto existe em jsdom: não há `showModal`, não há `:modal`,
   * e o foco é uma ficção.
   */
  test('o diálogo de apagar conta é modal, nomeado, e devolve o foco', async ({ page }) => {
    await page.goto('/admin')
    const trigger = page.getByRole('button', { name: /^Apagar a conta de/ }).first()
    await trigger.focus()
    await trigger.press('Enter')

    const dialog = page.locator('#confirm')
    await expect(dialog).toBeVisible()

    const state = await page.evaluate(() => {
      const d = document.getElementById('confirm') as HTMLDialogElement
      return {
        modal: d.matches(':modal'),
        focoDentro: d.contains(document.activeElement),
      }
    })
    expect(state.modal, 'o fundo precisa ficar inerte').toBe(true)
    expect(state.focoDentro, 'o foco precisa entrar no diálogo').toBe(true)
    // O nome acessível é uma ligação de id, e o `TestEveryReferencedElementIdExists` a cobra.

    await page.keyboard.press('Escape')
    await expect(dialog).toBeHidden()
    await expect(trigger).toBeFocused()
  })

  /**
   * O TOQUE NO FUNDO FECHA O DIÁLOGO, e nada mais dentro dele fecha.
   *
   * O Enter num botão é o caso que engana: ele chega como clique com as coordenadas zeradas, que caem fora da caixa.
   */
  test('o toque no fundo fecha o diálogo, e o Enter num botão de dentro não', async ({ page }) => {
    await page.goto('/admin')
    await page.getByRole('button', { name: /^Redefinir a senha de/ }).first().click()
    const dialog = page.locator('dialog#reset')

    await dialog.getByRole('button', { name: 'Gerar link' }).press('Enter')
    await expect(page.locator('#reset-url')).toBeVisible()
    await dialog.locator('.ds-dialog-title').click()
    await expect(dialog).toBeVisible()

    await page.mouse.click(5, 5)
    await expect(dialog).toBeHidden()
  })

  /**
   * NA CONFIRMAÇÃO, OS BOTÕES DO PÉ FICAM JUNTOS E À DIREITA.
   *
   * O pé do diálogo empurra o destrutivo para a ponta oposta quando ele é ação
   * de LADO (o Remover da folha do item, antes do Editar). Na confirmação ele é
   * a ação principal e vem por último — e a mesma regra levava o Cancelar e o
   * Apagar para a esquerda, com o espaço vazio à direita.
   *
   * E2E porque é leiaute real: a ordem dos botões e o `margin` só viram posição
   * num navegador.
   */
  test('na confirmação de apagar, os botões do pé ficam juntos e à direita', async ({ page }) => {
    await page.goto('/admin')
    await page.getByRole('button', { name: /^Apagar a conta de/ }).first().click()
    const foot = page.locator('#confirm .ds-dialog-foot')
    await expect(foot).toBeVisible()

    const layout = await foot.evaluate((el) => {
      const box = el.getBoundingClientRect()
      const padding = Number.parseFloat(getComputedStyle(el).paddingRight)
      const buttons = [...el.querySelectorAll('.ds-button')].map((b) => b.getBoundingClientRect())
      return {
        rightGap: box.right - padding - buttons[buttons.length - 1].right,
        widestGapBetween: Math.max(...buttons.slice(1).map((b, i) => b.left - buttons[i].right)),
        gap: Number.parseFloat(getComputedStyle(el).columnGap),
      }
    })
    expect(layout.rightGap, 'o último botão tem de encostar na borda direita do pé').toBeLessThanOrEqual(1)
    expect(layout.widestGapBetween, 'os botões têm de ficar juntos, separados só pelo gap').toBeLessThanOrEqual(layout.gap + 1)
  })
})
