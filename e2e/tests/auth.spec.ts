import { expect, test } from '@playwright/test'

/**
 * A porta do jogo SEGUE O TEMA DO APARELHO (decisão do dono): ela
 * veste o sistema novo, e o modo claro ou escuro é o do sistema operacional —
 * não há seletor antes do login.
 *
 * O que se afirma é o que o jogador VÊ: a luminância do fundo que o navegador
 * pintou, nos dois modos. Não é afirmação de classe.
 *
 * Por que e2e: `prefers-color-scheme` e o `light-dark()` dos tokens só
 * resolvem num navegador. Em jsdom toda superfície mede transparente.
 */
test.describe('A porta do jogo', () => {
  test.use({ storageState: { cookies: [], origins: [] } })

  // UMA ROTA basta: toda tela da porta passa pelo mesmo `writeDoor`, e é a casca dele que decide o
  // tema. Medir outra porta seria medir a mesma casca de novo.
  test('a porta segue o tema do aparelho', async ({ page }) => {
    const luminance = async () =>
      page.evaluate(() => {
        const scene = document.querySelector('[data-slot=scene-shell].scene-ds')
        if (!scene) return null
        const [r, g, b] = getComputedStyle(scene).backgroundColor.match(/\d+(\.\d+)?/g)!.map(Number)
        return (0.2126 * r + 0.7152 * g + 0.0722 * b) / 255
      })

    await page.emulateMedia({ colorScheme: 'light' })
    await page.goto('/entrar')
    await expect(page.getByRole('heading', { name: 'Entrar' })).toBeVisible()
    const light = await luminance()
    expect(light, 'a porta não montou dentro de uma cena do sistema novo').not.toBeNull()
    expect(light!, 'com o aparelho no claro, a porta não ficou clara').toBeGreaterThan(0.7)

    await page.emulateMedia({ colorScheme: 'dark' })
    await page.goto('/entrar')
    expect(await luminance(), 'com o aparelho no escuro, a porta não ficou escura').toBeLessThan(0.2)
  })

  // NÃO há caso de "criar conta só abre com convite", e a ausência é
  // deliberada: a porta é do SERVIDOR e está presa em Go
  // (`TestRegisterRequiresAnInvite`, `TestOneInviteLinkOpensSeveralAccounts`,
  // `TestExpiredInviteIsRejected`). Esconder a tela é UX sobre uma porta já
  // fechada, e afirmar UI não move a fronteira de segurança.

  /**
   * A senha é conferida sem sinal do Datastar: o `data-on:input` lê o campo
   * irmão pelo DOM e usa `setCustomValidity`.
   *
   * E2E porque `setCustomValidity` e `validationMessage` são do navegador —
   * jsdom aceita a chamada e não faz nada com ela, então lá o guarda passaria
   * verde com a implementação apagada.
   */
  test('a confirmação de senha avisa o typo sem pôr a senha em estado de cliente', async ({
    page,
  }) => {
    await page.goto('/criar-conta?convite=nao-importa')
    await page.locator('#senha').fill('uma senha boa')
    await page.locator('#confirm').fill('outra coisa')

    expect(
      await page.locator('#confirm').evaluate((el: HTMLInputElement) => el.validationMessage),
    ).toBe('As senhas não conferem')

    await page.locator('#confirm').fill('uma senha boa')
    expect(
      await page.locator('#confirm').evaluate((el: HTMLInputElement) => el.checkValidity()),
    ).toBe(true)
  })
})
