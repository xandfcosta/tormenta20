import { receiveOnMap } from '@/lib/map-drop'
import { DeskCamera, HINT_MS } from '@/lib/desk-camera'
import { DeskDocks } from '@/lib/desk-docks'
import { DeskGestures } from '@/lib/desk-gestures'
import { listenForPresets } from '@/lib/desk-presets'
import { DeskWindows } from '@/lib/desk-windows'
import { boundsOf, cameraOver, CELL, type DeskModule, dockedAt, type Docks, firstLayout, GAP, nearestFree, type Point, readSaved, type SavedDesk, seenThrough, type Side, withPreset } from '@/lib/desk-layout'

/**
 * A MESA INFINITA do mestre (ver GLOSSARY): move e redimensiona os módulos, anda e muda o zoom, e prende quem sai dela
 * nas bordas e barras.
 *
 * # Onde mora o estado
 *
 * O arranjo é do APARELHO: fica no `localStorage` e é escrito no estilo das caixas dos módulos, que não são região do
 * fluxo. O servidor remenda o que está DENTRO delas e nunca lhes toca.
 */
const STORAGE_KEY = 't20:gm-desk'
const DESKTOP = '(min-width: 64rem)'
const SAVE_REST_MS = 220
const GLIDE_MS = 260
const UNDO_MS = 6000
const UNDO_STEPS = 40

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

export class GmDesk {
  /** Os módulos que estão NA MESA. Os outros são ícones nas bordas e barras. */
  modules: DeskModule[] = []
  docks: Docks
  /** O módulo aberto na gaveta. Não se guarda: a página abre com ela fechada. */
  opened: string | null = null
  private past: SavedDesk[] = []
  /** Enquanto o mestre não arruma nada, a mesa acompanha o tamanho da janela. */
  private arranged = false
  private saveTimer = 0
  private glideTimer = 0
  private undoTimer = 0
  readonly camera: DeskCamera
  readonly edges: DeskDocks
  readonly windows: DeskWindows
  /** Onde estava na mesa cada módulo que foi para outra janela: é para lá que ele volta. */
  private readonly spots = new Map<string, Point>()
  readonly wide = window.matchMedia(DESKTOP)

  constructor(
    private readonly desk: HTMLElement,
    private readonly world: HTMLElement,
    private readonly drawer: HTMLElement,
    private readonly storage: Storage,
  ) {
    this.camera = new DeskCamera(desk, world, { modules: () => this.modules, moved: () => this.saveSoon() })
    this.edges = new DeskDocks(drawer)
    this.docks = this.edges.read()
    this.windows = new DeskWindows({ boxOf: (id) => this.boxOf(id), arrived: (id) => this.leaveFor(id), left: () => this.draw(), comesBack: (id) => this.place(id, this.spots.get(id)) })
  }

  start(): void {
    const saved = readSaved(this.storage.getItem(STORAGE_KEY), this.docks)
    const opening = [...this.world.querySelectorAll<HTMLElement>('[data-module-on-desk]')].map((box) => ({ id: box.dataset.module ?? '', x: 0, y: 0, w: 1, h: 1 }))
    this.look(saved ?? { modules: opening, camera: this.camera.at, docks: this.docks, arranged: false })
    this.camera.at = saved?.camera ?? this.camera.at
    new ResizeObserver(() => this.fitToView()).observe(this.desk)
    this.wide.addEventListener('change', () => {
      this.fitToView()
      this.greetWindows()
    })
    new DeskGestures(this.desk, this.world, this).listen()
    document.addEventListener('click', (event) => this.onClick(event), true)
    window.addEventListener('pagehide', () => this.saveTimer && this.save())
    this.windows.listen()
    listenForPresets(this)
    const mark = document.querySelector<HTMLElement>('[data-creature-mark]')
    if (mark) receiveOnMap(mark, { takesCreatures: true, say: (text) => this.camera.hint(text) })
    this.fitToView()
    this.greetWindows()
  }

  /** Só a mesa do desktop recebe módulo de volta. */
  private greetWindows(): void {
    if (this.wide.matches) this.windows.rollCall()
    else this.windows.farewell()
  }

  // ── o desenho ────────────────────────────────────────────────────────────────

  /** Toma um arranjo inteiro: o guardado, ou o que o Desfazer devolve. */
  private look(arrangement: SavedDesk): void {
    this.modules = arrangement.modules
    this.docks = arrangement.docks
    this.arranged = arrangement.arranged
  }

  get arrangement(): SavedDesk {
    return { modules: this.modules, camera: this.camera.resting, docks: this.docks, arranged: this.arranged }
  }

  private fitToView(): void {
    if (this.wide.matches && !this.arranged && this.camera.view.height > 0) {
      this.modules = firstLayout(this.camera.view, this.modules.map((module) => module.id))
    }
    this.draw()
  }

  boxOf(id: string): HTMLElement | null {
    return this.desk.querySelector<HTMLElement>(`[data-module="${id}"]`)
  }

  find(id: string): DeskModule | undefined {
    return this.modules.find((module) => module.id === id)
  }

