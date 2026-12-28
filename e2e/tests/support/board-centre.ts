import type { Page } from '@playwright/test'

/**
 * Quanto o meio das peças de `selector` (todas, se nada for dito) está longe do meio da cena, em pixels. Mapa escondido
 * é infinito: sem caixa, as duas medidas dariam zero e a resposta seria "no meio".
 */
export async function offCentre(page: Page, selector = '.board-token'): Promise<number> {
  return page.evaluate((chosen) => {
    const middle = (boxes: DOMRect[]) => ({
      x: (Math.min(...boxes.map((b) => b.left)) + Math.max(...boxes.map((b) => b.right))) / 2,
      y: (Math.min(...boxes.map((b) => b.top)) + Math.max(...boxes.map((b) => b.bottom))) / 2,
    })
    const box = (document.querySelector('.board-scene') as Element).getBoundingClientRect()
    if (box.width === 0) return Number.POSITIVE_INFINITY
    const scene = middle([box])
    const tokens = middle([...document.querySelectorAll(chosen)].map((t) => t.getBoundingClientRect()))
    return Math.round(Math.hypot(scene.x - tokens.x, scene.y - tokens.y))
  }, selector)
}

// Uma casa: o alvo é uma casa inteira, e o meio de duas peças pode cair entre duas.
export const ONE_SQUARE = 44
