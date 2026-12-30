/**
 * O recorte da imagem do personagem: escolher o arquivo, arrastar, aproximar, e tirar dele um quadrado pequeno.
 *
 * O recorte é do navegador, e não do servidor, por duas razões: a foto da câmera leva nos metadados onde foi tirada, e
 * assim ela não sai do aparelho; e o servidor não precisa de uma biblioteca de imagem para guardar um quadrado.
 */

/** O lado do quadrado que se guarda: o rosto maior da tela tem 64px, e o mapa aproximado, 96. */
const KEPT_SIDE = 512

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

/** Por que o arquivo não serve, ou `null` quando serve. */
export function pictureProblem(file: { name: string; type: string; size: number }, maxMb: number): string | null {
  if (!['image/jpeg', 'image/png', 'image/webp'].includes(file.type)) {
    return `“${file.name}” não é uma imagem que sirva: envie JPG, PNG ou WebP.`
  }
  if (file.size > maxMb * 1024 * 1024) {
    const size = (file.size / 1024 / 1024).toLocaleString('pt-BR', { maximumFractionDigits: 1 })
    return `“${file.name}” tem ${size} MB, e o limite são ${maxMb} MB.`
  }
  return null
}

let source: HTMLImageElement | null = null
let framing: Framing = { x: 0.5, y: 0.5, zoom: 1 }

const part = <T extends HTMLElement>(name: string) => document.querySelector<T>(`[data-picture-${name}]`)

function drawInto(canvas: HTMLCanvasElement): void {
  const pen = canvas.getContext('2d')
  pen?.clearRect(0, 0, canvas.width, canvas.height)
  if (!pen || !source) return
  const { left, top, side } = cropOf(source.naturalWidth, source.naturalHeight, framing)
  pen.imageSmoothingQuality = 'high'
  pen.drawImage(source, left, top, side, side, 0, 0, canvas.width, canvas.height)
}

function redraw(): void {
  for (const canvas of document.querySelectorAll<HTMLCanvasElement>('[data-picture-frame], [data-picture-preview]')) {
    drawInto(canvas)
  }
  const keep = part<HTMLButtonElement>('keep')
  if (keep) keep.disabled = !source
}

function say(problem: string | null): void {
  const line = part('problem')
  if (!line) return
  line.hidden = !problem
  line.textContent = problem ?? ''
}

/** Põe no recorte a imagem de `address`; vazio o esvazia. */
export function framePicture(address: string, problemWhenBroken = 'A imagem não abriu. Escolha outro arquivo.'): void {
  source = null
  framing = { x: 0.5, y: 0.5, zoom: 1 }
  const zoom = part<HTMLInputElement>('zoom')
  if (zoom) zoom.value = '1'
  say(null)
  redraw()
  if (!address) return
  const image = new Image()
  image.onload = () => {
    source = image
    redraw()
  }
  image.onerror = () => say(problemWhenBroken)
  image.src = address
}

/**
 * O recorte como endereço de dados, para o sinal que o leva ao servidor; vazio sem imagem.
 *
 * O WebP que o navegador não sabe escrever volta como PNG, que numa foto passa fácil do teto do servidor: aí vai JPEG.
 */
export function croppedPicture(): string {
  if (!source) return ''
  const kept = document.createElement('canvas')
  kept.width = kept.height = KEPT_SIDE
  drawInto(kept)
  const webp = kept.toDataURL('image/webp', 0.85)
  return webp.startsWith('data:image/webp') ? webp : kept.toDataURL('image/jpeg', 0.85)
}

function move(dx: number, dy: number, canvas: HTMLElement): void {
  if (!source) return
  const { naturalWidth: width, naturalHeight: height } = source
  const before = cropOf(width, height, framing)
  const scale = before.side / canvas.getBoundingClientRect().width
  // O centro parte de onde o recorte ESTÁ, e não do que se pediu: passado da borda, arrastar de volta não teria folga.
  framing = {
    ...framing,
    x: (before.left + before.side / 2 - dx * scale) / width,
    y: (before.top + before.side / 2 - dy * scale) / height,
  }
  redraw()
}

const STEPS: Record<string, [number, number]> = {
  ArrowLeft: [12, 0],
  ArrowRight: [-12, 0],
  ArrowUp: [0, 12],
  ArrowDown: [0, -12],
}

/** Liga o recorte por delegação: o diálogo vem do servidor e pode não estar na página ainda. */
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
    framing = { ...framing, zoom: Number(zoom.value) }
    redraw()
  })
  root.addEventListener('change', (evt) => {
    const chooser = evt.target as HTMLInputElement
    const file = chooser.matches('[data-picture-file]') ? chooser.files?.[0] : undefined
    if (!file) return
    const problem = pictureProblem(file, Number(chooser.dataset.maxMb))
    // Vazio, para escolher o MESMO arquivo de novo valer como escolha.
    chooser.value = ''
    if (problem) return say(problem)
    framePicture(URL.createObjectURL(file), `“${file.name}” não abriu como imagem. Escolha outro arquivo.`)
  })
}
