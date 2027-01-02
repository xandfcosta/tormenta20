/**
 * O QUE SE ARRASTA ATÉ O MAPA: a criatura do Bestiário, que entra na fila e pousa na casa, e o item da Biblioteca, que vira
 * uma peça ali.
 *
 * O arrasto é o NATIVO do navegador, e não o do ponteiro que a mesa infinita usa: é o único que atravessa janelas, e o
 * Bestiário pode estar em outra. Quem grava é o servidor, pelos gestos que a mesa liga nos eventos `creature-dropped` e
 * `piece-dropped`.
 */
import { floorAt, screenAt } from '@/lib/board-tilt'

/** O lado que a peça ocupa vai no TIPO: durante o arrasto o navegador mostra os tipos, e só ao soltar o conteúdo. */
const CREATURE_KIND = 'application/x-t20-creature-'
/** O item da Biblioteca ocupa sempre uma casa. */
const PIECE_KIND = 'application/x-t20-piece'

/** Liga a linha do Bestiário e o item da Biblioteca ao arrasto, na mesa e na página de cada um. */
export function attachMapDrag(): void {
  document.addEventListener('dragstart', (event) => {
    const item = (event.target as Element).closest?.<HTMLElement>('[data-library-piece]')
    if (item?.dataset.libraryPiece && event.dataTransfer) {
      event.dataTransfer.clearData()
      event.dataTransfer.setData(PIECE_KIND, item.dataset.libraryPiece)
      event.dataTransfer.effectAllowed = 'copy'
      return
    }
    const row = (event.target as Element).closest?.<HTMLElement>('[data-creature]')
    if (!row?.dataset.creature || !event.dataTransfer) return
    // O ELO se arrasta como endereço, e soltá-lo na mesa abriria a página dele por cima dela.
    event.dataTransfer.clearData()
    event.dataTransfer.setData(CREATURE_KIND + (row.dataset.creatureSide ?? '1'), row.dataset.creature)
    event.dataTransfer.effectAllowed = 'copy'
  })
}

/** O lado, em casas, do que este arrasto traz para o mapa, e nulo no que este mapa não recebe. */
function sideBeingDragged(event: DragEvent, takesCreatures: boolean): number | null {
  if (bringsPiece(event)) return 1
  if (!takesCreatures) return null
  const kind = event.dataTransfer?.types.find((type) => type.startsWith(CREATURE_KIND))
  return kind ? Number(kind.slice(CREATURE_KIND.length)) : null
}

const bringsPiece = (event: DragEvent) => event.dataTransfer?.types.includes(PIECE_KIND) ?? false

/** A casa debaixo do ponteiro, e a caixa que `side` casas ocupam na tela. A janela e o zoom são os que a cena escreve no estilo. */
function squareUnder(event: DragEvent, scene: HTMLElement, side: number) {
  const written = (name: string) => Number.parseFloat(scene.style.getPropertyValue(name)) || 0
  const [square, viewX, viewY] = [written('--quadrado'), written('--vista-x'), written('--vista-y')]
  const finger = floorAt(event)
  const [x, y] = [Math.floor((finger.x + viewX) / square), Math.floor((finger.y + viewY) / square)]
  const corner = (col: number, row: number) => screenAt({ x: (x + col) * square - viewX, y: (y + row) * square - viewY })
  // Na vista inclinada a linha de baixo é a mais larga.
  const [far, near, nearRight] = [corner(0, 0), corner(0, side), corner(side, side)]
  const left = Math.min(far.left, near.left)
  return { x, y, left, top: far.top, width: Math.max(nearRight.left, corner(side, 0).left) - left, height: near.top - far.top }
}

/**
 * Recebe no mapa da mesa o que se arrasta até ele e mostra, em `mark`, as casas em que cairia. `say` diz o que o gesto faz.
 *
 * A criatura entra na FILA, e por isso só a mesa a recebe: o rascunho não tem fila.
 *
 * @example receiveOnMap(mark, { takesCreatures: true, say: (text) => camera.hint(text) })
 */
export function receiveOnMap(mark: HTMLElement, { takesCreatures, say }: { takesCreatures: boolean; say: (text: string) => void }): void {
  const clear = () => (mark.hidden = true)
  document.addEventListener('dragover', (event) => {
    const side = sideBeingDragged(event, takesCreatures)
    if (side === null) return
    const scene = (event.target as Element).closest<HTMLElement>('.board-scene')
    say(scene ? (bringsPiece(event) ? 'Solte para pôr a peça nesta casa' : 'Solte para pôr na fila e nesta casa') : 'Leve até o mapa')
    mark.hidden = scene === null
    if (!scene) return
    event.preventDefault()
    if (event.dataTransfer) event.dataTransfer.dropEffect = 'copy'
    const { left, top, width, height } = squareUnder(event, scene, side)
    Object.assign(mark.style, { left: `${left}px`, top: `${top}px`, width: `${width}px`, height: `${height}px` })
  })
  document.addEventListener('drop', (event) => {
    const side = sideBeingDragged(event, takesCreatures)
    const scene = (event.target as Element).closest<HTMLElement>('.board-scene')
    clear()
    if (side === null || !scene) return
    event.preventDefault()
    const { x, y } = squareUnder(event, scene, side)
    const drop = (name: string, detail: object) => scene.dispatchEvent(new CustomEvent(name, { bubbles: true, detail: { ...detail, square: { x, y } } }))
    if (bringsPiece(event)) drop('piece-dropped', { piece: JSON.parse(event.dataTransfer?.getData(PIECE_KIND) ?? '{}') })
    else drop('creature-dropped', { creature: event.dataTransfer?.getData(CREATURE_KIND + side) })
  })
  document.addEventListener('dragend', clear)
  document.addEventListener('dragleave', (event) => event.relatedTarget === null && clear())
}

/** Liga o mapa do rascunho, que não tem a mesa infinita em volta. */
export function attachDraftDrop(): void {
  const mark = document.querySelector<HTMLElement>('#draft [data-creature-mark]')
  if (mark) receiveOnMap(mark, { takesCreatures: false, say: () => {} })
}
