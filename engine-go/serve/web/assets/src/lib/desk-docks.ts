import { type Docks, type Side, SIDES } from '@/lib/desk-layout'

/**
 * AS BORDAS E BARRAS da mesa do mestre (ver GLOSSARY): os ícones dos módulos, a gaveta que abre ao lado deles e o
 * destaque de onde um arrasto vai cair.
 *
 * Todo módulo tem um ícone num lugar só, à vista quando ele não está na mesa. O do sino fica à vista sempre, porque é
 * ele que conta os pedidos.
 */
/** Quanto para fora da borda o ponteiro ainda conta como em cima dela. */
const REACH = 8

export class DeskDocks {
  constructor(private readonly drawer: HTMLElement) {}

  private dock(side: Side): HTMLElement | null {
    return document.querySelector<HTMLElement>(`[data-dock="${side}"]`)
  }

  item(id: string): HTMLElement | null {
    return document.querySelector<HTMLElement>(`[data-dock-item="${id}"]`)
  }

  sideOf(id: string): Side | undefined {
    return SIDES.find((side) => this.item(id)?.closest(`[data-dock="${side}"]`))
  }

  /** Onde cada ícone está na página agora: ao carregar, é o que o servidor escreveu. */
  read(): Docks {
    const at = (side: Side) => [...(this.dock(side)?.querySelectorAll<HTMLElement>('[data-dock-item]') ?? [])].map((item) => item.dataset.dockItem ?? '')
    return { left: at('left'), top: at('top'), bottom: at('bottom'), right: at('right') }
  }

  /** Põe os ícones no lugar deles, e só toca em quem mudou: um nó reposto perde o foco. */
  seat(docks: Docks, onDesk: Set<string>, open: string | null, isAway: (id: string) => boolean): void {
    for (const side of SIDES) {
      const dock = this.dock(side)
      if (!dock) continue
      docks[side].forEach((id, index) => {
        const item = this.item(id)
        if (!item) return
        if (dock.children[index] !== item) dock.insertBefore(item, dock.children[index] ?? null)
        item.hidden = onDesk.has(id) && !item.querySelector('[aria-controls]')
        item.toggleAttribute('data-away', isAway(id))
        item.querySelector('[data-desk-do="open"]')?.setAttribute('aria-expanded', open === id ? 'true' : 'false')
      })
    }
    for (const button of document.querySelectorAll<HTMLElement>('#gm-modules [data-desk-module]')) {
      const id = button.dataset.deskModule ?? ''
      const here = button.dataset.deskDo === 'place' ? onDesk.has(id) : !onDesk.has(id) && docks[button.dataset.dockTo as Side].includes(id)
      button.setAttribute('aria-pressed', here ? 'true' : 'false')
    }
  }

  /**
   * As notificações são UM nó só, que mora no pé da tela ou no módulo dele, em `module`. No pé só os avisos aparecem,
   * junto do sino.
   */
  seatInbox(module: HTMLElement | null): void {
    const inbox = document.getElementById('gm-inbox')
    const home = module ? module.querySelector('[data-desk-body]') : document.querySelector('.ds-gm-foot')
    if (!inbox || !home) return
    const bell = this.item('inbox')?.getBoundingClientRect()
    inbox.dataset.side = this.sideOf('inbox')
    if (bell) {
      inbox.style.setProperty('--bell-left', `${bell.left}px`)
      inbox.style.setProperty('--bell-top', `${bell.top}px`)
    }
    if (inbox.parentElement === home) return
    home.append(inbox)
    inbox.toggleAttribute('data-placed', module !== null)
  }

  /** Encosta a gaveta na borda do ícone. Numa barra, ela nasce na altura dele. */
  anchorDrawer(id: string, size: { width: number; height: number }): void {
    const side = this.sideOf(id) ?? 'right'
    const [item, room] = [this.item(id)?.getBoundingClientRect(), this.drawer.parentElement?.getBoundingClientRect()]
    this.drawer.dataset.side = side
    this.drawer.style.setProperty('--drawer-width', `${size.width}px`)
    this.drawer.style.setProperty('--drawer-height', `${size.height}px`)
    if (item && room) this.drawer.style.setProperty('--drawer-left', `${Math.max(0, Math.min(item.left - room.left, room.width - size.width))}px`)
  }

  /** Mostra as bordas e barras durante o arrasto, acende a que está debaixo do ponteiro e diz qual é. */
  offer(event: MouseEvent): Side | null {
    document.body.setAttribute('data-docking', '')
    const side = this.sideAt(event)
    this.light(side)
    return side
  }

  withdraw(): void {
    document.body.removeAttribute('data-docking')
    this.light(null)
  }

  private light(side: Side | null): void {
    for (const each of SIDES) this.dock(each)?.toggleAttribute('data-hot', each === side)
  }

  /** A borda ou barra debaixo do ponteiro. */
  sideAt(event: MouseEvent): Side | null {
    const under = SIDES.find((side) => {
      const box = this.dock(side)?.getBoundingClientRect()
      return box && box.width > 0 && event.clientX >= box.left - REACH && event.clientX <= box.right + REACH && event.clientY >= box.top - REACH && event.clientY <= box.bottom + REACH
    })
    return under ?? null
  }

  /** Antes de qual ícone o que foi solto entra. */
  indexAt(side: Side, id: string, event: MouseEvent): number {
    const across = side === 'top' || side === 'bottom'
    const others = [...(this.dock(side)?.querySelectorAll<HTMLElement>('[data-dock-item]') ?? [])].filter((item) => item.dataset.dockItem !== id)
    const next = others.findIndex((item) => {
      const box = item.getBoundingClientRect()
      return box.width > 0 && (across ? event.clientX < box.left + box.width / 2 : event.clientY < box.top + box.height / 2)
    })
    return next < 0 ? others.length : next
  }
}
