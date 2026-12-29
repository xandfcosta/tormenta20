/**
 * OS MÓDULOS EM OUTRA JANELA (ver GLOSSARY, **páginas à parte**): a conversa entre a mesa do mestre e as páginas que
 * saíram dela, no mesmo navegador.
 *
 * Nada disto se guarda. Quem sabe que uma página está aberta é ela mesma: a mesa pergunta ao abrir, e a página avisa
 * quando chega e quando sai. Uma lista guardada diria que o Grupo está fora com a janela dele já fechada.
 *
 * # O rascunho viaja junto
 *
 * As notas salvam sozinhas depois da pausa, e trocar de janela no meio da pausa perderia a última frase. Por isso quem
 * tem uma caixa marcada com `data-desk-draft` manda o texto dela, e o outro lado o digita na sua.
 */
type Word =
  /** Da página: cheguei, saí, me ponha de volta na mesa. */
  | { say: 'here' | 'back'; id: string }
  | { say: 'gone'; id: string; draft: string | null }
  /** Da mesa: quem está aí, você pode voltar, vou fechar, feche-se, tome este texto. */
  | { say: 'who' | 'welcome' | 'bye' }
  | { say: 'close'; id: string }
  | { say: 'draft'; id: string; draft: string }

/** O que um arrasto entre janelas carrega. O tipo vai em minúsculas porque o navegador o minuscula. */
const MODULE_KIND = 'application/x-t20-module-'
const WINDOW_SIZE = { width: 480, height: 760 }
/** Por quanto tempo o que se digitou pode ainda não estar no banco: a pausa das notas, com folga para o pedido. */
const DRAFT_IS_FRESH_MS = 5000

const draftBox = (inside: ParentNode | null) => inside?.querySelector<HTMLTextAreaElement>('[data-desk-draft]') ?? null

function typeIn(box: HTMLTextAreaElement | null, draft: string | null): void {
  if (!box || draft === null || box.value === draft) return
  box.value = draft
  box.dispatchEvent(new Event('input', { bubbles: true }))
}

/** O módulo que um arrasto vindo de outra janela traz. O conteúdo só se lê ao soltar; o tipo, a qualquer hora. */
export function moduleBeingDragged(event: DragEvent): string | null {
  return event.dataTransfer?.types.find((type) => type.startsWith(MODULE_KIND))?.slice(MODULE_KIND.length) ?? null
}

type AroundTheWindows = {
  boxOf: (id: string) => HTMLElement | null
  /** Uma página apareceu ou sumiu. */
  arrived: (id: string) => void
  left: (id: string) => void
  /** Ela pediu para voltar à mesa. */
  comesBack: (id: string) => void
}

/** O lado da MESA. */
export class DeskWindows {
  private readonly away = new Set<string>()
  private readonly channel = new BroadcastChannel(`t20:desk:${window.location.pathname}`)
  /** Quando cada rascunho foi digitado por último. */
  private readonly typedAt = new Map<string, number>()

  constructor(private readonly around: AroundTheWindows) {}

  listen(): void {
    this.channel.addEventListener('message', (event: MessageEvent<Word>) => this.hear(event.data))
    document.addEventListener('input', (event) => {
      const box = event.target as Element
      const id = box.matches('[data-desk-draft]') && box.closest<HTMLElement>('[data-module]')?.dataset.module
      if (id) this.typedAt.set(id, Date.now())
    })
    window.addEventListener('pagehide', () => this.farewell())
  }

  /** Chama a presença: quem está aberto responde, e oferece a volta. */
  rollCall(): void {
    this.tell({ say: 'who' })
  }

  farewell(): void {
    this.tell({ say: 'bye' })
  }

  isAway(id: string): boolean {
    return this.away.has(id)
  }

  /** Abre a página do módulo, em `at` da tela. Devolve falso quando o navegador a barrou. */
  send(id: string, at?: { screenX: number; screenY: number }): boolean {
    const box = this.around.boxOf(id)
    const spot = at ? `,left=${Math.round(at.screenX)},top=${Math.round(at.screenY)}` : ''
    return window.open(box?.dataset.modulePage, box?.dataset.moduleWindow, `popup,width=${WINDOW_SIZE.width},height=${WINDOW_SIZE.height}${spot}`) !== null
  }

  /** Traz a janela do módulo para a frente. Devolve falso quando ela foi aberta por fora, e daqui não se alcança. */
  bringForward(id: string): boolean {
    const page = window.open('', this.around.boxOf(id)?.dataset.moduleWindow)
    if (!page) return false
    if (page.location.href === 'about:blank') {
      page.close()
      return false
    }
    page.focus()
    return true
  }

  close(id: string): void {
    if (this.away.has(id)) this.tell({ say: 'close', id })
  }

  private tell(word: Word): void {
    this.channel.postMessage(word)
  }

  private hear(word: Word): void {
    if (word.say === 'here') {
      this.tell({ say: 'welcome' })
      if (this.away.has(word.id)) return
      this.away.add(word.id)
      const box = draftBox(this.around.boxOf(word.id))
      if (box && Date.now() - (this.typedAt.get(word.id) ?? 0) < DRAFT_IS_FRESH_MS) this.tell({ say: 'draft', id: word.id, draft: box.value })
      this.around.arrived(word.id)
    }
    if (word.say === 'gone') {
      this.away.delete(word.id)
      typeIn(draftBox(this.around.boxOf(word.id)), word.draft)
      this.around.left(word.id)
    }
    if (word.say === 'back') this.around.comesBack(word.id)
  }
}

/**
 * O lado da PÁGINA: avisa a mesa que está aberta e oferece a volta, pelo botão ou arrastando a cabeça até a janela dela.
 * Sem mesa aberta neste navegador, a volta não aparece.
 *
 * @example attachApartPage()
 */
export function attachApartPage(): void {
  const head = document.querySelector<HTMLElement>('[data-apart]')
  const id = head?.dataset.apart
  if (!head || !id) return
  const channel = new BroadcastChannel(`t20:desk:${window.location.pathname.replace(/\/[^/]+$/, '')}`)
  const tell = (word: Word) => channel.postMessage(word)
  const offerReturn = (offered: boolean) => {
    head.draggable = offered
    head.toggleAttribute('data-desk-open', offered)
  }
  channel.addEventListener('message', ({ data: word }: MessageEvent<Word>) => {
    if (word.say === 'who') tell({ say: 'here', id })
    if (word.say === 'welcome') offerReturn(true)
    if (word.say === 'bye') offerReturn(false)
    if (word.say === 'draft' && word.id === id) typeIn(draftBox(document), word.draft)
    if (word.say === 'close' && word.id === id) window.close()
  })
  // DEPOIS da carga: o rascunho que a mesa devolve tem de cair numa caixa que o servidor já semeou.
  window.addEventListener('load', () => tell({ say: 'here', id }))
  window.addEventListener('pagehide', () => tell({ say: 'gone', id, draft: draftBox(document)?.value ?? null }))
  head.querySelector('[data-apart-back]')?.addEventListener('click', () => {
    tell({ say: 'back', id })
    window.close()
  })
  head.addEventListener('dragstart', (event) => {
    event.dataTransfer?.setData(MODULE_KIND + id, id)
    if (event.dataTransfer) event.dataTransfer.effectAllowed = 'move'
  })
}
