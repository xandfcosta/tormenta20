/**
 * Os recortes do diálogo da imagem do personagem — o da ficha e o da peça (`data-picture-crop`): escolher o arquivo, arrastar,
 * aproximar, e tirar dele um quadrado pequeno. Na peça sem borda vai o desenho inteiro, e quem o acha é o `doll.ts`.
 *
 * O recorte é do navegador, e não do servidor, por duas razões: a foto da câmera leva nos metadados onde foi tirada, e
 * assim ela não sai do aparelho; e o servidor não precisa de uma biblioteca de imagem para guardar um quadrado.
 */

import { cutOut, type SolidPart, solidPart, standIn } from './doll'
import { openPicture, withinCeiling, writePicture } from './picture-file'

/** O lado do quadrado que se guarda: o rosto maior da tela tem 64px, e o mapa aproximado, 96. */
const KEPT_SIDE = 512
/** O maior lado do boneco: o mesmo que a peça mostra de uma imagem do mestre. */
const DOLL_SIDE = 1024

/** O pedaço da imagem que se vê: o centro, em fração da imagem, e quanto se aproximou. */
export type Framing = { x: number; y: number; zoom: number }

/**
 * O quadrado da imagem que o enquadramento mostra, em pixels dela, sempre inteiro DENTRO da imagem.
 *
 *   cropOf(400, 200, { x: 0, y: 0.5, zoom: 1 }) // { left: 0, top: 0, side: 200 }
 */
export function cropOf(width: number, height: number, framing: Framing) {
  const side = Math.min(width, height) / framing.zoom
  const inside = (center: number, length: number) => Math.min(length - side, Math.max(0, center * length - side / 2))
  return { left: inside(framing.x, width), top: inside(framing.y, height), side }
}

const CENTERED: Framing = { x: 0.5, y: 0.5, zoom: 1 }

/** Um recorte: a imagem aberta, o que nela é desenho, e o que mudou desde que o diálogo abriu. */
type Crop = { source: HTMLImageElement | null; solid: SolidPart | null; framing: Framing; fresh: boolean; moved: boolean }

const crops = new Map<string, Crop>()

function cropNamed(name: string): Crop {
  const crop = crops.get(name) ?? { source: null, solid: null, framing: CENTERED, fresh: false, moved: false }
  crops.set(name, crop)
  return crop
}

const rootOf = (name: string) => document.querySelector<HTMLElement>(`[data-picture-crop="${name}"]`)
const nameOf = (inside: Element) => inside.closest<HTMLElement>('[data-picture-crop]')?.dataset.pictureCrop ?? ''

function drawInto(canvas: HTMLCanvasElement, { source, framing }: Crop): void {
  const pen = canvas.getContext('2d')
  pen?.clearRect(0, 0, canvas.width, canvas.height)
  if (!pen || !source) return
  const { left, top, side } = cropOf(source.naturalWidth, source.naturalHeight, framing)
  pen.imageSmoothingQuality = 'high'
  pen.drawImage(source, left, top, side, side, 0, 0, canvas.width, canvas.height)
}

function redraw(name: string): void {
  const crop = cropNamed(name)
  for (const canvas of rootOf(name)?.querySelectorAll<HTMLCanvasElement>('[data-picture-frame], [data-picture-preview]') ?? []) {
    drawInto(canvas, crop)
  }
  const keep = document.querySelector<HTMLButtonElement>(`[data-picture-keep="${name}"]`)
  if (keep) keep.disabled = !crop.source
}

function say(name: string, problem: string | null): void {
  const line = rootOf(name)?.querySelector<HTMLElement>('[data-picture-problem]')
  if (!line) return
  line.hidden = !problem
  line.textContent = problem ?? ''
}

function frame(name: string, image: HTMLImageElement | null, fresh: boolean): void {
  const root = rootOf(name)
  const standing = root?.querySelector('[data-doll-figure]')
  const solid = image && standing ? solidPart(image) : null
  crops.set(name, { source: image, solid, framing: CENTERED, fresh, moved: false })
  if (root && standing) {
    standIn(root, image && solid ? writePicture(cutOut(image, solid, DOLL_SIDE), 0.85, true) : '', solid?.hasBackground ?? false)
  }
  const zoom = root?.querySelector<HTMLInputElement>('[data-picture-zoom]')
  if (zoom) zoom.value = '1'
  say(name, null)
  redraw(name)
}

