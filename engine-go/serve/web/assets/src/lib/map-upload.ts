/**
 * O arquivo do mapa de fundo: conferir, reduzir e entregar pronto para enviar, no evento `map-read` do campo.
 *
 * Quem reduz é o navegador, pela mesma razão do recorte do personagem (`picture-crop.ts`): o arquivo original, com o que
 * ele leva nos metadados, não sai do aparelho, e o servidor não precisa de uma biblioteca de imagem.
 */
import { openPicture, writePicture } from './picture-file'

/** O que o campo conta à cena: a frase para o cartão, e a imagem quando ela está pronta. */
export type MapRead = { note: string; name?: string; picture?: string }

/**
 * O tamanho em que o mapa se guarda, com a proporção dele. O que já cabe fica como está.
 *
 *   keptSize(8192, 4096, 4096) // { width: 4096, height: 2048 }
 */
export function keptSize(width: number, height: number, maxSide: number): { width: number; height: number } {
  const scale = Math.min(1, maxSide / Math.max(width, height))
  return { width: Math.max(1, Math.round(width * scale)), height: Math.max(1, Math.round(height * scale)) }
}

/** A imagem mais fiel que cabe em `ceiling` bytes, ou vazio. Em base64, cada 3 bytes são 4 letras. */
function withinCeiling(canvas: HTMLCanvasElement, ceiling: number): string {
  for (const quality of [0.85, 0.7, 0.5]) {
    const written = writePicture(canvas, quality)
    if ((written.length * 3) / 4 <= ceiling) return written
  }
  return ''
}

async function readMap(file: File, limits: { maxMb: number; maxSide: number; maxBytes: number }): Promise<MapRead> {
  const { image, problem } = await openPicture(file, limits.maxMb)
  if (!image) return { note: problem }
  const canvas = Object.assign(document.createElement('canvas'), keptSize(image.naturalWidth, image.naturalHeight, limits.maxSide))
  const pen = canvas.getContext('2d')
  if (!pen) return { note: 'Este navegador não conseguiu preparar o mapa.' }
  pen.imageSmoothingQuality = 'high'
  pen.drawImage(image, 0, 0, canvas.width, canvas.height)
  const picture = withinCeiling(canvas, limits.maxBytes)
  if (!picture) return { note: `“${file.name}” continua grande demais depois de reduzido. Envie um mapa menor.` }
  return { note: 'Enviando o mapa…', name: file.name, picture }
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
    const { maxMb, maxSide, maxBytes } = chooser.dataset
    tell(await readMap(file, { maxMb: Number(maxMb), maxSide: Number(maxSide), maxBytes: Number(maxBytes) }))
  })
}
