/**
 * O arquivo de imagem que alguém escolhe: conferir, abrir e escrever do jeito que o servidor aceita. Quem o usa é o recorte
 * do personagem (`picture-crop.ts`) e o envio do mapa de fundo e da Biblioteca (`picture-upload.ts`).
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
 * O desenho como endereço de dados, em WebP.
 *
 * O WebP que o navegador não sabe escrever volta como PNG, que numa foto passa fácil do teto do servidor: aí vai JPEG, e o servidor o converte.
 */
export function writePicture(canvas: HTMLCanvasElement, quality: number): string {
  const webp = canvas.toDataURL('image/webp', quality)
  return webp.startsWith('data:image/webp') ? webp : canvas.toDataURL('image/jpeg', quality)
}
