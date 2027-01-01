/**
 * Os arquivos de imagem do mestre, no mapa de fundo e na Biblioteca: conferir, reduzir e entregar pronto para enviar, um por
 * vez, no evento `picture-read` do campo.
 *
 * Quem reduz é o navegador, pela mesma razão do recorte do personagem (`picture-crop.ts`): o arquivo original, com o que
 * ele leva nos metadados, não sai do aparelho, e o servidor não precisa de uma biblioteca de imagem.
 */
import { cutOut, type SolidPart, solidPart } from './doll'
import { openPicture, withinCeiling } from './picture-file'

/** O que o campo conta à cena: que uma leva começou, a frase, se ela é uma recusa, e a imagem quando está pronta. */
type PictureRead = { note: string; starts?: boolean; refused?: boolean; name?: string; picture?: string }
/** `trims` tira a margem transparente: o boneco fica em pé no pé do desenho, e não no da folha. O mapa a mantém. */
type Limits = { maxMb: number; maxSide: number; maxBytes: number; trims: boolean }


async function readPicture(file: File, limits: Limits): Promise<PictureRead> {
  const { image, problem } = await openPicture(file, limits.maxMb)
  if (!image) return { note: problem, refused: true }
  const solid = solidPart(image)
  const whole: SolidPart = { ...solid, left: 0, top: 0, width: image.naturalWidth, height: image.naturalHeight }
  const canvas = cutOut(image, limits.trims ? solid : whole, limits.maxSide)
  const picture = withinCeiling(canvas, limits.maxBytes, !solid.hasBackground)
  if (!picture) return { note: `“${file.name}” continua grande demais depois de reduzido. Envie um menor.`, refused: true }
  return { note: `Enviando “${file.name}”…`, name: file.name, picture }
}

/** Um arquivo depois do outro: cada um aberto ocupa a memória da imagem inteira. */
async function readAll(field: HTMLInputElement, files: File[]): Promise<void> {
  const tell = (read: PictureRead) => field.dispatchEvent(new CustomEvent<PictureRead>('picture-read', { detail: read }))
  const limits = { maxMb: Number(field.dataset.maxMb), maxSide: Number(field.dataset.maxSide), maxBytes: Number(field.dataset.maxBytes), trims: 'uploadTrims' in field.dataset }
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
