/**
 * A PENEIRA da Biblioteca: esconde os itens que a busca não acha e os grupos que não são o escolhido.
 *
 * O fluxo da sessão redesenha os chãos e as imagens da conta com todos os itens à vista, e por isso cada lista é vigiada: o que
 * o redesenho mostrou de volta passa pela peneira outra vez.
 */
type Asked = { query: string; group: string }

const asked = new WeakMap<HTMLElement, Asked>()
const watchers = new WeakMap<HTMLElement, MutationObserver>()

export function siftLibrary(list: HTMLElement, query: string, group: string): void {
  asked.set(list, { query, group })
  const watcher = watchers.get(list) ?? new MutationObserver(() => sift(list))
  watchers.set(list, watcher)
  sift(list)
}

function sift(list: HTMLElement): void {
  const { query, group } = asked.get(list) ?? { query: '', group: '' }
  const watcher = watchers.get(list)
  watcher?.disconnect()
  const items = [...list.querySelectorAll<HTMLElement>('.ds-library-grid > button')]
  for (const item of items) item.hidden = !fold(item.textContent ?? '').includes(query)
  for (const section of list.querySelectorAll<HTMLElement>('[data-library-group]')) {
    const empty = !section.querySelector('.ds-library-grid > button:not([hidden])')
    section.hidden = empty || (group !== '' && group !== section.dataset.libraryGroup)
  }
  const nothing = list.querySelector<HTMLElement>('[data-library-nothing]')
  if (nothing) nothing.hidden = items.length === 0 || items.some((item) => !item.closest('[hidden]'))
  watcher?.observe(list, { childList: true, subtree: true, attributeFilter: ['hidden'] })
}

/** Marca, entre as imagens prontas, a que a peça à espera já tem. */
export function markReadyPicture(shelf: HTMLElement, chosen: string): void {
  for (const item of shelf.querySelectorAll<HTMLElement>('[data-library-piece]')) {
    const piece: { image: string } = JSON.parse(item.dataset.libraryPiece ?? '{}')
    item.setAttribute('aria-pressed', String(chosen !== '' && piece.image === chosen))
  }
}

/** O mesmo dobrar do `search.Fold`: sem acento e sem caixa. */
function fold(name: string): string {
  return name.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()
}
