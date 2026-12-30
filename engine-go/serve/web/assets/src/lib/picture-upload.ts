/**
 * Os arquivos de imagem do mestre, no mapa de fundo e na Biblioteca: conferir, reduzir e entregar pronto para enviar, um por
 * vez, no evento `picture-read` do campo.
 *
 * Quem reduz é o navegador, pela mesma razão do recorte do personagem (`picture-crop.ts`): o arquivo original, com o que
 * ele leva nos metadados, não sai do aparelho, e o servidor não precisa de uma biblioteca de imagem.
 */
import { openPicture, writePicture } from './picture-file'

/** O que o campo conta à cena: que uma leva começou, a frase, se ela é uma recusa, e a imagem quando está pronta. */
type PictureRead = { note: string; starts?: boolean; refused?: boolean; name?: string; picture?: string }
type Limits = { maxMb: number; maxSide: number; maxBytes: number }

/**
 * O tamanho em que a imagem se guarda, com a proporção dele. O que já cabe fica como está.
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

async function readPicture(file: File, limits: Limits): Promise<PictureRead> {
  const { image, problem } = await openPicture(file, limits.maxMb)
  if (!image) return { note: problem, refused: true }
  const canvas = Object.assign(document.createElement('canvas'), keptSize(image.naturalWidth, image.naturalHeight, limits.maxSide))
  const pen = canvas.getContext('2d')
  if (!pen) return { note: 'Este navegador não conseguiu preparar a imagem.', refused: true }
  pen.imageSmoothingQuality = 'high'
  pen.drawImage(image, 0, 0, canvas.width, canvas.height)
  const picture = withinCeiling(canvas, limits.maxBytes)
  if (!picture) return { note: `“${file.name}” continua grande demais depois de reduzido. Envie um menor.`, refused: true }
  return { note: `Enviando “${file.name}”…`, name: file.name, picture }
}

/** Um arquivo depois do outro: cada um aberto ocupa a memória da imagem inteira. */
async function readAll(field: HTMLInputElement, files: File[]): Promise<void> {
  const tell = (read: PictureRead) => field.dispatchEvent(new CustomEvent<PictureRead>('picture-read', { detail: read }))
  const limits = { maxMb: Number(field.dataset.maxMb), maxSide: Number(field.dataset.maxSide), maxBytes: Number(field.dataset.maxBytes) }
  tell({ note: 'Preparando a imagem…', starts: true })
  for (const file of files) tell(await readPicture(file, limits))
}

/** Liga os campos `data-upload-file` e as áreas `data-upload-drop` que os contêm, por delegação: o remendo os troca. */
export function attachPictureUpload(root: Document): void {
  root.addEventListener('change', (evt) => {
    const field = evt.target as HTMLInputElement
    if (!field.matches('[data-upload-file]') || !field.files?.length) return
    const files = [...field.files]
    // Vazio, para escolher o MESMO arquivo de novo valer como escolha.
    field.value = ''
    void readAll(field, files)
  })
  const areaUnder = (evt: DragEvent) => (evt.dataTransfer?.types.includes('Files') ? (evt.target as Element).closest('[data-upload-drop]') : null)
  root.addEventListener('dragover', (evt) => {
    if (areaUnder(evt)) evt.preventDefault()
  })
  root.addEventListener('drop', (evt) => {
    const field = areaUnder(evt)?.querySelector<HTMLInputElement>('[data-upload-file]')
    if (!field || !evt.dataTransfer?.files.length) return
    evt.preventDefault()
    void readAll(field, [...evt.dataTransfer.files])
  })
}
