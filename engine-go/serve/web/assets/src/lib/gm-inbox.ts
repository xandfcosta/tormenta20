/**
 * AS NOTIFICAÇÕES DO MESTRE (ver GLOSSARY, **notificações**, **pedido** e **aviso do pedido**): mostra o
 * aviso do pedido que chega, conta o tempo dele e abre e recolhe cada item.
 *
 * # Onde mora o estado
 *
 * O estado é do APARELHO e fica em atributos do invólucro (`[data-request]`): `data-fresh` é o aviso à vista,
 * `data-expanded` é o item aberto. O invólucro não é região do fluxo, então o remendo do servidor não os apaga, e
 * nada aqui precisa ser devolvido a cada tique. O que muda por dentro é a `data-request-key` da região: chave nova
 * é pedido novo.
 *
 * O painel aberto é o `data-placed`. No desktop quem o põe é a mesa infinita, ao levar as notificações para o módulo
 * delas; no celular é o sino da linha do turno, que as abre ali mesmo.
 *
 * # O que o celular faz diferente
 *
 * O pedido sobe ABERTO, para o mestre responder sem um toque a mais, e recolher ou responder o tira da frente do mapa:
 * dali em diante ele está no sino. O `data-compact` é o que chega só com a cabeça.
 */

/** Quanto o aviso espera antes de sumir sozinho. */
const NOTICE_MS = 8000
const TICK_MS = 250
const FLASH_MS = 1500

const DESKTOP = window.matchMedia('(min-width: 64rem)')
const onThePhone = (): boolean => !DESKTOP.matches

/** A chave do pedido que o invólucro traz agora, ou "" quando não há pedido ou ele não espera ninguém. */
function keyOfRequest(slot: Element): string {
  return slot.querySelector(':scope > section')?.getAttribute('data-request-key') ?? ''
}

/** Pedido novo é chave nova: a que sumiu não avisa, e a mesma não avisa de novo. */
function isNewRequest(before: string | undefined, now: string): boolean {
  return now !== '' && now !== before
}

function slots(): HTMLElement[] {
  return [...document.querySelectorAll<HTMLElement>('#gm-inbox > [data-request]')]
}

/** O painel está à vista: na gaveta, ou posto na mesa infinita. */
function panelIsOpen(): boolean {
  return document.getElementById('gm-inbox')?.hasAttribute('data-placed') ?? false
}

function expand(slot: HTMLElement, open: boolean): void {
  slot.toggleAttribute('data-expanded', open)
  slot.querySelector('[data-request-fold]')?.setAttribute('aria-expanded', open ? 'true' : 'false')
}

/** Tira o aviso da tela. Nada é respondido: o pedido continua no painel. */
function dismiss(slot: HTMLElement): void {
  slot.removeAttribute('data-fresh')
  expand(slot, false)
}

function flash(slot: HTMLElement): void {
  slot.setAttribute('data-flash', '')
  window.setTimeout(() => slot.removeAttribute('data-flash'), FLASH_MS)
}

/** Abre ou fecha o painel do celular. O do desktop é da mesa infinita (`gm-desk.ts`). */
function openPhonePanel(open: boolean): void {
  document.getElementById('gm-inbox')?.toggleAttribute('data-placed', open)
  document.querySelector('[data-inbox-toggle]')?.setAttribute('aria-expanded', open ? 'true' : 'false')
  if (!open) for (const slot of slots()) dismiss(slot)
}

/** No celular um pedido por vez sobe aberto: o segundo espera com a cabeça, e o tempo dele o leva ao sino. */
function risesOpen(slot: HTMLElement): boolean {
  return onThePhone() && !slot.hasAttribute('data-compact') && !slots().some((other) => other.matches('[data-fresh][data-expanded]'))
}

/** Diz ao leitor de tela o que chegou: a região do pedido nasce escondida, e ele não a leria sozinho. */
function say(slot: HTMLElement): void {
  const said = document.querySelector('[data-inbox-said]')
  const name = slot.querySelector(':scope > section')?.getAttribute('aria-label')
  if (said && name) said.textContent = `Novo pedido: ${name}`
}

/**
 * Liga as notificações. Tudo é DELEGADO no `document`: os botões e as regiões trocam de nó a cada remendo.
 *
 * @example attachGmInbox()
 */
