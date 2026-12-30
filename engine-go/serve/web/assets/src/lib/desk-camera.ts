import { boundsOf, type Camera, CELL, type DeskModule, GAP, type Point, seenThrough, zoomedAt } from '@/lib/desk-layout'

/**
 * A CÂMERA da mesa infinita (ver GLOSSARY): anda, muda o zoom, voa até um módulo e desenha o mapinha.
 *
 * Ela não sabe do arranjo: pede os módulos para o mapinha e avisa quando se mexeu.
 */
const FLY_MS = 260
/** Quanto duram na tela o nome de quem tem o gesto, o mapinha aberto e o realce do módulo achado. */
export const HINT_MS = 1200
const HEAD_HEIGHT = 40

/** Segue o ponteiro até ele soltar. */
export function followPointer(move: (event: PointerEvent) => void, end: (event: PointerEvent) => void): void {
  const stop = (event: PointerEvent) => {
    window.removeEventListener('pointermove', move)
    window.removeEventListener('pointerup', stop)
    window.removeEventListener('pointercancel', stop)
    end(event)
  }
  window.addEventListener('pointermove', move)
  window.addEventListener('pointerup', stop)
  window.addEventListener('pointercancel', stop)
}

export class DeskCamera {
  at: Camera = { x: 0, y: 0, z: 1 }
  private flight = 0
  /** Para onde a mesa está voando: recarregar no meio do voo guarda a chegada, e não o meio do caminho. */
  private destination: Camera | null = null
  private ownerTimer = 0
  private minimapTimer = 0

  constructor(
    private readonly desk: HTMLElement,
    private readonly world: HTMLElement,
    private readonly around: { modules: () => DeskModule[]; moved: () => void },
  ) {}

  get view(): { width: number; height: number } {
    return { width: this.desk.clientWidth, height: this.desk.clientHeight }
  }

  /** Onde a câmera para quando o voo acabar, que é o que vale guardar. */
  get resting(): Camera {
    return this.destination ?? this.at
  }

  /** O zoom que a cena já sabe: ela mede de novo só quando ele muda, e não a cada passo da câmera. */
  private told = 0

  draw(): void {
    const { x, y, z } = this.at
    this.world.style.transform = `translate(${Math.round(x)}px, ${Math.round(y)}px) scale(${z})`
    this.desk.style.setProperty('--desk-cell', `${CELL * z}px`)
    this.desk.style.setProperty('--desk-x', `${x + (GAP / 2) * z}px`)
    this.desk.style.setProperty('--desk-y', `${y + (GAP / 2) * z}px`)
    const percent = this.desk.querySelector('[data-desk-do="reset"]')
    if (percent) {
      percent.textContent = `${Math.round(z * 100)}%`
      percent.setAttribute('aria-label', `Zoom da mesa: ${Math.round(z * 100)}%. Voltar a 100%`)
    }
    this.drawMinimap()
    if (z === this.told) return
    this.told = z
    this.world.dispatchEvent(new CustomEvent('desk-zoomed', { bubbles: true }))
  }

  private drawMinimap(): void {
    const mini = this.desk.querySelector<SVGSVGElement>('[data-desk-mini]')
    if (!mini) return
    const seen = seenThrough(this.at, this.view)
    const shown = this.around.modules()
    const all = boundsOf([...shown, seen])
    mini.setAttribute('viewBox', `${all.x - 1} ${all.y - 1} ${all.w + 2} ${all.h + 2}`)
    mini.replaceChildren(
      ...[...shown.map((module) => ({ ...module, kind: module.id })), { ...seen, kind: 'view' }].map((area) => {
        const rect = document.createElementNS('http://www.w3.org/2000/svg', 'rect')
        for (const [name, value] of Object.entries({ x: area.x, y: area.y, width: area.w, height: area.h })) rect.setAttribute(name, String(value))
        rect.setAttribute('data-kind', area.kind)
        return rect
      }),
    )
  }

  private look(camera: Camera): void {
    this.at = camera
    this.draw()
    this.openMinimap()
    this.around.moved()
  }

  pan(dx: number, dy: number): void {
    this.land()
    this.nameOwner('desk')
    this.look({ ...this.at, x: this.at.x + dx, y: this.at.y + dy })
  }

  /** Multiplica o zoom com o meio da janela parado, que é onde está o que a pessoa escolheu olhar. */
  zoom(factor: number): void {
    this.zoomTo(this.at.z * factor)
  }

  zoomBack(): void {
    this.zoomTo(1)
  }

