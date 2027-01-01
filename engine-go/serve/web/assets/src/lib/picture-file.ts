/**
 * O arquivo de imagem que alguém escolhe: conferir, abrir e escrever do jeito que o servidor aceita. Quem o usa é o recorte
 * do personagem (`picture-crop.ts`), o boneco (`doll.ts`) e o envio do mapa de fundo e da Biblioteca (`picture-upload.ts`).
 */

/** Por que o arquivo não serve, ou `null` quando serve. */
function pictureProblem(file: { name: string; type: string; size: number }, maxMb: number): string | null {
  if (!file.type.startsWith('image/')) {
    return `“${file.name}” não é uma imagem.`
  }
  if (file.size > maxMb * 1024 * 1024) {
    const size = (file.size / 1024 / 1024).toLocaleString('pt-BR', { maximumFractionDigits: 1 })
    return `“${file.name}” tem ${size} MB, e o limite são ${maxMb} MB.`
  }
  return null
}

/** O arquivo aberto como imagem, ou a frase que diz por que não. */
export type OpenedPicture = { image: HTMLImageElement; problem: null } | { image: null; problem: string }

/** Confere o arquivo e o abre. Serve todo formato que este navegador abre: o que se guarda é sempre WebP. */
export async function openPicture(file: File, maxMb: number): Promise<OpenedPicture> {
  const problem = pictureProblem(file, maxMb)
  if (problem) return { image: null, problem }
  const image = new Image()
  image.src = URL.createObjectURL(file)
  try {
    await image.decode()
    // O SVG sem tamanho próprio abre com zero de largura, e não há o que desenhar.
    if (!image.naturalWidth) throw new Error('imagem sem tamanho')
    return { image, problem: null }
  } catch {
    return { image: null, problem: `“${file.name}” não abriu como imagem. Escolha outro arquivo.` }
  } finally {
    URL.revokeObjectURL(image.src)
  }
}

/**
 * O tamanho em que a imagem se guarda, com a proporção dele. O que já cabe fica como está.
 *
 *   keptSize(8192, 4096, 4096) // { width: 4096, height: 2048 }
 */
export function keptSize(width: number, height: number, maxSide: number): { width: number; height: number } {
  const scale = Math.min(1, maxSide / Math.max(width, height))
  return { width: Math.max(1, Math.round(width * scale)), height: Math.max(1, Math.round(height * scale)) }
}

/**
 * O desenho como endereço de dados, em WebP.
 *
 * O WebP que o navegador não sabe escrever volta como PNG, que numa foto passa fácil do teto do servidor: aí vai JPEG, e o servidor
 * o converte. O recorte (`cutout`) fica no PNG: o JPEG pintaria de preto o que nele é transparente.
 */
export function writePicture(canvas: HTMLCanvasElement, quality: number, cutout: boolean): string {
  const written = canvas.toDataURL('image/webp', quality)
  return cutout || written.startsWith('data:image/webp') ? written : canvas.toDataURL('image/jpeg', quality)
}

/** A imagem mais fiel que cabe em `ceiling` bytes, ou vazio. Em base64, cada 3 bytes são 4 letras. */
export function withinCeiling(canvas: HTMLCanvasElement, ceiling: number, cutout: boolean): string {
  for (const quality of [0.85, 0.7, 0.5]) {
    const written = writePicture(canvas, quality, cutout)
    if ((written.length * 3) / 4 <= ceiling) return written
  }
  return ''
}
