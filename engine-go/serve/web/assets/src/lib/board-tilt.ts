/**
 * DO PONTEIRO AO CHÃO DO MAPA, nas duas vistas.
 *
 * Tudo aqui se mede em pixels do MAPA a partir da quina da cena, sem a janela (`$viewport_x`), que quem chama soma. No 2D é
 * só a distância; na vista 2,5D é a conta inversa da inclinação, lida da matriz que a folha deu ao chão: a folha continua
 * sendo o único lugar que sabe o ângulo.
 */
type Point = { x: number; y: number }
type ScreenPoint = { clientX: number; clientY: number }

/** Longe do que se vê, o ponto da tela passa do horizonte e não tem chão. O arrasto que sai da cena para aqui. */
const HORIZON = 0.15

const theScene = () => document.querySelector('.board-scene') as HTMLElement

/** Quanto a cena está encolhida ou ampliada na tela: 1 no lugar de sempre, e outro valor com a mesa infinita fora de 100%. */
export function sceneScale(): number {
  const scene = theScene()
  return scene.getBoundingClientRect().width / scene.offsetWidth || 1
}

function measured() {
  const scene = theScene()
  const box = scene.getBoundingClientRect()
  const scale = sceneScale()
  const written = getComputedStyle(scene.querySelector('.board-floor') as Element).transform
  return {
    scene,
    scale,
    left: box.left + scene.clientLeft * scale,
    top: box.top + scene.clientTop * scale,
    // O chão gira em volta do meio da cena.
    midX: scene.clientWidth / 2,
    midY: scene.clientHeight / 2,
    tilt: written === 'none' ? null : new DOMMatrix(written),
  }
}

/**
 * Quem chama lê o x e o y em duas expressões, e medir a cena obriga o navegador a refazer o estilo: o mesmo evento se mede uma
 * vez só.
 */
function oncePerEvent<Pointed extends object>(measure: (event: Pointed) => Point): (event: Pointed) => Point {
  const known = new WeakMap<Pointed, Point>()
  return (event) => {
    const point = known.get(event) ?? measure(event)
    known.set(event, point)
    return point
  }
}

/** @example floorAt(evt).x + $viewport_x // o ponto do mapa debaixo do dedo */
export const floorAt = oncePerEvent(({ clientX, clientY }: ScreenPoint): Point => {
  const { scale, left, top, midX, midY, tilt } = measured()
  const [x, y] = [(clientX - left) / scale, (clientY - top) / scale]
  if (!tilt) return { x, y }
  const down = y - midY
  const floorY = down / Math.max(HORIZON, tilt.m22 - tilt.m24 * down)
  return { x: midX + (x - midX) * (1 + tilt.m24 * floorY), y: midY + floorY }
})

/** O caminho de volta: onde na tela está um ponto do chão. */
export function screenAt({ x, y }: Point): { left: number; top: number } {
  const { scale, left, top, midX, midY, tilt } = measured()
  if (!tilt) return { left: left + x * scale, top: top + y * scale }
  const depth = 1 + tilt.m24 * (y - midY)
  return { left: left + (midX + (x - midX) / depth) * scale, top: top + (midY + ((y - midY) * tilt.m22) / depth) * scale }
}

/** De onde o dedo saiu, e o meio da casa da peça na tela. */
let held = { from: { clientX: 0, clientY: 0 }, foot: { clientX: 0, clientY: 0 } }

/** Começa o arrasto de uma peça. */
export function takesToken(event: PointerEvent): void {
  const base = (event.currentTarget as Element).getBoundingClientRect()
  held = {
    from: { clientX: event.clientX, clientY: event.clientY },
    foot: { clientX: base.left + base.width / 2, clientY: base.top + base.height / 2 },
  }
}

/**
 * Quanto a peça andou no chão. Conta do PÉ dela, e não do dedo: quem pega o papel pela cabeça tem debaixo do dedo um chão mais
 * longe, e a peça correria na frente.
 */
export const draggedBy = oncePerEvent((event: PointerEvent): Point => {
  const start = floorAt(held.foot)
  const now = floorAt({
    clientX: held.foot.clientX + event.clientX - held.from.clientX,
    clientY: held.foot.clientY + event.clientY - held.from.clientY,
  })
  return { x: now.x - start.x, y: now.y - start.y }
})

/** Quanto a vista tem de andar para o que recebeu o foco aparecer inteiro; zero no que já aparece. */
export function outOfView(event: FocusEvent): Point {
  const { scene, scale, tilt } = measured()
  const target = event.target as HTMLElement
  if (tilt) return outOfTiltedView(scene, target)
  const [view, box] = [scene.getBoundingClientRect(), target.getBoundingClientRect()]
  if (!box.width) return { x: 0, y: 0 }
  return {
    x: overflow(box.left, box.right, view.left, view.right) / scale,
    y: overflow(box.top, box.bottom, view.top, view.bottom) / scale,
  }
}

const overflow = (from: number, to: number, start: number, end: number) => Math.max(0, to - end) - Math.max(0, start - from)

/**
 * Na vista inclinada a conta é do chão, e não da tela: o que ficou atrás de quem olha não tem lugar na tela. Perto de quem olha
 * o chão visível é mais estreito que a cena, e é o canto de baixo dela que dá a margem dos lados.
 */
function outOfTiltedView(scene: HTMLElement, target: HTMLElement): Point {
  const piece = target.closest<HTMLElement>('.board-token, .board-marker')
  if (!piece) return { x: 0, y: 0 }
  const read = (name: string) => Number.parseFloat(getComputedStyle(piece).getPropertyValue(name)) || 0
  const square = read('--quadrado')
  const [left, top, side] = [read('--col') * square - read('--vista-x'), read('--lin') * square - read('--vista-y'), read('--pegada') * square]
  const box = scene.getBoundingClientRect()
  const edge = floorAt({ clientX: box.left, clientY: box.bottom }).x
  return { x: overflow(left, left + side, edge, scene.clientWidth - edge), y: overflow(top, top + side, 0, scene.clientHeight) }
}