  private zoomTo(z: number, anchor: Point = { x: this.view.width / 2, y: this.view.height / 2 }): void {
    this.land()
    this.look(zoomedAt(this.at, z, anchor))
  }

  /** Interrompe o voo: daqui em diante quem manda é a mão. */
  private land(): void {
    this.flight++
    this.destination = null
  }

  /** Voa até a câmera nova. Quem mexe na mesa no meio do voo o interrompe. */
  flyTo(to: Camera): void {
    const flight = ++this.flight
    const from = this.at
    const began = performance.now()
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      this.look(to)
      return
    }
    this.destination = to
    const step = (now: number) => {
      if (flight !== this.flight) return
      const done = Math.min(1, Math.max(0, (now - began) / FLY_MS))
      const eased = 1 - (1 - done) ** 3
      const between = (a: number, b: number) => a + (b - a) * eased
      this.look({ x: between(from.x, to.x), y: between(from.y, to.y), z: between(from.z, to.z) })
      if (done < 1) requestAnimationFrame(step)
      else this.destination = null
    }
    requestAnimationFrame(step)
  }

  /** O mapinha fica aberto enquanto a mesa se mexe, por quem quer que seja. */
  private openMinimap(): void {
    this.desk.setAttribute('data-stirred', '')
    window.clearTimeout(this.minimapTimer)
    this.minimapTimer = window.setTimeout(() => this.desk.removeAttribute('data-stirred'), HINT_MS)
  }

  /** Diz de quem é o gesto da MÃO. O voo que a tela faz sozinha não tem dono a dizer. */
  nameOwner(owner: 'desk' | 'map'): void {
    this.hint(owner === 'desk' ? 'Mexendo na mesa' : 'Mexendo no mapa', owner)
  }

  /** Diz por um instante, no alto da mesa, o que o gesto em curso faz. */
  hint(text: string, owner: 'desk' | 'map' = 'desk'): void {
    this.desk.setAttribute('data-owner', owner)
    const hud = this.desk.querySelector('[data-desk-hud]')
    if (hud) hud.textContent = text
    window.clearTimeout(this.ownerTimer)
    this.ownerTimer = window.setTimeout(() => this.desk.removeAttribute('data-owner'), HINT_MS)
  }

  /** Anda o mínimo para a CABEÇA do módulo ficar à vista: sem ela, não dá para pegá-lo de novo. */
  bringHeadIn(module: DeskModule): void {
    const { x, y, z } = this.at
    const [left, top] = [(module.x * CELL + GAP) * z + x, (module.y * CELL + GAP) * z + y]
    const width = Math.min((module.w * CELL - GAP) * z, this.view.width - 2 * GAP)
    const shift = (start: number, size: number, room: number) => Math.max(0, GAP - start) + Math.min(0, room - GAP - (start + size))
    const [dx, dy] = [shift(left, width, this.view.width), shift(top, HEAD_HEIGHT * z, this.view.height)]
    if (dx || dy) this.flyTo({ x: x + dx, y: y + dy, z })
  }

  /** O zoom da RODA, com o ponto debaixo do ponteiro parado. */
  zoomAt(event: WheelEvent, factor: number): void {
    this.nameOwner('desk')
    this.zoomTo(this.at.z * factor, this.within(event))
  }

  private within(event: MouseEvent): Point {
    const view = this.desk.getBoundingClientRect()
    return { x: event.clientX - view.left, y: event.clientY - view.top }
  }

  /** O ponteiro em pixels da mesa infinita, que é a medida dos módulos. */
  onDesk(event: MouseEvent): Point {
    const at = this.within(event)
    return { x: (at.x - this.at.x) / this.at.z, y: (at.y - this.at.y) / this.at.z }
  }

  /** Arrastar no mapinha põe o meio da janela debaixo do dedo. */
  followMinimap(event: PointerEvent, mini: SVGSVGElement): void {
    event.preventDefault()
    // A escala do mapinha é a do começo do gesto: ela muda enquanto a mesa anda, e o ponto fugiria do dedo.
    const toCells = mini.getScreenCTM()?.inverse()
    if (!toCells) return
    const go = (now: PointerEvent) => {
      const at = new DOMPoint(now.clientX, now.clientY).matrixTransform(toCells)
      this.land()
      const cell = CELL * this.at.z
      this.look({ ...this.at, x: this.view.width / 2 - at.x * cell, y: this.view.height / 2 - at.y * cell })
    }
    go(event)
    followPointer(go, () => {})
  }
}
