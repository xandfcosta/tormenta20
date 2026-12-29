/**
 * O CARTÃO QUE FLUTUA no desktop (ALE-536): o do ataque, na mesa do JOGADOR, deixa de empurrar as superfícies para
 * baixo e paira sobre a mesa, e a cabeça dele é a alça de arrastar. No celular ele continua no fluxo — quem decide é
 * o CSS, pela largura; aqui só se arrasta quando o cartão está de fato `position: fixed`. Na mesa do mestre o ataque
 * é um pedido das notificações (`gm-inbox.ts`).
 *
 * # Por que a posição sobrevive ao servidor
 *
 * O stream remenda o cartão a cada mudança da mesa, e o remendo reescreve os
 * atributos para o que o servidor mandou — o `style` posto aqui some no tique.
 * Quem o devolve é o observador do `body`, do armazenamento deste aparelho ou do lugar onde o cartão nasce, e ele
 * roda antes da pintura. Por isso o cartão não declara `data-preserve-attr`: seria uma
 * segunda forma de dizer a mesma coisa (sabotado: sem ela, o
 * `attack-card-float.spec.ts` continua verde).
 *
 * # Onde nasce, e o recolher
 *
 * O cartão que ninguém arrastou NASCE embaixo, à direita, e não no topo, onde moram as faixas que todos leem (ver
 * GLOSSARY, **cartão flutuante**). Arrastado, ele fica onde foi posto. A seta da cabeça (`data-float-fold`) o
 * recolhe até a cabeça, e o recolhido é REAPLICADO a cada remendo pelo mesmo observador.
 */

const STORAGE_KEY = 't20-float-card'
const FOLD_KEY = 't20-float-fold-once'
/** O vão entre o cartão e a borda da janela. */
const DOCK_EDGE = 12

type Spot = { x: number; y: number }

/** Lê a posição guardada; qualquer coisa que não sejam dois números é nada. */
export function readSpot(raw: string | null): Spot | null {
  if (!raw) return null
  try {
    const spot = JSON.parse(raw) as Partial<Spot>
    if (typeof spot.x !== 'number' || typeof spot.y !== 'number') return null
    if (!Number.isFinite(spot.x) || !Number.isFinite(spot.y)) return null
    return { x: spot.x, y: spot.y }
  } catch {
    return null
  }
}

/** Mantém o cartão inteiro na janela: arrastado para fora, ele não teria alça. */
export function clampSpot(spot: Spot, size: { width: number; height: number }, view: { width: number; height: number }): Spot {
  return {
    x: Math.min(Math.max(0, spot.x), Math.max(0, view.width - size.width)),
    y: Math.min(Math.max(0, spot.y), Math.max(0, view.height - size.height)),
  }
}

function floatCardNow(): HTMLElement | null {
  return document.querySelector<HTMLElement>('[data-float]')
}

function floats(card: HTMLElement): boolean {
  return getComputedStyle(card).position === 'fixed'
}

/** O último lugar do cartão, para o remendo que apagou o `style` o reaver sem medir nada (`restoreQuick`). */
let lastSpot: Spot | null = null

function put(card: HTMLElement, spot: Spot): void {
  card.style.setProperty('--float-x', `${spot.x}px`)
  card.style.setProperty('--float-y', `${spot.y}px`)
  lastSpot = spot
}

function lostItsSpot(card: HTMLElement): boolean {
  return lastSpot !== null && card.hasAttribute('data-float') && !card.style.getPropertyValue('--float-y')
}

/** Põe o cartão onde ele foi arrastado, ou no canto de baixo, à direita. */
function place(card: HTMLElement, storage: Storage): void {
  const box = card.getBoundingClientRect()
  const view = { width: window.innerWidth, height: window.innerHeight }
  const corner = { x: view.width - box.width - DOCK_EDGE, y: view.height - box.height - DOCK_EDGE }
  put(card, clampSpot(readSpot(storage.getItem(STORAGE_KEY)) ?? corner, box, view))
}

/** Aplica o recolhido guardado, e diz à seta em que estado o cartão está. */
function applyFold(card: HTMLElement, storage: Storage): void {
  const folded = storage.getItem(FOLD_KEY) !== null
  card.toggleAttribute('data-folded', folded)
  card.querySelector('[data-float-fold]')?.setAttribute('aria-expanded', folded ? 'false' : 'true')
}

/**
 * Devolve JÁ, no mesmo instante do remendo, o lugar e o recolhido que o remendo apagou, sem medir nada: a medida
 * vem no quadro seguinte (`layout`), mas entre os dois o cartão não pode ficar no lugar padrão — nada pinta
 * ali, e mesmo assim quem mede a posição nesse intervalo a leria errada (o `attack-card-float.spec.ts` leu, na CI).
 */
