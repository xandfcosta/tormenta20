import { type Page, expect } from '@playwright/test'
import { expectDentroDaJanela, expectNadaRolaDeLado, expectNothingIsClippedSideways } from './geometry'

// As asserções de RELAÇÃO (alinhamento, proporção, containment, alcance) moram
// em `geometry.ts`. Aqui ficam a lista de formatos e as duas asserções de
// TRANSBORDO, que são de outra natureza: negativas, e varrendo os seis formatos
// numa carga de página só.

/** Os seis formatos que toda cena da casa tem de sobreviver. */
export const VIEWPORTS = [
  { name: 'desktop', width: 1920, height: 1080 },
  { name: 'laptop', width: 1440, height: 900 },
  { name: 'tablet-landscape', width: 1024, height: 768 },
  { name: 'tablet-portrait', width: 768, height: 1024 },
  { name: 'mobile-landscape', width: 844, height: 390 },
  { name: 'mobile-portrait', width: 390, height: 844 },
] as const

/** Os formatos de celular, que o `appearance.spec` mede numa página de toque, e os outros, que ele mede com mouse. */
export const PHONES = VIEWPORTS.filter((v) => v.name.startsWith('mobile'))
export const SCREENS = VIEWPORTS.filter((v) => !v.name.startsWith('mobile'))

/**
 * Redimensiona por todos os formatos na página ATUAL e falha no primeiro em que
 * algo escapa da cena PELO LADO.
 *
 * Um `goto` e seis redimensionamentos, e não seis navegações: as consultas de
 * mídia da casa chaveiam só por LARGURA, então o leiaute se refaz ao vivo e não
 * há o que rebuscar entre os tamanhos. Uma carga de página por formato por cena
 * custava 198s — 48% da suíte e2e inteira — por uma expressão repetida.
 *
 * O eixo horizontal se fecha com três medidas, e as três olham DENTRO da cena:
 *
 *   - `expectDentroDaJanela`: nada clicável fora da janela sem rolagem que
 *     chegue lá (a causa típica é `min-width: auto` em item de grid, que
 *     dimensiona a trilha pelo MIN-CONTENT);
 *   - `expectNadaRolaDeLado`: nenhum painel rola de lado;
 *   - `expectNothingIsClippedSideways`: nada transborda de uma caixa que não
 *     rola, onde a casca o recortaria em silêncio.
 *
 * Aqui morava uma leitura de `documentElement.scrollWidth`, e ela era inerte em
 * toda cena: a casca é `h-dvh overflow-hidden`, então o documento nunca cresce
 * de lado, aconteça o que acontecer por dentro.
 *
 * Honesto sobre o que NÃO prova: que a cena "preenche a tela". Isso é outra
 * asserção.
 *
 * @example await expectNoHorizontalOverflow(page, VIEWPORTS)
 */
export async function expectNoHorizontalOverflow(
  page: Page,
  viewports: readonly { name: string; width: number; height: number }[],
  root = 'body',
): Promise<void> {
  for (const vp of viewports) {
    await page.setViewportSize({ width: vp.width, height: vp.height })
    // DOIS QUADROS: a mesa infinita refaz as caixas num `ResizeObserver`, que só corre no quadro seguinte.
    await page.evaluate(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))))
    await expectDentroDaJanela(page, root)
    await expectNadaRolaDeLado(page, root)
    await expectNothingIsClippedSideways(page, root)
  }
}

/**
 * Falha no primeiro formato em que algo ACIMA do rolador transborda.
 *
 * "A PÁGINA não cresce" é a asserção que se escreve sozinha aqui, e nesta casa
 * ela é INERTE: a casca é `h-dvh overflow-hidden`, então o documento tem a
 * altura da janela aconteça o que acontecer por dentro. Medido arrancando o
 * `overflow-y-auto` do rolador dos catálogos: 25.187px de lista dentro de um
 * elemento de 756px, e `documentElement.scrollHeight` ficou em 900 — a mesma
 * altura da janela (ALE-332).
 *
 * Quem cresce é o ANCESTRAL, e é ele que esta varredura lê: da mãe do rolador
 * até o `<html>`, nenhum elemento pode ter mais conteúdo do que caixa. Rolagem
 * é privilégio do rolador; qualquer outro elemento rolando é a lista vazando
 * para fora do cartão (ALE-149).
 *
 * O CONTROLE vem de graça e é obrigatório: o rolador tem de estar ROLANDO. Uma
 * cena que desenhou pouco não transborda em lugar nenhum, e aí a varredura dos
 * ancestrais fica verde sobre nada — que é a mesma cor de "não mediu".
 *
 * @example await expectOnlyTheScrollerScrolls(page, '#catalogs [role="region"]', VIEWPORTS)
 */
export async function expectOnlyTheScrollerScrolls(
  page: Page,
  scroller: string,
  viewports: readonly { name: string; width: number; height: number }[],
): Promise<void> {
  for (const vp of viewports) {
    await page.setViewportSize({ width: vp.width, height: vp.height })
    const measure = await page.evaluate((selector) => {
      const scrollEl = document.querySelector(selector)
      if (!scrollEl) return null
      const overflowing: string[] = []
      for (let n = scrollEl.parentElement; n; n = n.parentElement) {
        const spare = n.scrollHeight - n.clientHeight
        if (spare > 2) {
          // A CLASSE vai na mensagem porque `div` não endereça nada: o
          // primeiro vermelho deste instrumento foi um `lg:flex-row` da casca
          // do mestre, e sem as classes a falha dizia "procure" em vez de
          // "conserte isto".
          overflowing.push(
            `${n.tagName.toLowerCase()}${n.id ? `#${n.id}` : ''} tem ${n.scrollHeight}px de conteúdo em ${n.clientHeight}px de caixa — class="${n.className}"`,
          )
        }
      }
      return { rola: scrollEl.scrollHeight - scrollEl.clientHeight, transbordando: overflowing }
    }, scroller)

    expect(measure, `nenhum "${scroller}" na cena @ ${vp.name} (${vp.width}×${vp.height})`).not.toBeNull()
    const { rola: scrolls, transbordando: overflowList } = measure as { rola: number; transbordando: string[] }
    expect(
      scrolls,
      `o rolador não está rolando @ ${vp.name} (${vp.width}×${vp.height}) — sem conteúdo sobrando não há transbordo possível, e a varredura dos ancestrais não mede nada`,
    ).toBeGreaterThan(0)
    expect(
      overflowList,
      `algo acima do rolador transbordou @ ${vp.name} (${vp.width}×${vp.height}) — a lista está vazando para fora do cartão (ALE-149)`,
    ).toEqual([])
  }
}
