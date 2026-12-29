import { DeskCamera, followPointer, HINT_MS } from '@/lib/desk-camera'
import { DeskDocks } from '@/lib/desk-docks'
import { boundsOf, cameraOver, CELL, type DeskModule, dockedAt, type Docks, firstLayout, GAP, jumpOver, nearestFree, type Point, readSaved, resized, type SavedDesk, seenThrough, type Side } from '@/lib/desk-layout'

/**
 * A MESA INFINITA do mestre (ver GLOSSARY): move e redimensiona os módulos, anda e muda o zoom, e prende quem sai dela
 * nas bordas e barras.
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
  const drawer = desk?.querySelector<HTMLElement>('[data-desk-drawer]')
  if (desk && world && drawer) new GmDesk(desk, world, drawer, storage).start()
}

class GmDesk {
  /** Os módulos que estão NA MESA. Os outros são ícones nas bordas e barras. */
  private modules: DeskModule[] = []
  private docks: Docks
  /** O módulo aberto na gaveta. Não se guarda: a página abre com ela fechada. */
  private opened: string | null = null
  private past: SavedDesk[] = []
  /** Enquanto o mestre não arruma nada, a mesa acompanha o tamanho da janela. */
  private arranged = false
  private saveTimer = 0
  private glideTimer = 0
  private undoTimer = 0
  private wheelTimer = 0
  private wheelOwner: 'desk' | 'map' | 'module' | null = null
  private readonly camera: DeskCamera
  private readonly edges: DeskDocks
  private readonly wide = window.matchMedia(DESKTOP)

  constructor(
    private readonly desk: HTMLElement,
    private readonly world: HTMLElement,
    private readonly drawer: HTMLElement,
    private readonly storage: Storage,
  ) {
    this.camera = new DeskCamera(desk, world, { modules: () => this.modules, moved: () => this.saveSoon() })
    this.edges = new DeskDocks(drawer)
    this.docks = this.edges.read()
  }

  start(): void {
    const saved = readSaved(this.storage.getItem(STORAGE_KEY), this.docks)
    const opening = [...this.world.querySelectorAll<HTMLElement>('[data-module-on-desk]')].map((box) => ({ id: box.dataset.module ?? '', x: 0, y: 0, w: 1, h: 1 }))
    this.look(saved ?? { modules: opening, camera: this.camera.at, docks: this.docks, arranged: false })
    this.camera.at = saved?.camera ?? this.camera.at
    new ResizeObserver(() => this.fitToView()).observe(this.desk)
    this.wide.addEventListener('change', () => this.fitToView())
    this.desk.addEventListener('wheel', (event) => this.onWheel(event), { passive: false, capture: true })
    this.desk.addEventListener('pointerdown', (event) => this.onPointerDown(event), true)
    this.desk.addEventListener('auxclick', (event) => event.button === 1 && event.preventDefault())
    document.addEventListener('pointerdown', (event) => this.onDockPointerDown(event))
    document.addEventListener('click', (event) => this.onClick(event), true)
    window.addEventListener('keydown', (event) => this.onKeyDown(event), true)
    window.addEventListener('keyup', (event) => event.code === 'Space' && this.releaseHand())
    window.addEventListener('blur', () => this.releaseHand())
    window.addEventListener('pagehide', () => this.saveTimer && this.save())
    this.fitToView()
  }

  // ── o desenho ────────────────────────────────────────────────────────────────

  /** Toma um arranjo inteiro: o guardado, ou o que o Desfazer devolve. */
  private look(arrangement: SavedDesk): void {
    this.modules = arrangement.modules
    this.docks = arrangement.docks
    this.arranged = arrangement.arranged
  }

  private get arrangement(): SavedDesk {
    return { modules: this.modules, camera: this.camera.resting, docks: this.docks, arranged: this.arranged }
  }

  private fitToView(): void {
    if (this.wide.matches && !this.arranged && this.camera.view.height > 0) {
      this.modules = firstLayout(this.camera.view, this.modules.map((module) => module.id))
    }
    this.draw()
  }

  private boxOf(id: string): HTMLElement | null {
    return this.desk.querySelector<HTMLElement>(`[data-module="${id}"]`)
  }

  private find(id: string): DeskModule | undefined {
    return this.modules.find((module) => module.id === id)
  }

  private draw(): void {
    if (!this.wide.matches) this.opened = null
    // OS ÍCONES primeiro: a gaveta e o painel do sino nascem de onde eles estão.
    this.edges.seat(this.docks, new Set(this.modules.map((module) => module.id)), this.opened)
    this.seatModules()
    this.edges.seatInbox(this.wide.matches && this.find('inbox') ? this.boxOf('inbox') : null)
    if (!this.wide.matches || this.camera.view.height === 0) return
    this.desk.setAttribute('data-desk-ready', '')
    for (const module of this.modules) {
      const box = this.boxOf(module.id)
      if (box && !box.hasAttribute('data-moving')) this.put(box, module)
    }
    this.camera.draw()
  }

  /** A caixa do módulo aberto vai para a gaveta, e as outras ficam na mesa: à vista, só as que estão postas nela. */
  private seatModules(): void {
    for (const box of this.desk.querySelectorAll<HTMLElement>('[data-module]')) {
      const id = box.dataset.module ?? ''
      const home = id === this.opened ? this.drawer : this.world
      if (box.parentElement !== home) home.append(box)
      box.toggleAttribute('data-placed', this.find(id) !== undefined)
    }
    if (this.opened) this.edges.anchorDrawer(this.opened, this.sizeOf(this.opened))
  }

  private sizeOf(id: string): { width: number; height: number } {
    const box = this.boxOf(id)
    return { width: Number(box?.dataset.moduleWidth) * CELL, height: Number(box?.dataset.moduleHeight) * CELL }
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
    this.storage.setItem(STORAGE_KEY, JSON.stringify(this.arrangement))
  }

  private rearrange(next: DeskModule[], what: string): void {
    this.change({ modules: next, arranged: true }, what)
  }

  /** Muda o arranjo, guarda e oferece a volta. */
  private change(next: Partial<SavedDesk>, what: string): void {
    this.past = [...this.past, this.arrangement].slice(-UNDO_STEPS)
    this.look({ ...this.arrangement, ...next })
    this.glide()
    this.fitToView()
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
    this.look(before)
    this.opened = null
    this.glide()
    this.fitToView()
    this.save()
    this.camera.flyTo(before.camera)
    const toast = this.desk.querySelector<HTMLElement>('[data-desk-toast]')
    if (toast) toast.hidden = true
  }

  /** Como o aviso de desfazer chama o módulo. */
  private subjectOf(id: string): string {
    return this.boxOf(id)?.dataset.moduleSubject ?? ''
  }

  /** Põe o módulo na mesa, em `at` ou no meio do que está à vista; quem já está nela só é mostrado. */
  private place(id: string, at?: Point): void {
    if (this.opened === id) this.opened = null
    if (!this.find(id)) this.change(this.withModule(id, at), `${this.subjectOf(id)} foi para a mesa`)
    // SOLTO com a mão, ele fica onde caiu; na mesa como ela abre, tudo já está à vista.
    const placed = this.find(id)
    if (at && placed) this.camera.bringHeadIn(placed)
    else if (this.arranged) this.reveal(id)
    else this.camera.flyTo({ x: 0, y: 0, z: 1 })
  }

  /** Numa mesa que ninguém arrumou, a Fila e o Tabuleiro voltam ao lugar com que ela abre. */
  private withModule(id: string, at?: Point): Partial<SavedDesk> {
    const { width, height } = this.sizeOf(id)
    const [w, h] = [width / CELL, height / CELL]
    const seen = seenThrough(this.camera.at, this.camera.view)
    const spot = at ?? { x: Math.round(seen.x + (seen.w - w) / 2), y: Math.round(seen.y) }
    const wanted: DeskModule = { id, w, h, ...spot }
    const opens = !at && this.boxOf(id)?.hasAttribute('data-module-on-desk')
    return { modules: [...this.modules, { ...wanted, ...nearestFree(wanted, this.modules) }], arranged: this.arranged || !opens }
  }

  /** Tira o módulo da mesa: ele fica no ícone dele, na borda de onde veio ou na que se escolheu. */
  private dock(id: string, docks: Docks = this.docks): void {
    const wasOnDesk = this.find(id) !== undefined
    // MUDAR O SINO de borda não tira as notificações da mesa.
    const leaves = docks === this.docks || id !== 'inbox'
    if (this.opened === id) this.opened = null
    this.change({ docks, modules: leaves ? this.modules.filter((module) => module.id !== id) : this.modules }, `${this.subjectOf(id)} ${wasOnDesk && leaves ? 'saiu da mesa' : 'mudou de borda'}`)
  }

  private dropOn(side: Side, id: string, event: PointerEvent): void {
    this.dock(id, dockedAt(this.docks, id, side, this.edges.indexAt(side, id, event)))
  }

  private open(id: string | null): void {
    const before = this.opened
    this.opened = id === before ? null : id
    this.draw()
    if (this.opened) this.boxOf(this.opened)?.querySelector<HTMLElement>('[data-desk-do="close"]')?.focus({ preventScroll: true })
    else if (before) this.edges.item(before)?.querySelector('button')?.focus({ preventScroll: true })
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
    if (id === this.opened) {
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
        if (!sizing) this.edges.offer(now)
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
        const side = next && !sizing && last.type !== 'pointercancel' ? this.edges.sideAt(last) : null
        this.edges.withdraw()
        if (side) {
          this.dropOn(side, id, last)
          return
        }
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

  private onDockPointerDown(event: PointerEvent): void {
    const id = (event.target as Element).closest<HTMLElement>('[data-dock-item]')?.dataset.dockItem
    if (id && event.button === 0 && this.wide.matches) this.pullFromDock(event, id)
  }

  /** Arrasta um módulo para fora da borda: solto na mesa, ele entra ali; solto noutra borda ou barra, muda de lugar. */
  private pullFromDock(event: PointerEvent, id: string): void {
    const ghost = this.world.querySelector<HTMLElement>('[data-desk-ghost]')
    if (!ghost) return
    const { width, height } = this.sizeOf(id)
    let pulled = false
    let side: Side | null = null
    let spot: Point = { x: 0, y: 0 }
    followPointer(
      (now) => {
        if (!pulled && Math.hypot(now.clientX - event.clientX, now.clientY - event.clientY) < DRAG_STARTS_AT) return
        pulled = true
        side = this.edges.offer(now)
        const at = this.camera.onDesk(now)
        const wanted: DeskModule = { id, w: width / CELL, h: height / CELL, x: Math.round(at.x / CELL - 1), y: Math.round(at.y / CELL) }
        spot = nearestFree(wanted, this.modules)
        ghost.hidden = side !== null
        this.put(ghost, { ...wanted, ...spot })
      },
      (last) => {
        this.edges.withdraw()
        ghost.hidden = true
        if (!pulled) return
        // O CLIQUE que o navegador dá ao soltar em cima do ícone abriria o módulo que acabou de mudar de lugar.
        const swallow = (click: MouseEvent) => click.stopImmediatePropagation()
        window.addEventListener('click', swallow, { capture: true, once: true })
        window.setTimeout(() => window.removeEventListener('click', swallow, true))
        if (last.type === 'pointercancel') return
        if (side) this.dropOn(side, id, last)
        else this.place(id, spot)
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
    if (act === 'all' && this.modules.length > 0) this.camera.flyTo(cameraOver(boundsOf(this.modules), this.camera.view))
    if (act === 'undo') this.undo()
    if (act === 'place' && id) this.place(id)
    if (act === 'remove' && id) this.dock(id)
    if (act === 'dock' && id) {
      const to = button?.dataset.dockTo as Side
      this.dock(id, dockedAt(this.docks, id, to, this.docks[to].length))
    }
    if (act === 'open' && id) this.open(id)
    if (act === 'close') this.open(null)
  }

  private onKeyDown(event: KeyboardEvent): void {
    if (!this.wide.matches || isTyping() || document.querySelector('dialog[open], :popover-open')) return
    if (event.key.toLowerCase() === 'z' && (event.ctrlKey || event.metaKey) && !event.shiftKey) {
      if (this.past.length === 0) return
      event.preventDefault()
      this.undo()
      return
    }
    if (event.key === 'Escape' && this.opened) {
      this.open(null)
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
