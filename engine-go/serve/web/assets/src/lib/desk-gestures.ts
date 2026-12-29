import { followPointer } from '@/lib/desk-camera'
import { CELL, type DeskModule, jumpOver, nearestFree, type Point, resized, type Side } from '@/lib/desk-layout'
import { moduleBeingDragged } from '@/lib/desk-windows'
import type { GmDesk } from '@/lib/gm-desk'

/**
 * OS GESTOS da mesa infinita (ver GLOSSARY): traduz ponteiro, roda e teclado no que a mesa sabe fazer. O arranjo é do
 * `gm-desk.ts`; aqui não se guarda nada além do gesto em curso.
 *
 * # De quem é o gesto
 *
 * Quem está debaixo do ponteiro responde, e quem começou fica com ele até o fim: a roda em cima do mapa é do mapa, em
 * cima de uma lista que rola é da lista, e no resto é da mesa. Espaço ou o botão do meio dão a mesa em qualquer lugar.
 */
const DRAG_STARTS_AT = 5
const WHEEL_REST_MS = 220
/** Quanto para fora da janela o ponteiro precisa ir para o módulo sair dela. */
const OUTSIDE_BY = 6

/** Local, e não a do `scene-nav`: duas entradas que dividem um arquivo fazem o empacotador criar um terceiro, que toda página baixaria. */
function isTyping(): boolean {
  return document.activeElement?.closest('input, textarea, select, [contenteditable]') != null
}

function isOutside({ clientX, clientY }: MouseEvent): boolean {
  return clientX < -OUTSIDE_BY || clientY < -OUTSIDE_BY || clientX > window.innerWidth + OUTSIDE_BY || clientY > window.innerHeight + OUTSIDE_BY
}

/** Onde um módulo cairia: uma borda, ou uma vaga da mesa. */
type Landing = { side: Side | null; spot: Point }

export class DeskGestures {
  private wheelTimer = 0
  private wheelOwner: 'desk' | 'map' | 'module' | null = null

  constructor(
    private readonly desk: HTMLElement,
    private readonly world: HTMLElement,
    private readonly gmDesk: GmDesk,
  ) {}

  listen(): void {
    this.desk.addEventListener('wheel', (event) => this.onWheel(event), { passive: false, capture: true })
    this.desk.addEventListener('pointerdown', (event) => this.onPointerDown(event), true)
    this.desk.addEventListener('auxclick', (event) => event.button === 1 && event.preventDefault())
    document.addEventListener('pointerdown', (event) => this.onDockPointerDown(event))
    document.addEventListener('dragover', (event) => this.onDragFromWindow(event))
    document.addEventListener('drop', (event) => this.onDropFromWindow(event))
    document.addEventListener('dragleave', (event) => event.relatedTarget === null && this.forgetLanding())
    window.addEventListener('keydown', (event) => this.onKeyDown(event), true)
    window.addEventListener('keyup', (event) => event.code === 'Space' && this.releaseHand())
    window.addEventListener('blur', () => this.releaseHand())
  }

  private ownerOf(event: WheelEvent): 'desk' | 'map' | 'module' {
    const target = event.target as Element
    if (this.desk.hasAttribute('data-hand') || this.world.querySelector('[data-moving]')) return 'desk'
    if (target.closest('.board-scene')) return 'map'
    if (event.ctrlKey || event.metaKey) return 'desk'
    for (let node: Element | null = target; node && node !== this.desk; node = node.parentElement) {
      if (node.scrollHeight > node.clientHeight + 1 && /auto|scroll/.test(getComputedStyle(node).overflowY)) return 'module'
    }
    return 'desk'
  }

  private onWheel(event: WheelEvent): void {
    if (!this.gmDesk.wide.matches || (event.target as Element).closest('dialog, [popover]')) return
    this.wheelOwner ??= this.ownerOf(event)
    window.clearTimeout(this.wheelTimer)
    this.wheelTimer = window.setTimeout(() => (this.wheelOwner = null), WHEEL_REST_MS)
    if (this.wheelOwner === 'module') return
    // O ZOOM DO NAVEGADOR nunca é o pedido: Ctrl com a roda é da mesa ou do mapa.
    event.preventDefault()
    if (this.wheelOwner === 'map') {
      // A inércia que escapou do mapa morre aqui, e não anda a mesa.
      if ((event.target as Element).closest('.board-scene')) this.gmDesk.camera.nameOwner('map')
      return
    }
    event.stopPropagation()
    const line = event.deltaMode === WheelEvent.DOM_DELTA_LINE ? 16 : 1
    if (event.ctrlKey || event.metaKey) this.gmDesk.camera.zoomAt(event, Math.exp(-Math.max(-60, Math.min(60, event.deltaY * line)) / 300))
    else this.gmDesk.camera.pan(-event.deltaX * line, -event.deltaY * line)
  }