export function attachGmInbox(): void {
  const keys = new Map<string, string>()
  const waited = new Map<HTMLElement, number>()

  /** O tempo corre só para o aviso que ninguém está olhando: ponteiro, foco ou item aberto o param. */
  const tick = () => {
    if (document.hidden) return
    for (const [slot, ms] of waited) {
      if (!slot.isConnected || !slot.hasAttribute('data-fresh')) {
        waited.delete(slot)
        continue
      }
      if (slot.hasAttribute('data-expanded') || slot.matches(':hover, :focus-within')) continue
      waited.set(slot, ms + TICK_MS)
      if (ms + TICK_MS >= NOTICE_MS) dismiss(slot)
    }
    if (waited.size === 0) stopClock()
  }
  let clock = 0
  const stopClock = () => {
    window.clearInterval(clock)
    clock = 0
  }

  const announce = (slot: HTMLElement) => {
    say(slot)
    if (panelIsOpen()) {
      expand(slot, true)
      flash(slot)
      return
    }
    // O ITEM ABERTO continua aberto: quem está respondendo o golpe vê o passo seguinte dele no mesmo lugar.
    slot.style.setProperty('--notice-ms', `${NOTICE_MS}ms`)
    if (risesOpen(slot)) expand(slot, true)
    slot.setAttribute('data-fresh', '')
    waited.set(slot, 0)
    if (!clock) clock = window.setInterval(tick, TICK_MS)
  }

  const look = (quiet: boolean) => {
    for (const slot of slots()) {
      const kind = slot.dataset.request ?? ''
      const now = keyOfRequest(slot)
      if (!quiet && isNewRequest(keys.get(kind), now)) announce(slot)
      const answered = now === '' && !!keys.get(kind) && onThePhone() && !panelIsOpen()
      if (answered || slot.querySelector(':scope > section[hidden]')) dismiss(slot)
      keys.set(kind, now)
    }
    const nothingLeft = !slots().some((slot) => slot.querySelector(':scope > [data-request-key]'))
    if (onThePhone() && panelIsOpen() && nothingLeft) openPhonePanel(false)
  }

  document.addEventListener('click', (event) => {
    const target = event.target as Element | null
    if (target?.closest('[data-inbox-toggle]')) return openPhonePanel(!panelIsOpen())
    const slot = target?.closest<HTMLElement>('#gm-inbox > [data-request]')
    if (!slot || !target) return
    if (target.closest('[data-request-dismiss]')) return dismiss(slot)
    const onHead = target.closest('.ds-strike-head') && !target.closest('button, a, input')
    if (!target.closest('[data-request-fold]') && !onHead) return
    const isOpen = slot.hasAttribute('data-expanded')
    if (isOpen && onThePhone() && !panelIsOpen()) return dismiss(slot)
    expand(slot, !isOpen)
  })
  // A LARGURA TROCA quem abre o painel: o do celular não fica aberto no pé do desktop.
  DESKTOP.addEventListener('change', () => {
    if (document.querySelector('.ds-gm-foot > #gm-inbox[data-placed]')) openPhonePanel(false)
  })

  // SÓ O QUE ESTÁ DENTRO DAS NOTIFICAÇÕES interessa, e o observador fica no `body` porque ele nunca é remendado. O
  // painel que ABRE leva os avisos embora: fechado de novo, eles não voltam.
  new MutationObserver((records) => {
    if (records.some((r) => r.attributeName === 'data-placed') && panelIsOpen()) {
      for (const slot of slots()) slot.removeAttribute('data-fresh')
      const waiting = slots().filter((slot) => keyOfRequest(slot) !== '')
      if (waiting[0] && !waiting.some((slot) => slot.hasAttribute('data-expanded'))) expand(waiting[0], true)
    }
    if (records.some((r) => (r.target as Element).closest?.('#gm-inbox'))) look(false)
  }).observe(document.body, { subtree: true, childList: true, attributes: true, attributeFilter: ['data-request-key', 'data-placed'] })
  // O QUE JÁ ESTAVA LÁ ao carregar não é novidade: o sino o conta, e a tela não abre coberta de avisos.
  look(true)
}
