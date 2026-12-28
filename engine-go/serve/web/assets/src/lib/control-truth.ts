/**
 * O CONTROLE MOSTRA O QUE O SERVIDOR GUARDA quando o pedido dele termina: a chave e o seletor que gravam ao mudar.
 *
 * O navegador muda o controle no toque, e a recusa redesenha a cena com o mesmo HTML de antes. O morph compara o
 * ATRIBUTO (`checked`, `selected`), que não mudou, e não mexe no nó: o controle ficava onde o dedo o pôs, dizendo que a
 * ficha tem o que ela recusou. No aceite o atributo já veio novo, e voltar a ele não muda nada.
 *
 * Um ouvinte para todos, e não uma expressão em cada `data-on:change`: o esquecido voltaria a mentir. Fica de fora o
 * controle que um SINAL governa (`data-bind`, `data-effect`), porque a verdade dele não está no atributo.
 */
type FetchDetail = { type: string; el: unknown }

export function attachControlTruth(doc: Document): void {
  doc.addEventListener('datastar-fetch', (event) => {
    const { type, el } = (event as CustomEvent<FetchDetail>).detail
    if (type !== 'finished' || !(el instanceof Element) || ownedBySignal(el)) return
    if (el instanceof HTMLInputElement && el.type === 'checkbox') el.checked = el.defaultChecked
    if (el instanceof HTMLSelectElement) backToTheMarkedOption(el)
  })
}

/** Sem opção marcada no HTML, o seletor fica como está: não há o que o servidor tenha dito. */
function backToTheMarkedOption(select: HTMLSelectElement): void {
  const marked = [...select.options].find((option) => option.defaultSelected)
  if (marked) select.value = marked.value
}

function ownedBySignal(el: Element): boolean {
  return el.getAttributeNames().some((name) => name.startsWith('data-bind') || name === 'data-effect')
}
