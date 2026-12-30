/**
 * O arquivo do mapa de fundo: conferir, reduzir e entregar pronto para enviar, no evento `map-read` do campo.
 *
 * Quem reduz é o navegador, pela mesma razão do recorte do personagem (`picture-crop.ts`): o arquivo original, com o que
 * ele leva nos metadados, não sai do aparelho, e o servidor não precisa de uma biblioteca de imagem.
 */
import { pictureProblem } from './picture-crop'

/** O maior lado que se guarda: 42 casas no zoom máximo, e o maior quadrado que o canvas do iPhone desenha. */
const KEPT_SIDE = 4096

/** O que o campo conta à cena: a frase para o cartão, e a imagem quando ela está pronta. */
export type MapRead = { note: string; name?: string; picture?: string }

/**
 * O tamanho em que o mapa se guarda, com a proporção dele. O que já cabe fica como está.
 *
 *   keptSize(8192, 4096) // { width: 4096, height: 2048 }
 */
export function keptSize(width: number, height: number): { width: number; height: number } {
  const scale = Math.min(1, KEPT_SIDE / Math.max(width, height))
  return { width: Math.max(1, Math.round(width * scale)), height: Math.max(1, Math.round(height * scale)) }
}

const encoded = (canvas: HTMLCanvasElement, type: string, quality: number) =>
  new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, type, quality))

/** A imagem mais fiel que cabe em `ceiling` bytes, ou `null`. O navegador que não escreve WebP devolve PNG, e aí vai JPEG. */
async function withinCeiling(canvas: HTMLCanvasElement, ceiling: number): Promise<Blob | null> {
  for (const quality of [0.85, 0.7, 0.5]) {
    let kept = await encoded(canvas, 'image/webp', quality)
    if (kept?.type !== 'image/webp') kept = await encoded(canvas, 'image/jpeg', quality)
    if (kept && kept.size <= ceiling) return kept
  }
  return null
}

const dataUrlOf = (blob: Blob) =>
  new Promise<string>((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result))
    reader.onerror = () => reject(reader.error)
    reader.readAsDataURL(blob)
  })

async function readMap(file: File, maxMb: number, ceiling: number): Promise<MapRead> {
  const problem = pictureProblem(file, maxMb)
  if (problem) return { note: problem }
  const address = URL.createObjectURL(file)
  try {
    const image = new Image()
    image.src = address
    await image.decode()
    const canvas = Object.assign(document.createElement('canvas'), keptSize(image.naturalWidth, image.naturalHeight))
    const pen = canvas.getContext('2d')
    if (!pen) return { note: 'Este navegador não conseguiu preparar o mapa.' }
    pen.imageSmoothingQuality = 'high'
    pen.drawImage(image, 0, 0, canvas.width, canvas.height)
    const kept = await withinCeiling(canvas, ceiling)
    if (!kept) return { note: `“${file.name}” continua grande demais depois de reduzido. Envie um mapa menor.` }
    return { note: 'Enviando o mapa…', name: file.name, picture: await dataUrlOf(kept) }
  } catch {
    return { note: `“${file.name}” não abriu como imagem. Escolha outro arquivo.` }
  } finally {
    URL.revokeObjectURL(address)
  }
}

/** Liga o campo do mapa por delegação: o cartão vem do servidor, e o remendo o troca. */
export function attachMapUpload(root: Document): void {
  root.addEventListener('change', async (evt) => {
    const chooser = evt.target as HTMLInputElement
    const file = chooser.matches('[data-map-file]') ? chooser.files?.[0] : undefined
    if (!file) return
    // Vazio, para escolher o MESMO arquivo de novo valer como escolha.
    chooser.value = ''
    const tell = (read: MapRead) => chooser.dispatchEvent(new CustomEvent<MapRead>('map-read', { detail: read }))
    tell({ note: 'Preparando o mapa…' })
    tell(await readMap(file, Number(chooser.dataset.maxMb), Number(chooser.dataset.maxBytes)))
  })
}