  draw(): void {
    if (!this.wide.matches) this.opened = null
    // OS ÍCONES primeiro: a gaveta e o painel do sino nascem de onde eles estão.
    this.edges.seat(this.docks, new Set(this.modules.map((module) => module.id)), this.opened, (id) => this.windows.isAway(id))
    this.seatModules()
    this.edges.seatInbox(this.wide.matches && (this.find('inbox') || this.opened === 'inbox') ? this.boxOf('inbox') : null)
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

  sizeOf(id: string): { width: number; height: number } {
    const box = this.boxOf(id)
    return { width: Number(box?.dataset.moduleWidth) * CELL, height: Number(box?.dataset.moduleHeight) * CELL }
  }

  /** Em variáveis, e não em `left` e `width`: quem as lê é só o CSS do desktop, e o celular não herda caixa nenhuma. */
  put(box: HTMLElement, area: Omit<DeskModule, 'id'>): void {
    const pixels = { left: area.x * CELL + GAP, top: area.y * CELL + GAP, width: area.w * CELL - GAP, height: area.h * CELL - GAP }
    for (const [side, value] of Object.entries(pixels)) box.style.setProperty(`--module-${side}`, `${value}px`)
  }

  // ── o arranjo ────────────────────────────────────────────────────────────────

  /** Andar pela mesa sem arrumá-la não guarda nada: ela continua acompanhando a janela. */
  private saveSoon(): void {
    if (!this.arranged) return
    window.clearTimeout(this.saveTimer)
    this.saveTimer = window.setTimeout(() => this.save(), SAVE_REST_MS)
  }

  private save(): void {
    window.clearTimeout(this.saveTimer)
    this.saveTimer = 0
    this.storage.setItem(STORAGE_KEY, JSON.stringify(this.arrangement))
  }

  rearrange(next: DeskModule[], what: string): void {
    this.change({ modules: next, arranged: true }, what)
  }

  /** Muda o arranjo, guarda e oferece a volta. */
  private change(next: Partial<SavedDesk>, what: string): void {
    this.past = [...this.past, this.arrangement].slice(-UNDO_STEPS)
    this.look({ ...this.arrangement, ...next })
    this.glide()
    this.fitToView()
    this.save()
    this.callBack()
    this.offerUndo(what)
  }

  /** Os módulos DESLIZAM só quando alguém os arruma: numa janela que muda de tamanho eles já nascem no lugar. */
  glide(): void {
    this.world.setAttribute('data-gliding', '')
    window.clearTimeout(this.glideTimer)
    this.glideTimer = window.setTimeout(() => this.world.removeAttribute('data-gliding'), GLIDE_MS)
  }

  private offerUndo(what: string): void {
    this.say(what, true)
  }

  private say(what: string, undoable = false): void {
    const toast = this.desk.querySelector<HTMLElement>('[data-desk-toast]')
    if (!toast) return
    const said = toast.querySelector('span')
    if (said) said.textContent = what
    toast.querySelector('button')?.toggleAttribute('hidden', !undoable)
    toast.hidden = false
    window.clearTimeout(this.undoTimer)
    this.undoTimer = window.setTimeout(() => (toast.hidden = true), UNDO_MS)
  }

  get canUndo(): boolean {
    return this.past.length > 0
  }

  undo(): void {
    const before = this.past.pop()
    if (!before) return
    this.look(before)
    this.opened = null
    this.glide()
    this.fitToView()
    this.save()
    this.callBack()
    this.camera.flyTo(before.camera)
    const toast = this.desk.querySelector<HTMLElement>('[data-desk-toast]')
    if (toast) toast.hidden = true
  }

  /** Como o aviso de desfazer chama o módulo. */
  subjectOf(id: string): string {
    return this.boxOf(id)?.dataset.moduleSubject ?? ''
  }

  /** Põe o módulo na mesa, em `at` ou no meio do que está à vista; quem já está nela só é mostrado. */
  place(id: string, at?: Point): void {
    if (this.opened === id) this.opened = null
    if (!this.find(id)) this.change(this.withModule(id, at), `${this.subjectOf(id)} foi para a mesa`)
    // SOLTO com a mão, ele fica onde caiu; na mesa como ela abre, tudo já está à vista.
    const placed = this.find(id)
    if (at && placed) this.camera.bringHeadIn(placed)
    else if (this.arranged) this.reveal(id, this.find('board'))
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

  /** Troca a mesa, as bordas e as barras pelas do preset; `adding` só soma os módulos dele, e as bordas ficam. */
  takePreset(layout: string, name: string, adding: boolean): void {
    const preset = readSaved(layout, this.docks)
    if (!preset || preset.modules.length === 0) return
    this.opened = null
    const seen = seenThrough(this.camera.at, this.camera.view)
    const middle = { x: seen.x + seen.w / 2, y: seen.y + seen.h / 2 }
    const next = adding ? { modules: withPreset(this.modules, preset.modules, middle) } : { modules: preset.modules, docks: preset.docks }
    this.change({ ...next, arranged: true }, adding ? `${name} somado à mesa` : `Mesa trocada: ${name}`)
    this.camera.flyTo(cameraOver(boundsOf(this.modules), this.camera.view))
  }

  /** Tira o módulo da mesa: ele fica no ícone dele, na borda de onde veio ou na que se escolheu. */
  dock(id: string, docks: Docks = this.docks): void {
    const wasOnDesk = this.find(id) !== undefined
    // MUDAR O SINO de borda não tira as notificações da mesa.
    const leaves = docks === this.docks || id !== 'inbox'
    if (this.opened === id) this.opened = null
    this.change({ docks, modules: leaves ? this.modules.filter((module) => module.id !== id) : this.modules }, `${this.subjectOf(id)} ${wasOnDesk && leaves ? 'saiu da mesa' : 'mudou de borda'}`)
  }

  dropOn(side: Side, id: string, event: MouseEvent): void {
    this.dock(id, dockedAt(this.docks, id, side, this.edges.indexAt(side, id, event)))
  }

  // ── as outras janelas ────────────────────────────────────────────────────────

  /** Manda o módulo para outra janela. Ele só sai da mesa quando ela abrir e disser que chegou. */
  sendAway(id: string, at?: { screenX: number; screenY: number }): void {
    if (!this.windows.send(id, at)) this.say('O navegador bloqueou a janela nova. Libere os pop-ups deste endereço.')
  }

  hasWindow(id: string): boolean {
    return this.boxOf(id)?.dataset.modulePage !== undefined
  }

  /** O módulo está em outra janela: ele não fica nos dois lugares. */
  private leaveFor(id: string): void {
    const spot = this.find(id)
    this.spots.delete(id)
    if (this.opened === id) this.opened = null
    if (!spot) {
      this.draw()
      return
    }
    this.spots.set(id, { x: spot.x, y: spot.y })
    this.change({ modules: this.modules.filter((module) => module.id !== id) }, `${this.subjectOf(id)} foi para outra janela`)
  }

  /** Quem está na mesa não está em outra janela: a dele se fecha. */
  private callBack(): void {
    for (const { id } of this.modules) this.windows.close(id)
  }

  open(id: string | null): void {
    if (id && this.windows.isAway(id)) {
      if (!this.windows.bringForward(id)) this.say(`${this.subjectOf(id)} está aberto em outra aba`)
      return
    }
    const before = this.opened
    this.opened = id === before ? null : id
    this.draw()
    if (this.opened) this.boxOf(this.opened)?.querySelector<HTMLElement>('[data-desk-do="close"]')?.focus({ preventScroll: true })
    else if (before) this.edges.item(before)?.querySelector('button')?.focus({ preventScroll: true })
  }

  /** Leva a vista até o módulo. Com `beside`, ela se afasta até caberem os dois: quem chega não tira o mapa da tela. */
  private reveal(id: string, beside?: DeskModule): void {
    const [module, box] = [this.find(id), this.boxOf(id)]
    if (!module || !box) return
    this.camera.flyTo(cameraOver(boundsOf(beside ? [module, beside] : [module]), this.camera.view))
    box.setAttribute('data-flash', '')
    window.setTimeout(() => box.removeAttribute('data-flash'), HINT_MS)
  }

  // ── os botões ────────────────────────────────────────────────────────────────

  private onClick(event: MouseEvent): void {
    const target = event.target as Element
    if (!this.wide.matches) return
    const button = target.closest<HTMLElement>('[data-desk-do]')
    const [act, id] = [button?.dataset.deskDo, button?.dataset.deskModule]
    // O ELO de quem também é página à parte abre o módulo daqui, e não a aba. O que leva um pedido na query, com a página já em
    // outra janela, vai até ela.
    if (button?.matches('a')) {
      if (id && this.windows.isAway(id) && (button as HTMLAnchorElement).search) return
      event.preventDefault()
    }
    if (act === 'in') this.camera.zoom(1.2)
    if (act === 'out') this.camera.zoom(1 / 1.2)
    if (act === 'reset') this.camera.zoomBack()
    if (act === 'all' && this.modules.length > 0) this.camera.flyTo(cameraOver(boundsOf(this.modules), this.camera.view))
    if (act === 'undo') this.undo()
    if (act === 'place' && id) this.place(id)
    if (act === 'remove' && id) this.dock(id)
    if (act === 'apart' && id) this.sendAway(id)
    if (act === 'dock' && id) {
      const to = button?.dataset.dockTo as Side
      this.dock(id, dockedAt(this.docks, id, to, this.docks[to].length))
    }
    // O SINO fica à vista com as notificações na mesa, e aí ele as mostra em vez de abrir a gaveta.
    if (act === 'open' && id) {
      if (this.find(id)) this.reveal(id)
      // O ícone abre e fecha; o elo pede o módulo à vista, e com ele já aberto não há o que fazer.
      else if (!button?.matches('a') || this.opened !== id) this.open(id)
    }
    if (act === 'close') this.open(null)
  }
}