  private onPointerDown(event: PointerEvent): void {
    const target = event.target as Element
    if (!this.gmDesk.wide.matches || target.closest('dialog, [popover]')) return
    const onEmpty = event.button === 0 && (target === this.desk || target === this.world)
    if (event.button === 1 || onEmpty || (event.button === 0 && this.desk.hasAttribute('data-hand'))) {
      this.grabDesk(event)
      return
    }
    if (event.button !== 0) return
    const mini = target.closest<SVGSVGElement>('[data-desk-mini]')
    if (mini) {
      this.gmDesk.camera.followMinimap(event, mini)
      return
    }
    const id = target.closest('[data-module]')?.getAttribute('data-module')
    if (!id) return
    if (id === this.gmDesk.opened) {
      if (target.closest('.ds-desk-head') && !target.closest('button:not([data-desk-grip])')) this.pullFromDock(event, id)
      return
    }
    if (target.closest('[data-desk-size]')) this.grabModule(event, id, true)
    else if (target.closest('.ds-desk-head') && !target.closest('button:not([data-desk-grip])')) this.grabModule(event, id, false)
  }

  private grabDesk(event: PointerEvent): void {
    event.preventDefault()
    event.stopPropagation()
    this.desk.setAttribute('data-panning', '')
    let last = { x: event.clientX, y: event.clientY }
    followPointer(
      (now) => {
        this.gmDesk.camera.pan(now.clientX - last.x, now.clientY - last.y)
        last = { x: now.clientX, y: now.clientY }
      },
      () => this.desk.removeAttribute('data-panning'),
    )
  }

  private grabModule(event: PointerEvent, id: string, sizing: boolean): void {
    const [module, box] = [this.gmDesk.find(id), this.gmDesk.boxOf(id)]
    const ghost = this.world.querySelector<HTMLElement>('[data-desk-ghost]')
    if (!module || !box || !ghost) return
    event.preventDefault()
    const from = this.gmDesk.camera.onDesk(event)
    let next: DeskModule[] | null = null
    followPointer(
      (now) => {
        if (!next && Math.hypot(now.clientX - event.clientX, now.clientY - event.clientY) < DRAG_STARTS_AT) return
        const at = this.gmDesk.camera.onDesk(now)
        const [dx, dy] = [(at.x - from.x) / CELL, (at.y - from.y) / CELL]
        box.setAttribute('data-moving', '')
        this.gmDesk.glide()
        if (!sizing) {
          this.gmDesk.edges.offer(now)
          this.offerWindow(now, id)
        }
        ghost.hidden = false
        const free = sizing ? { ...module, w: Math.max(3, module.w + dx), h: Math.max(3, module.h + dy) } : { ...module, x: module.x + dx, y: module.y + dy }
        next = sizing ? resized(this.gmDesk.modules, id, { w: Math.round(free.w), h: Math.round(free.h) }) : this.movedTo(free)
        for (const other of next) {
          const target = other.id === id ? ghost : this.gmDesk.boxOf(other.id)
          if (target) this.gmDesk.put(target, other)
        }
        this.gmDesk.put(box, free)
      },
      (last) => {
        box.removeAttribute('data-moving')
        ghost.hidden = true
        const side = next && !sizing && last.type !== 'pointercancel' ? this.gmDesk.edges.sideAt(last) : null
        this.gmDesk.edges.withdraw()
        if (next && !sizing && this.leavesWindow(last, id)) {
          this.gmDesk.draw()
          this.gmDesk.sendAway(id, last)
          return
        }
        if (side) {
          this.gmDesk.dropOn(side, id, last)
          return
        }
        if (!next || last.type === 'pointercancel') {
          this.gmDesk.draw()
          return
        }
        this.gmDesk.rearrange(next, `${this.gmDesk.subjectOf(id)} mudou de ${sizing ? 'tamanho' : 'lugar'}`)
        const landed = this.gmDesk.find(id)
        if (landed) this.gmDesk.camera.bringHeadIn(landed)
      },
    )
  }

  private onDockPointerDown(event: PointerEvent): void {
    const id = (event.target as Element).closest<HTMLElement>('[data-dock-item]')?.dataset.dockItem
    if (id && event.button === 0 && this.gmDesk.wide.matches) this.pullFromDock(event, id)
  }

  /** Arrasta um módulo para fora da borda: solto na mesa, ele entra ali; solto noutra borda ou barra, muda de lugar. */
  private pullFromDock(event: PointerEvent, id: string): void {
    let landing: Landing | null = null
    followPointer(
      (now) => {
        if (!landing && Math.hypot(now.clientX - event.clientX, now.clientY - event.clientY) < DRAG_STARTS_AT) return
        landing = this.showLanding(now, id)
        this.offerWindow(now, id)
      },
      (last) => {
        this.forgetLanding()
        if (!landing) return
        // O CLIQUE que o navegador dá ao soltar em cima do ícone abriria o módulo que acabou de mudar de lugar.
        const swallow = (click: MouseEvent) => click.stopImmediatePropagation()
        window.addEventListener('click', swallow, { capture: true, once: true })
        window.setTimeout(() => window.removeEventListener('click', swallow, true))
        if (last.type === 'pointercancel') return
        if (this.leavesWindow(last, id)) this.gmDesk.sendAway(id, last)
        else this.land(last, id, landing)
      },
    )
  }

