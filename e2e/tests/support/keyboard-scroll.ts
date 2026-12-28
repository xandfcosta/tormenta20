import { expect, type Page } from '@playwright/test'

/**
 * TODA caixa que rola é alcançável pelo teclado: tem `tabindex` ou um descendente focável.
 *
 * Quem rola neste app são caixas aninhadas, e não o documento. Uma caixa só de TEXTO e sem `tabindex` nunca recebe
 * foco: seta, PageDown, Home e End não fazem nada, e o conteúdo escondido fica inalcançável sem mouse.
 *
 * Numa cena curta nenhuma caixa rola, e isso é aprovação legítima: o controle de que ele acusa é um caso próprio do
 * `appearance.spec`, com uma caixa inalcançável posta na página.
 */
export async function expectKeyboardReachesEveryScroller(page: Page, where: string): Promise<void> {
  const unreachable = await page.evaluate(() => {
    const FOCUSABLE = 'a[href],button,input,select,textarea,[tabindex]:not([tabindex="-1"])'
    const scrollers = [...document.querySelectorAll<HTMLElement>('body *')].filter(
      (node) => /auto|scroll/.test(getComputedStyle(node).overflowY) && node.scrollHeight > node.clientHeight + 4,
    )
    return scrollers
      .filter((node) => node.tabIndex < 0 && !node.querySelector(FOCUSABLE))
      .map((node) => `${node.scrollHeight - node.clientHeight}px escondidos em .${node.className.slice(0, 60)}`)
  })
  expect(unreachable, `caixas que rolam e o teclado não alcança em ${where}: dê tabindex="0" a elas`).toEqual([])
}
