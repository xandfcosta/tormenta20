/**
 * O BONECO: a imagem recortada que fica em pé no mapa. Aqui se acha o que nela é desenho, para o pé encostar no chão, e se ela tem
 * fundo. A altura é da folha, que a lê do sinal.
 */
import { keptSize } from './picture-file'

/** O pedaço da imagem que tem desenho, em pixels dela, e se ela é um retângulo cheio. */
export type SolidPart = { left: number; top: number; width: number; height: number; hasBackground: boolean }

/** O lado em que se procura o desenho: ler os pontos da imagem inteira custaria a memória dela de novo. */
const SCAN_SIDE = 512
/** Abaixo disto o ponto é transparente: a sombra suave do recorte não segura a margem. */
const FAINT = 16
/** O canto arredondado de um retrato deixa uns pontos transparentes, e ele continua tendo fundo. */
const CUTOUT_SHARE = 0.05

/** O desenho dentro dos pontos RGBA de uma imagem, ou `null` se ela é toda transparente. */
export function solidPartOf(points: Uint8ClampedArray, width: number, height: number): SolidPart | null {
  let [left, top, right, bottom, solid] = [width, height, -1, -1, 0]
  for (let y = 0; y < height; y++) {
    for (let x = 0; x < width; x++) {
      if (points[(y * width + x) * 4 + 3] < FAINT) continue
      solid++
      left = Math.min(left, x)
      right = Math.max(right, x)
      top = Math.min(top, y)
      bottom = y
    }
  }
  if (!solid) return null
  const area = (right - left + 1) * (bottom - top + 1)
  return { left, top, width: right - left + 1, height: bottom - top + 1, hasBackground: 1 - solid / area < CUTOUT_SHARE }
}

/** O desenho da imagem, nos pixels dela. A que não tem nada desenhado volta inteira. */
export function solidPart(image: HTMLImageElement): SolidPart {
  const { naturalWidth: width, naturalHeight: height } = image
  const whole = { left: 0, top: 0, width, height, hasBackground: true }
  const scan = Object.assign(document.createElement('canvas'), keptSize(width, height, SCAN_SIDE))
  const pen = scan.getContext('2d', { willReadFrequently: true })
  if (!pen) return whole
  pen.drawImage(image, 0, 0, scan.width, scan.height)
  const found = solidPartOf(pen.getImageData(0, 0, scan.width, scan.height).data, scan.width, scan.height)
  if (!found) return whole
  const scale = width / scan.width
  const left = Math.max(0, Math.floor(found.left * scale))
  const top = Math.max(0, Math.floor(found.top * scale))
  return {
    left,
    top,
    width: Math.min(width - left, Math.ceil(found.width * scale)),
    height: Math.min(height - top, Math.ceil(found.height * scale)),
    hasBackground: found.hasBackground,
  }
}

/** Só o desenho da imagem, reduzido para caber em `maxSide`. */
export function cutOut(image: HTMLImageElement, part: SolidPart, maxSide: number): HTMLCanvasElement {
  const canvas = Object.assign(document.createElement('canvas'), keptSize(part.width, part.height, maxSide))
  const pen = canvas.getContext('2d')
  if (pen) {
    pen.imageSmoothingQuality = 'high'
    pen.drawImage(image, part.left, part.top, part.width, part.height, 0, 0, canvas.width, canvas.height)
  }
  return canvas
}

/** Põe a imagem em todo desenho do boneco dentro de `root`, e diz se ela tem fundo. Vazia, o palco fica só com a pessoa. */
export function standIn(root: ParentNode, address: string, hasBackground: boolean): void {
  for (const figure of root.querySelectorAll<HTMLImageElement>('[data-doll-figure]')) {
    figure.hidden = !address
    if (address) figure.src = address
    else figure.removeAttribute('src')
  }
  const warning = root.querySelector<HTMLElement>('[data-doll-background]')
  if (warning) warning.hidden = !address || !hasBackground
}

/** Põe no palco do diálogo `dialogId` uma imagem que já está guardada. */
export function showDoll(dialogId: string, address: string): void {
  const root = document.getElementById(dialogId)
  if (!root) return
  standIn(root, '', false)
  const image = new Image()
  image.onload = () => standIn(root, address, solidPart(image).hasBackground)
  image.src = address
}
