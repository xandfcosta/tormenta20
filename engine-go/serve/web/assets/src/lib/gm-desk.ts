import { DeskCamera, followPointer, HINT_MS } from '@/lib/desk-camera'
import { boundsOf, cameraOver, CELL, type DeskModule, firstLayout, GAP, jumpOver, nearestFree, type Point, readSaved, resized, type SavedDesk, seenThrough } from '@/lib/desk-layout'

/**
 * A MESA INFINITA do mestre (ver GLOSSARY): move e redimensiona os módulos, anda e muda o zoom.
 *
 * # Onde mora o estado
 *
 * O arranjo é do APARELHO: fica no `localStorage` e é escrito no estilo das caixas dos módulos, que não são região do
 * fluxo. O servidor remenda o que está DENTRO delas e nunca lhes toca.
 *
 * # De quem é o gesto
 *
 * Quem está debaixo do ponteiro responde, e quem começou fica com ele até o fim: a roda em cima do mapa é do mapa, em
 * cima de uma lista que rola é da lista, e no resto é da mesa. Espaço ou o botão do meio dão a mesa em qualquer lugar.
 */
const STORAGE_KEY = 't20:gm-desk'
const DESKTOP = '(min-width: 64rem)'
const DRAG_STARTS_AT = 5
const WHEEL_REST_MS = 220
const GLIDE_MS = 260
const UNDO_MS = 6000
const UNDO_STEPS = 40


/** Local, e não a do `scene-nav`: duas entradas que dividem um arquivo fazem o empacotador criar um terceiro, que toda página baixaria. */
function isTyping(): boolean {
  return document.activeElement?.closest('input, textarea, select, [contenteditable]') != null
}

/**
 * Liga a mesa infinita na tela do mestre. Sem ela na página, não faz nada; abaixo do desktop ela fica quieta.
 *
 * @example attachGmDesk()
 */
export function attachGmDesk(storage: Storage = window.localStorage): void {
  const desk = document.querySelector<HTMLElement>('[data-desk]')
  const world = desk?.querySelector<HTMLElement>('[data-desk-world]')
  if (desk && world) new GmDesk(desk, world, storage).start()
}

class GmDesk {
  private modules: DeskModule[] = []
  private past: SavedDesk[] = []
  /** Enquanto o mestre não arruma nada, a mesa acompanha o tamanho da janela. */
  private arranged = false
  private saveTimer = 0
  private glideTimer = 0
  private undoTimer = 0
  private wheelTimer = 0
  private wheelOwner: 'desk' | 'map' | 'module' | null = null
  private readonly camera: DeskCamera
  private readonly wide = window.matchMedia(DESKTOP)

  constructor(
    private readonly desk: HTMLElement,
    private readonly world: HTMLElement,
    private readonly storage: Storage,
  ) {
    this.camera = new DeskCamera(desk, world, { modules: () => this.shown(), moved: () => this.saveSoon() })
  }

  start(): void {
    const idsOf = (selector: string) => [...this.world.querySelectorAll<HTMLElement>(selector)].map((box) => box.dataset.module ?? '')
    const saved = readSaved(this.storage.getItem(STORAGE_KEY), { known: idsOf('[data-module]'), always: idsOf('[data-module]:not([data-module-optional])') })
    this.arranged = saved !== null
    if (saved) {
      this.modules = saved.modules
      this.camera.at = saved.camera
    }
    new ResizeObserver(() => this.fitToView()).observe(this.desk)
    // RECOLHER A FILA é um sinal do Datastar, que chega aqui como classe.
    new MutationObserver(() => this.onQueueToggled()).observe(this.desk, { attributes: true, attributeFilter: ['class'] })
    this.wide.addEventListener('change', () => this.fitToView())
    this.desk.addEventListener('wheel', (event) => this.onWheel(event), { passive: false, capture: true })
    this.desk.addEventListener('pointerdown', (event) => this.onPointerDown(event), true)
    this.desk.addEventListener('auxclick', (event) => event.button === 1 && event.preventDefault())
    document.addEventListener('click', (event) => this.onClick(event), true)
    window.addEventListener('keydown', (event) => this.onKeyDown(event), true)
    window.addEventListener('keyup', (event) => event.code === 'Space' && this.releaseHand())
    window.addEventListener('blur', () => this.releaseHand())
    window.addEventListener('pagehide', () => this.saveTimer && this.save())
    this.fitToView()
  }

