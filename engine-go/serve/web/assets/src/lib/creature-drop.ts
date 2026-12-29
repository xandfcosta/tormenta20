/**
 * A CRIATURA ARRASTADA do Bestiário até o mapa: solta numa casa, ela entra na fila e pousa ali.
 *
 * O arrasto é o NATIVO do navegador, e não o do ponteiro que a mesa infinita usa: é o único que atravessa janelas, e o
 * Bestiário pode estar em outra. Quem grava é o servidor, pelo gesto que a mesa liga no evento `creature-dropped`.
 */

/** O lado que a peça ocupa vai no TIPO: durante o arrasto o navegador mostra os tipos, e só ao soltar o conteúdo. */
const CREATURE_KIND = 'application/x-t20-creature-'

/** Liga a linha do Bestiário ao arrasto, na mesa e na página dele. */
export function attachCreatureDrag(): void {
  document.addEventListener('dragstart', (event) => {
    const row = (event.target as Element).closest?.<HTMLElement>('[data-creature]')
    if (!row?.dataset.creature || !event.dataTransfer) return
    // O ELO se arrasta como endereço, e soltá-lo na mesa abriria a página dele por cima dela.
    event.dataTransfer.clearData()
    event.dataTransfer.setData(CREATURE_KIND + (row.dataset.creatureSide ?? '1'), row.dataset.creature)
    event.dataTransfer.effectAllowed = 'copy'
  })
}

/** O lado, em casas, da criatura que este arrasto traz. */
function sideBeingDragged(event: DragEvent): number | null {
  const kind = event.dataTransfer?.types.find((type) => type.startsWith(CREATURE_KIND))
  return kind ? Number(kind.slice(CREATURE_KIND.length)) : null
}

/** A casa debaixo do ponteiro, e onde ela está na tela. A janela e o zoom do mapa são os que a cena escreve no estilo. */
function squareUnder(event: DragEvent, scene: HTMLElement) {
  const box = scene.getBoundingClientRect()
  const scale = box.width / scene.offsetWidth || 1
  const written = (name: string) => Number.parseFloat(scene.style.getPropertyValue(name)) || 0
  const [square, viewX, viewY] = [written('--quadrado'), written('--vista-x'), written('--vista-y')]
  const x = Math.floor(((event.clientX - box.left) / scale + viewX) / square)
  const y = Math.floor(((event.clientY - box.top) / scale + viewY) / square)
  return { x, y, left: box.left + (x * square - viewX) * scale, top: box.top + (y * square - viewY) * scale, size: square * scale }
}

/**
 * Recebe a criatura no mapa da mesa e mostra, em `mark`, as casas em que ela cairia. `say` diz o que o gesto faz.
 *
 * @example receiveCreatures(mark, (text) => camera.hint(text))
 */
export function receiveCreatures(mark: HTMLElement, say: (text: string) => void): void {
  const clear = () => (mark.hidden = true)
  document.addEventListener('dragover', (event) => {
    const side = sideBeingDragged(event)
    if (side === null) return
    const scene = (event.target as Element).closest<HTMLElement>('.board-scene')
    say(scene ? 'Solte para pôr na fila e nesta casa' : 'Leve até o mapa')
    mark.hidden = scene === null
    if (!scene) return
    event.preventDefault()
    if (event.dataTransfer) event.dataTransfer.dropEffect = 'copy'
    const { left, top, size } = squareUnder(event, scene)
    Object.assign(mark.style, { left: `${left}px`, top: `${top}px`, width: `${size * side}px`, height: `${size * side}px` })
  })
  document.addEventListener('drop', (event) => {
    const side = sideBeingDragged(event)
    const scene = (event.target as Element).closest<HTMLElement>('.board-scene')
    clear()
    if (side === null || !scene) return
    event.preventDefault()
    const { x, y } = squareUnder(event, scene)
    const creature = event.dataTransfer?.getData(CREATURE_KIND + side)
    scene.dispatchEvent(new CustomEvent('creature-dropped', { bubbles: true, detail: { creature, square: { x, y } } }))
  })
  document.addEventListener('dragend', clear)
  document.addEventListener('dragleave', (event) => event.relatedTarget === null && clear())
}
