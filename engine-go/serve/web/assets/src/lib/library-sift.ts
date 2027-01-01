/**
 * A PENEIRA da Biblioteca: esconde os itens que a busca não acha e os grupos que não são o escolhido, e marca a imagem que a
 * peça à espera já tem. Tudo sai do HTML, e por isso vale de novo a cada mudança de sinal.
 */
export function siftLibrary(shelf: HTMLElement, query: string, group: string, chosen: string): void {
  let found = false
  for (const section of shelf.querySelectorAll<HTMLElement>('[data-library-group]')) {
    let any = false
    for (const item of section.querySelectorAll<HTMLElement>('[data-library-piece]')) {
      const piece: { name: string; image: string } = JSON.parse(item.dataset.libraryPiece ?? '{}')
      item.hidden = !fold(piece.name).includes(query)
      item.setAttribute('aria-pressed', String(chosen !== '' && piece.image === chosen))
      any ||= !item.hidden
    }
    section.hidden = !any || (group !== '' && group !== section.dataset.libraryGroup)
    found ||= !section.hidden
  }
  const nothing = shelf.querySelector<HTMLElement>('[data-library-nothing]')
  if (nothing) nothing.hidden = found
}

/** O mesmo dobrar do `search.Fold`: sem acento e sem caixa. */
function fold(name: string): string {
  return name.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()
}