  /** Mostra onde o módulo cairia se fosse solto agora: numa borda acesa, ou na vaga mais perto da mesa. */
  private showLanding(event: MouseEvent, id: string): Landing {
    const { width, height } = this.gmDesk.sizeOf(id)
    const side = this.gmDesk.edges.offer(event)
    const at = this.gmDesk.camera.onDesk(event)
    const wanted: DeskModule = { id, w: width / CELL, h: height / CELL, x: Math.round(at.x / CELL - 1), y: Math.round(at.y / CELL) }
    const spot = nearestFree(wanted, this.gmDesk.modules)
    const ghost = this.world.querySelector<HTMLElement>('[data-desk-ghost]')
    if (ghost) {
      ghost.hidden = side !== null
      this.gmDesk.put(ghost, { ...wanted, ...spot })
    }
    return { side, spot }
  }

  private forgetLanding(): void {
    this.gmDesk.edges.withdraw()
    this.world.querySelector('[data-desk-ghost]')?.setAttribute('hidden', '')
  }

  private land(event: MouseEvent, id: string, { side, spot }: Landing): void {
    if (side) this.gmDesk.dropOn(side, id, event)
    else this.gmDesk.place(id, spot)
  }

  // ── entre janelas ────────────────────────────────────────────────────────────

  private leavesWindow(event: PointerEvent, id: string): boolean {
    return event.type !== 'pointercancel' && isOutside(event) && this.gmDesk.hasWindow(id)
  }

  private offerWindow(event: PointerEvent, id: string): void {
    if (this.leavesWindow(event, id)) this.gmDesk.camera.hint('Solte para abrir em outra janela')
  }

  /** O módulo que vem de OUTRA janela chega pelo arrasto nativo do navegador, o único que atravessa janelas. */
  private onDragFromWindow(event: DragEvent): void {
    const id = moduleBeingDragged(event)
    if (!id || !this.gmDesk.wide.matches) return
    event.preventDefault()
    this.showLanding(event, id)
  }

  private onDropFromWindow(event: DragEvent): void {
    const id = moduleBeingDragged(event)
    if (!id || !this.gmDesk.wide.matches) return
    event.preventDefault()
    const landing = this.showLanding(event, id)
    this.forgetLanding()
    this.land(event, id, landing)
    this.gmDesk.windows.close(id)
  }

  /** O arranjo com `wanted` na vaga mais perto de onde está sendo solto. */
  private movedTo(wanted: DeskModule): DeskModule[] {
    const others = this.gmDesk.modules.filter((other) => other.id !== wanted.id)
    const spot = nearestFree({ ...wanted, x: Math.round(wanted.x), y: Math.round(wanted.y) }, others)
    return this.gmDesk.modules.map((module) => (module.id === wanted.id ? { ...module, ...spot } : module))
  }

  private onKeyDown(event: KeyboardEvent): void {
    if (!this.gmDesk.wide.matches || isTyping() || document.querySelector('dialog[open], :popover-open')) return
    if (event.key.toLowerCase() === 'z' && (event.ctrlKey || event.metaKey) && !event.shiftKey) {
      if (!this.gmDesk.canUndo) return
      event.preventDefault()
      this.gmDesk.undo()
      return
    }
    if (event.key === 'Escape' && this.gmDesk.opened) {
      // A CRIATURA aberta dentro do módulo fecha primeiro, e quem a fecha é ela.
      if (this.desk.querySelector('[role="dialog"][data-expanded]')) return
      this.gmDesk.open(null)
      return
    }
    const grip = document.activeElement?.closest('[data-desk-grip]')
    if (grip) {
      this.moveByKey(event, grip.closest('[data-module]')?.getAttribute('data-module') ?? '')
      return
    }
    // Num botão com o foco do TECLADO, Espaço é o clique dele.
    if (event.code !== 'Space' || document.activeElement?.matches(':focus-visible:not(body, main)')) return
    event.preventDefault()
    this.desk.setAttribute('data-hand', '')
  }

  private releaseHand(): void {
    this.desk.removeAttribute('data-hand')
  }

  private moveByKey(event: KeyboardEvent, id: string): void {
    const steps: Record<string, Point> = { ArrowLeft: { x: -1, y: 0 }, ArrowRight: { x: 1, y: 0 }, ArrowUp: { x: 0, y: -1 }, ArrowDown: { x: 0, y: 1 } }
    const [step, module] = [steps[event.key], this.gmDesk.find(id)]
    if (!step || !module) return
    event.preventDefault()
    event.stopPropagation()
    if (event.shiftKey) {
      this.gmDesk.rearrange(resized(this.gmDesk.modules, id, { w: module.w + step.x, h: module.h + step.y }), `${this.gmDesk.subjectOf(id)} mudou de tamanho`)
      return
    }
    const moved = { ...module, x: module.x + step.x, y: module.y + step.y }
    this.gmDesk.rearrange(jumpOver(this.gmDesk.modules, moved, step), `${this.gmDesk.subjectOf(id)} mudou de lugar`)
    this.gmDesk.camera.bringHeadIn(this.gmDesk.find(id) ?? moved)
  }
}
