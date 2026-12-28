import { expect, type Page } from '@playwright/test'

/**
 * O QUE APARECE E SOME NO CARREGAMENTO.
 *
 * O `data-show` só vale depois que o Datastar carrega. O nó que começa escondido e chega visível do servidor é pintado
 * e depois some. O medidor guarda, antes de qualquer script adiado, os nós que chegaram sem `display: none`, e
 * depois acusa os que o Datastar escondeu.
 *
 * Só conta o que a pessoa veria: o nó dentro de um contêiner escondido não pinta, e quem é acusado é o contêiner.
 */

type NodesBornShown = { nodesBornShown?: HTMLElement[] }

/** Guarda os nós que chegam visíveis. Vai ANTES do `goto`. */
export async function recordNodesBornShown(page: Page) {
  await page.addInitScript(() => {
    document.addEventListener('readystatechange', () => {
      if (document.readyState !== 'interactive') return
      ;(window as NodesBornShown).nodesBornShown = [
        ...document.querySelectorAll<HTMLElement>('[data-show]'),
      ].filter((node) => node.style.display !== 'none')
    })
  })
}

export async function expectNothingIsPaintedAndThenHidden(page: Page, where: string) {
  await page.waitForLoadState('load')
  const report = await page.evaluate(async () => {
    // Dois quadros: o Datastar aplica os atributos ao carregar, e o quadro seguinte já os desenha.
    await new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)))
    const recorded = (window as NodesBornShown).nodesBornShown
    const vanished = (recorded ?? []).filter((node) => {
      if (!node.isConnected || node.style.display !== 'none') return false
      // O que a folha já escondia não piscou: a pergunta é o que se via sem a mão do Datastar.
      node.style.removeProperty('display')
      const painted = node.checkVisibility()
      node.style.setProperty('display', 'none')
      return painted
    })
    return {
      recorded: recorded !== undefined,
      vanished: vanished.map((node) => `<${node.localName} class="${node.getAttribute('class') ?? ''}"> data-show=${node.dataset.show}`),
    }
  })
  expect(report.recorded, `${where}: ninguém guardou os nós antes dos scripts`).toBe(true)
  expect(
    report.vanished,
    `em ${where} estes nós são pintados e somem quando o Datastar chega. Ponha style="display:none" ao lado do data-show`,
  ).toEqual([])
}