  // ── o desenho ────────────────────────────────────────────────────────────────

  private fitToView(): void {
    if (this.wide.matches && !this.arranged && this.camera.view.height > 0) this.modules = firstLayout(this.camera.view, this.queueIsOpen())
    this.draw()
  }

  private queueIsOpen(): boolean {
    return !this.desk.classList.contains('ds-gm-no-queue')
  }

  /** Quem arrumou a mesa com a Fila recolhida pode ter tomado o lugar dela: ao abrir, ela vai para a vaga mais perto. */
  private onQueueToggled(): void {
    const queue = this.find('queue')
    if (this.arranged && queue && this.queueIsOpen()) this.modules = this.movedTo(queue)
    this.fitToView()
  }

  private boxOf(id: string): HTMLElement | null {
    return this.world.querySelector<HTMLElement>(`[data-module="${id}"]`)
  }

  private find(id: string): DeskModule | undefined {
    return this.modules.find((module) => module.id === id)
  }

  /** Os módulos à vista. A Fila recolhida não está entre eles, e o lugar dela continua ocupado para quando voltar. */
  private shown(): DeskModule[] {
    return this.modules.filter((module) => this.boxOf(module.id)?.offsetParent != null)
  }

  private draw(): void {
    this.seatInbox()
    if (!this.wide.matches || this.modules.length === 0) return
    this.desk.setAttribute('data-desk-ready', '')
    for (const box of this.world.querySelectorAll<HTMLElement>('[data-module-optional]')) box.toggleAttribute('data-placed', this.find(box.dataset.module ?? '') !== undefined)
    for (const module of this.modules) {
      const box = this.boxOf(module.id)
      if (box && !box.hasAttribute('data-moving')) this.put(box, module)
    }
    const onDesk = new Set(this.shown().map((module) => module.id))
    for (const row of document.querySelectorAll<HTMLElement>('#gm-modules [data-desk-module]')) row.toggleAttribute('data-on-desk', onDesk.has(row.dataset.deskModule ?? ''))
    this.camera.draw()
  }

  /** Em variáveis, e não em `left` e `width`: quem as lê é só o CSS do desktop, e o celular não herda caixa nenhuma. */
  private put(box: HTMLElement, area: Omit<DeskModule, 'id'>): void {
    const pixels = { left: area.x * CELL + GAP, top: area.y * CELL + GAP, width: area.w * CELL - GAP, height: area.h * CELL - GAP }
    for (const [side, value] of Object.entries(pixels)) box.style.setProperty(`--module-${side}`, `${value}px`)
  }

  // ── o arranjo ────────────────────────────────────────────────────────────────

  /** Andar pela mesa sem arrumá-la não guarda nada: ela continua acompanhando a janela. */
  private saveSoon(): void {
    if (!this.arranged) return
    window.clearTimeout(this.saveTimer)
    this.saveTimer = window.setTimeout(() => this.save(), WHEEL_REST_MS)
  }

  private save(): void {
    window.clearTimeout(this.saveTimer)
    this.saveTimer = 0
    this.storage.setItem(STORAGE_KEY, JSON.stringify({ modules: this.modules, camera: this.camera.resting } satisfies SavedDesk))
  }

  private rearrange(next: DeskModule[], what: string): void {
    this.past = [...this.past, { modules: this.modules, camera: this.camera.resting }].slice(-UNDO_STEPS)
    this.modules = next
    this.arranged = true
    this.glide()
    this.draw()
    this.save()
    this.offerUndo(what)
  }

  /** Os módulos DESLIZAM só quando alguém os arruma: numa janela que muda de tamanho eles já nascem no lugar. */
  private glide(): void {
    this.world.setAttribute('data-gliding', '')
    window.clearTimeout(this.glideTimer)
    this.glideTimer = window.setTimeout(() => this.world.removeAttribute('data-gliding'), GLIDE_MS)
  }

  private offerUndo(what: string): void {
    const toast = this.desk.querySelector<HTMLElement>('[data-desk-toast]')
    if (!toast) return
    const said = toast.querySelector('span')
    if (said) said.textContent = what
    toast.hidden = false
    window.clearTimeout(this.undoTimer)
    this.undoTimer = window.setTimeout(() => (toast.hidden = true), UNDO_MS)
  }