/** Põe no recorte `name` a imagem de `address`, que já está guardada; vazio o esvazia. */
export function framePicture(name: string, address: string): void {
  frame(name, null, false)
  if (!address) return
  const image = new Image()
  image.onload = () => frame(name, image, false)
  image.onerror = () => say(name, 'A imagem não abriu. Escolha outro arquivo.')
  image.src = address
}

/** O recorte como endereço de dados, para o sinal que o leva ao servidor; vazio sem imagem. */
export function croppedPicture(name: string): string {
  const crop = cropNamed(name)
  if (!crop.source) return ''
  const kept = document.createElement('canvas')
  kept.width = kept.height = KEPT_SIDE
  drawInto(kept, crop)
  return writePicture(kept, 0.85, crop.solid?.hasBackground === false)
}

/**
 * A imagem da peça a guardar: o desenho inteiro no boneco, e o recorte na peça com borda. Vazio quando a guardada serve: escrevê-la
 * de novo a cada ajuste da altura tiraria nitidez dela.
 */
export function pieceToKeep(borderless: boolean): string {
  const { source, solid, fresh, moved } = cropNamed('piece')
  if (!source || !solid || !(fresh || (moved && !borderless))) return ''
  if (!borderless) return croppedPicture('piece')
  const ceiling = Number(rootOf('piece')?.querySelector<HTMLElement>('[data-picture-file]')?.dataset.maxBytes)
  // O PNG, de quem não escreve WebP, só diminui encolhendo. Devolver vazio aqui guardaria a imagem antiga sem dizer nada.
  let written = ''
  for (let side = DOLL_SIDE; !written && side > 0; side = Math.floor(side / 2)) {
    written = withinCeiling(cutOut(source, solid, side), ceiling, !solid.hasBackground)
  }
  return written
}

function move(dx: number, dy: number, canvas: HTMLElement): void {
  const name = nameOf(canvas)
  const crop = cropNamed(name)
  if (!crop.source) return
  const { naturalWidth: width, naturalHeight: height } = crop.source
  const before = cropOf(width, height, crop.framing)
  const scale = before.side / canvas.getBoundingClientRect().width
  // O centro parte de onde o recorte ESTÁ, e não do que se pediu: passado da borda, arrastar de volta não teria folga.
  crop.framing = {
    ...crop.framing,
    x: (before.left + before.side / 2 - dx * scale) / width,
    y: (before.top + before.side / 2 - dy * scale) / height,
  }
  crop.moved = true
  redraw(name)
}

const STEPS: Record<string, [number, number]> = {
  ArrowLeft: [12, 0],
  ArrowRight: [-12, 0],
  ArrowUp: [0, 12],
  ArrowDown: [0, -12],
}

/** Liga os recortes por delegação: o diálogo vem do servidor e pode não estar na página ainda. */
export function attachPictureCrop(root: Document): void {
  const frameOf = (evt: Event) => (evt.target as Element | null)?.closest?.<HTMLElement>('[data-picture-frame]') ?? null
  root.addEventListener('pointerdown', (evt) => frameOf(evt)?.setPointerCapture(evt.pointerId))
  root.addEventListener('pointermove', (evt) => {
    const frame = frameOf(evt)
    if (frame?.hasPointerCapture(evt.pointerId)) move(evt.movementX, evt.movementY, frame)
  })
  // Na CAPTURA, para a navegação por setas da cena não levar o foco embora no meio do enquadramento.
  root.addEventListener(
    'keydown',
    (evt) => {
      const frame = frameOf(evt)
      const step = STEPS[evt.key]
      if (!frame || !step) return
      evt.preventDefault()
      evt.stopPropagation()
      move(step[0], step[1], frame)
    },
    true,
  )
  root.addEventListener('input', (evt) => {
    const zoom = evt.target as HTMLInputElement
    if (!zoom.matches('[data-picture-zoom]')) return
    const name = nameOf(zoom)
    const crop = cropNamed(name)
    crop.framing = { ...crop.framing, zoom: Number(zoom.value) }
    crop.moved = true
    redraw(name)
  })
  root.addEventListener('change', async (evt) => {
    const chooser = evt.target as HTMLInputElement
    const file = chooser.matches('[data-picture-file]') ? chooser.files?.[0] : undefined
    if (!file) return
    // Vazio, para escolher o MESMO arquivo de novo valer como escolha.
    chooser.value = ''
    const name = nameOf(chooser)
    const { image, problem } = await openPicture(file, Number(chooser.dataset.maxMb))
    // O arquivo que não serve diz por quê e deixa o recorte como estava.
    if (!image) return say(name, problem)
    frame(name, image, true)
  })
}