function restoreQuick(card: HTMLElement, storage: Storage): void {
  applyFold(card, storage)
  if (lastSpot && lostItsSpot(card)) put(card, lastSpot)
}

/**
 * Refaz o lugar e o recolhido do cartão. O recolhido vale só enquanto ESTE ataque existe: cada ataque é uma decisão
 * nova, e nascer recolhido o faria passar despercebido (decisão do dono).
 */
function layout(storage: Storage): void {
  const card = floatCardNow()
  if (!card) {
    storage.removeItem(FOLD_KEY)
    return
  }
  applyFold(card, storage)
  if (floats(card)) place(card, storage)
}

/**
 * Liga o arrasto. Ele é DELEGADO no `document`, e não preso ao cartão: o nó do
 * cartão muda quando ele some e volta, e um ouvinte preso ao de agora ficaria
 * pendurado num nó descartado.
 */
export function attachFloatCard(storage: Storage = window.localStorage): void {
  let drag: { card: HTMLElement; dx: number; dy: number; pointer: number } | null = null

  document.addEventListener('pointerdown', (event) => {
    const handle = (event.target as Element | null)?.closest('[data-float-handle]')
    const card = handle?.closest<HTMLElement>('[data-float]')
    // Botão, campo e link dentro da cabeça continuam sendo o que são.
    if (!card || !floats(card) || (event.target as Element).closest('button, a, input')) return
    const box = card.getBoundingClientRect()
    drag = { card, dx: event.clientX - box.left, dy: event.clientY - box.top, pointer: event.pointerId }
    ;(handle as HTMLElement).setPointerCapture(event.pointerId)
    card.dataset.dragging = ''
    event.preventDefault()
  })

  document.addEventListener('pointermove', (event) => {
    if (!drag || event.pointerId !== drag.pointer) return
    const spot = { x: event.clientX - drag.dx, y: event.clientY - drag.dy }
    put(drag.card, clampSpot(spot, drag.card.getBoundingClientRect(), { width: window.innerWidth, height: window.innerHeight }))
  })

  const drop = (event: PointerEvent) => {
    if (!drag || event.pointerId !== drag.pointer) return
    const box = drag.card.getBoundingClientRect()
    storage.setItem(STORAGE_KEY, JSON.stringify({ x: Math.round(box.left), y: Math.round(box.top) }))
    delete drag.card.dataset.dragging
    drag = null
  }
  document.addEventListener('pointerup', drop)
  document.addEventListener('pointercancel', drop)

  // A SETA recolhe e abre, e o cartão desce ou sobe com a altura nova.
  document.addEventListener('click', (event) => {
    const card = (event.target as Element | null)?.closest('[data-float-fold]')?.closest<HTMLElement>('[data-float]')
    if (!card) return
    if (card.hasAttribute('data-folded')) storage.removeItem(FOLD_KEY)
    else storage.setItem(FOLD_KEY, '1')
    layout(storage)
  })

  // UM LAYOUT POR QUADRO: o observador acorda a cada nó remendado em qualquer
  // lugar da página — o arrasto de uma peça remenda muito —, e medir o cartão
  // a cada um forçaria o leiaute repetidas vezes. O quadro roda antes da
  // pintura, então o cartão remendado ainda não aparece fora do lugar.
  let pending = 0
  const soon = () => {
    if (!pending) pending = requestAnimationFrame(() => {
      pending = 0
      layout(storage)
    })
  }
  // O TAMANHO do cartão muda sem nó novo (o remendo troca o corpo, a seta o recolhe), e ele tem de continuar
  // encostado embaixo.
  const sizes = new ResizeObserver(soon)
  const settle = () => {
    const card = floatCardNow()
    if (card) {
      restoreQuick(card, storage)
      sizes.observe(card)
    }
    soon()
  }
  // O CARTÃO NASCE pelo remendo do servidor: o observador fica no `body`, que
  // nunca é remendado, e não num nó que o próximo tique descarta.
  new MutationObserver(settle).observe(document.body, { subtree: true, childList: true })
  // O REMENDO QUE SÓ TROCA ATRIBUTO não traz nó novo: o cartão que já estava aberto quando a página carregou perdia o
  // lugar no primeiro deles. Só interessa quem ficou SEM lugar: o `style` que este módulo escreve não acorda ninguém.
  new MutationObserver((records) => {
    if (records.some((record) => lostItsSpot(record.target as HTMLElement))) settle()
  }).observe(document.body, { subtree: true, attributes: true, attributeFilter: ['style'] })
  window.addEventListener('resize', soon)
  settle()
}