  private undo(): void {
    const before = this.past.pop()
    if (!before) return
    this.modules = before.modules
    this.glide()
    this.draw()
    this.save()
    this.camera.flyTo(before.camera)
    const toast = this.desk.querySelector<HTMLElement>('[data-desk-toast]')
    if (toast) toast.hidden = true
  }

  /** As notificações são UM nó só, que mora no pé da tela ou no módulo dele. No celular, sempre no pé. */
  private seatInbox(): void {
    const inbox = document.getElementById('gm-inbox')
    const box = this.boxOf('inbox')
    const foot = document.querySelector('.ds-gm-foot')
    if (!inbox || !box || !foot) return
    const placed = this.wide.matches && this.find('inbox') !== undefined
    const home = placed ? box.querySelector('[data-desk-body]') : foot
    if (!home || inbox.parentElement === home) return
    if (placed) inbox.querySelector<HTMLElement>('[data-inbox-close]')?.click()
    home.append(inbox)
    inbox.toggleAttribute('data-placed', placed)
  }

  /** Como o aviso de desfazer chama o módulo. */
  private subjectOf(id: string): string {
    return this.boxOf(id)?.dataset.moduleSubject ?? ''
  }

  /** Põe um opcional na mesa, no meio do que está à vista; quem já está nela só é mostrado. */
  private place(id: string): void {
    const box = this.boxOf(id)
    if (box && !this.find(id)) {
      const seen = seenThrough(this.camera.at, this.camera.view)
      const [w, h] = [Number(box.dataset.moduleWidth), Number(box.dataset.moduleHeight)]
      const wanted: DeskModule = { id, x: Math.round(seen.x + (seen.w - w) / 2), y: Math.round(seen.y), w, h }
      this.rearrange([...this.modules, { ...wanted, ...nearestFree(wanted, this.modules) }], `${this.subjectOf(id)} foi para a mesa`)
    }
    this.reveal(id)
  }

  private remove(id: string): void {
    this.rearrange(this.modules.filter((module) => module.id !== id), `${this.subjectOf(id)} saiu da mesa`)
  }

  private reveal(id: string): void {
    const [module, box] = [this.find(id), this.boxOf(id)]
    if (!module || !box) return
    this.camera.flyTo(cameraOver(module, this.camera.view))
    box.setAttribute('data-flash', '')
    window.setTimeout(() => box.removeAttribute('data-flash'), HINT_MS)
  }

