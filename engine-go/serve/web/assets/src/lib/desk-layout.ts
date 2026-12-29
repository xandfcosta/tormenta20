/**
 * A CONTA da mesa infinita (ver GLOSSARY): onde cada módulo cabe, em CÉLULAS, sem tocar em DOM nenhum.
 *
 * Quem é solto em cima de outro procura a vaga mais perto e não desmancha o que os outros arrumaram; quem CRESCE
 * empurra o vizinho, porque aí quem pediu o espaço foi a pessoa.
 */
export type DeskModule = { id: string; x: number; y: number; w: number; h: number }
export type Point = { x: number; y: number }
export type Camera = { x: number; y: number; z: number }
export const SIDES = ['left', 'top', 'bottom', 'right'] as const
export type Side = (typeof SIDES)[number]
/** Em que borda ou barra está o ícone de CADA módulo, inclusive o de quem está na mesa: é para lá que ele volta. */
export type Docks = Record<Side, string[]>
/** `arranged` é falso enquanto ninguém arrumou a mesa: ela acompanha a janela, e os lugares guardados não valem. */
export type SavedDesk = { modules: DeskModule[]; camera: Camera; docks: Docks; arranged: boolean }
type Area = { x: number; y: number; w: number; h: number }

/** O lado da célula e o vão entre dois módulos, em pixels da mesa. */
export const CELL = 44
export const GAP = 8
const SMALLEST = { w: 5, h: 4 }
/** As células da Fila ao abrir: a largura que ela tinha quando era coluna. */
const QUEUE_CELLS = 8
const SEARCH_RADIUS = 60
const ZOOM = { min: 0.25, max: 1.5 }

function overlaps(a: Area, b: Area): boolean {
  return a.x < b.x + b.w && b.x < a.x + a.w && a.y < b.y + b.h && b.y < a.y + a.h
}

/** A vaga mais perto de onde `wanted` foi solto, em anéis cada vez maiores. */
export function nearestFree(wanted: DeskModule, others: DeskModule[]): { x: number; y: number } {
  const free = (x: number, y: number) => !others.some((other) => overlaps({ ...wanted, x, y }, other))
  if (free(wanted.x, wanted.y)) return { x: wanted.x, y: wanted.y }
  for (let radius = 1; radius < SEARCH_RADIUS; radius++) {
    const ring = ringAround(wanted, radius).filter((spot) => free(spot.x, spot.y))
    if (ring.length > 0) {
      const { x, y } = ring.reduce((best, spot) => (spot.far < best.far ? spot : best))
      return { x, y }
    }
  }
  return { x: wanted.x, y: Math.max(...others.map((other) => other.y + other.h)) }
}

function ringAround(from: Area, radius: number): { x: number; y: number; far: number }[] {
  const spots = []
  for (let dx = -radius; dx <= radius; dx++) {
    for (let dy = -radius; dy <= radius; dy++) {
      if (Math.max(Math.abs(dx), Math.abs(dy)) === radius) spots.push({ x: from.x + dx, y: from.y + dy, far: Math.hypot(dx, dy) })
    }
  }
  return spots
}

/** O tamanho novo de um módulo, com quem estava no caminho empurrado para a direita ou para baixo. */
export function resized(modules: DeskModule[], id: string, size: { w: number; h: number }): DeskModule[] {
  const next = modules.map((module) => ({ ...module }))
  const grown = next.find((module) => module.id === id)
  if (!grown) return next
  const was = { ...grown }
  grown.w = Math.max(SMALLEST.w, size.w)
  grown.h = Math.max(SMALLEST.h, size.h)
  pushAside(next, grown, was, grown)
  return next
}

/** Cada módulo só anda para longe de quem cresceu, então a corrente sempre termina. */
function pushAside(modules: DeskModule[], pusher: DeskModule, pusherWas: Area, grown: DeskModule): void {
  for (const other of modules) {
    if (other === pusher || other === grown || !overlaps(pusher, other)) continue
    const was = { ...other }
    if (pusherWas.x + pusherWas.w <= other.x) other.x = pusher.x + pusher.w
    else other.y = pusher.y + pusher.h
    pushAside(modules, other, was, grown)
  }
}

export function boundsOf(areas: Area[]): Area {
  const x = Math.min(...areas.map((area) => area.x))
  const y = Math.min(...areas.map((area) => area.y))
  return { x, y, w: Math.max(...areas.map((area) => area.x + area.w)) - x, h: Math.max(...areas.map((area) => area.y + area.h)) - y }
}

/** A mesa de quem nunca a arrumou: a Fila à esquerda e o Tabuleiro no resto, sem sobra. Quem saiu dela deixa o lugar. */
export function firstLayout(view: { width: number; height: number }, onDesk: string[]): DeskModule[] {
  const cells = (pixels: number) => (pixels - GAP) / CELL
  const h = Math.max(SMALLEST.h, cells(view.height))
  const boardFrom = onDesk.includes('queue') ? QUEUE_CELLS : 0
  const opening = [
    { id: 'queue', x: 0, y: 0, w: QUEUE_CELLS, h },
    { id: 'board', x: boardFrom, y: 0, w: Math.max(SMALLEST.w, cells(view.width) - boardFrom), h },
  ]
  return opening.filter((module) => onDesk.includes(module.id))
}

/** As bordas e barras com o ícone `id` em `side`, antes do que está em `index`. */
export function dockedAt(docks: Docks, id: string, side: Side, index: number): Docks {
  const without = (each: Side) => docks[each].filter((other) => other !== id)
  return { left: without('left'), top: without('top'), bottom: without('bottom'), right: without('right'), [side]: without(side).toSpliced(index, 0, id) }
}

/** A câmera que mostra `area` inteira no meio da janela, sem ampliar além de 100%. */
export function cameraOver(area: Area, view: { width: number; height: number }): Camera {
  const [width, height] = [area.w * CELL + GAP, area.h * CELL + GAP]
  const z = clampZoom(Math.min(1, view.width / width, view.height / height))
  return { z, x: (view.width - width * z) / 2 - area.x * CELL * z, y: (view.height - height * z) / 2 - area.y * CELL * z }
}

/** Muda o zoom com o ponto `anchor` da janela parado no lugar. */
export function zoomedAt(camera: Camera, z: number, anchor: { x: number; y: number }): Camera {
  const next = clampZoom(z)
  const ratio = next / camera.z
  return { z: next, x: anchor.x - (anchor.x - camera.x) * ratio, y: anchor.y - (anchor.y - camera.y) * ratio }
}

function clampZoom(z: number): number {
  return Math.max(ZOOM.min, Math.min(ZOOM.max, z))
}

/** O pedaço da mesa que a janela mostra, em células. */
export function seenThrough(camera: Camera, view: { width: number; height: number }): Area {
  const cell = CELL * camera.z
  return { x: -camera.x / cell, y: -camera.y / cell, w: view.width / cell, h: view.height / cell }
}

/** Pela seta, quem encontra um vizinho PULA por cima dele: a vaga mais perto o devolveria ao mesmo lugar. */
export function jumpOver(modules: DeskModule[], moved: DeskModule, step: Point): DeskModule[] {
  const others = modules.filter((other) => other.id !== moved.id)
  const landed = { ...moved }
  while (others.some((other) => overlaps(landed, other))) {
    landed.x += step.x
    landed.y += step.y
  }
  return modules.map((module) => (module.id === moved.id ? landed : module))
}

/** O preset somado: os módulos dele chegam juntos, na vaga mais perto de `middle`, e os que já estavam ficam. */
export function withPreset(current: DeskModule[], preset: DeskModule[], middle: Point): DeskModule[] {
  const staying = current.filter((module) => !preset.some((arriving) => arriving.id === module.id))
  const block = boundsOf(preset)
  const spot = nearestFree({ id: '', w: block.w, h: block.h, x: Math.round(middle.x - block.w / 2), y: Math.round(middle.y - block.h / 2) }, staying)
  return [...staying, ...preset.map((module) => ({ ...module, x: module.x + spot.x - block.x, y: module.y + spot.y - block.y }))]
}

/**
 * O arranjo guardado, ou `null` quando não há um que sirva. Um módulo que saiu do app sai do arranjo, e um que entrou
 * depois ganha o ícone onde o servidor o põe: nada guardado esconde um módulo. O de um preset não traz a vista.
 */
export function readSaved(raw: string | null, opening: Docks): SavedDesk | null {
  try {
    const saved = JSON.parse(raw ?? 'null') as (Pick<SavedDesk, 'modules'> & Partial<SavedDesk>) | null
    if (!saved) return null
    const camera = saved.camera ?? { x: 0, y: 0, z: 1 }
    const known = SIDES.flatMap((side) => opening[side])
    const modules = saved.modules.filter((module) => known.includes(module.id))
    const numbers = modules.flatMap((m) => [m.x, m.y, m.w, m.h]).concat(camera.x, camera.y, camera.z)
    if (!numbers.every(Number.isFinite) || camera.z <= 0) return null
    let docks = opening
    for (const side of SIDES) for (const id of saved.docks?.[side] ?? []) if (known.includes(id)) docks = dockedAt(docks, id, side, known.length)
    return { modules, camera, docks, arranged: saved.arranged ?? true }
  } catch {
    return null
  }
}