  // ── os gestos ────────────────────────────────────────────────────────────────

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
    if (!this.wide.matches || (event.target as Element).closest('dialog, [popover]')) return
    this.wheelOwner ??= this.ownerOf(event)
    window.clearTimeout(this.wheelTimer)
    this.wheelTimer = window.setTimeout(() => (this.wheelOwner = null), WHEEL_REST_MS)
    if (this.wheelOwner === 'module') return
    // O ZOOM DO NAVEGADOR nunca é o pedido: Ctrl com a roda é da mesa ou do mapa.
    event.preventDefault()
    if (this.wheelOwner === 'map') {
      // A inércia que escapou do mapa morre aqui, e não anda a mesa.
      if ((event.target as Element).closest('.board-scene')) this.camera.nameOwner('map')
      return
    }
    event.stopPropagation()
    const line = event.deltaMode === WheelEvent.DOM_DELTA_LINE ? 16 : 1
    if (event.ctrlKey || event.metaKey) this.camera.zoomAt(event, Math.exp(-Math.max(-60, Math.min(60, event.deltaY * line)) / 300))
    else this.camera.pan(-event.deltaX * line, -event.deltaY * line)
  }

  private onPointerDown(event: PointerEvent): void {
    const target = event.target as Element
    if (!this.wide.matches || target.closest('dialog, [popover]')) return
    const onEmpty = event.button === 0 && (target === this.desk || target === this.world)
    if (event.button === 1 || onEmpty || (event.button === 0 && this.desk.hasAttribute('data-hand'))) {
      this.grabDesk(event)
      return
    }
    if (event.button !== 0) return
    const mini = target.closest<SVGSVGElement>('[data-desk-mini]')
    if (mini) {
      this.camera.followMinimap(event, mini)
      return
    }
    const id = target.closest('[data-module]')?.getAttribute('data-module')
    if (!id) return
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
        this.camera.pan(now.clientX - last.x, now.clientY - last.y)
        last = { x: now.clientX, y: now.clientY }
      },
      () => this.desk.removeAttribute('data-panning'),
    )
  }

  private grabModule(event: PointerEvent, id: string, sizing: boolean): void {
    const [module, box] = [this.find(id), this.boxOf(id)]
    const ghost = this.world.querySelector<HTMLElement>('[data-desk-ghost]')
    if (!module || !box || !ghost) return
    event.preventDefault()
    const from = this.camera.onDesk(event)
    let next: DeskModule[] | null = null
    followPointer(
      (now) => {
        if (!next && Math.hypot(now.clientX - event.clientX, now.clientY - event.clientY) < DRAG_STARTS_AT) return
        const at = this.camera.onDesk(now)
        const [dx, dy] = [(at.x - from.x) / CELL, (at.y - from.y) / CELL]
        box.setAttribute('data-moving', '')
        this.glide()
        ghost.hidden = false
        const free = sizing ? { ...module, w: Math.max(3, module.w + dx), h: Math.max(3, module.h + dy) } : { ...module, x: module.x + dx, y: module.y + dy }
        next = sizing ? resized(this.modules, id, { w: Math.round(free.w), h: Math.round(free.h) }) : this.movedTo(free)
        for (const other of next) {
          const target = other.id === id ? ghost : this.boxOf(other.id)
          if (target) this.put(target, other)
        }
        this.put(box, free)
      },
      (last) => {
        box.removeAttribute('data-moving')
        ghost.hidden = true
        if (!next || last.type === 'pointercancel') {
          this.draw()
          return
        }
        this.rearrange(next, `${this.subjectOf(id)} mudou de ${sizing ? 'tamanho' : 'lugar'}`)
        const landed = this.find(id)
        if (landed) this.camera.bringHeadIn(landed)
      },
    )
  }

  /** O arranjo com `wanted` na vaga mais perto de onde está sendo solto. */
  private movedTo(wanted: DeskModule): DeskModule[] {
    const others = this.modules.filter((other) => other.id !== wanted.id)
    const spot = nearestFree({ ...wanted, x: Math.round(wanted.x), y: Math.round(wanted.y) }, others)
    return this.modules.map((module) => (module.id === wanted.id ? { ...module, ...spot } : module))
  }

  private onClick(event: MouseEvent): void {
    const target = event.target as Element
    if (!this.wide.matches) return
    if (target.closest('[aria-controls="gm-inbox"]') && this.find('inbox')) {
      event.preventDefault()
      event.stopPropagation()
      this.reveal('inbox')
      return
    }
    const button = target.closest<HTMLElement>('[data-desk-do]')
    const [act, id] = [button?.dataset.deskDo, button?.dataset.deskModule]
    if (act === 'in') this.camera.zoom(1.2)
    if (act === 'out') this.camera.zoom(1 / 1.2)
    if (act === 'reset') this.camera.zoomBack()
    if (act === 'all') this.camera.flyTo(cameraOver(boundsOf(this.shown()), this.camera.view))
    if (act === 'undo') this.undo()
    if (act === 'place' && id) this.place(id)
    if (act === 'remove' && id) this.remove(id)
  }

  private onKeyDown(event: KeyboardEvent): void {
    if (!this.wide.matches || isTyping() || document.querySelector('dialog[open], :popover-open')) return
    if (event.key.toLowerCase() === 'z' && (event.ctrlKey || event.metaKey) && !event.shiftKey) {
      if (this.past.length === 0) return
      event.preventDefault()
      this.undo()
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
    const [step, module] = [steps[event.key], this.find(id)]
    if (!step || !module) return
    event.preventDefault()
    event.stopPropagation()
    if (event.shiftKey) {
      this.rearrange(resized(this.modules, id, { w: module.w + step.x, h: module.h + step.y }), `${this.subjectOf(id)} mudou de tamanho`)
      return
    }
    const moved = { ...module, x: module.x + step.x, y: module.y + step.y }
    this.rearrange(jumpOver(this.modules, moved, step), `${this.subjectOf(id)} mudou de lugar`)
    this.camera.bringHeadIn(this.find(id) ?? moved)
  }
}
