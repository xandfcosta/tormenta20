/**
 * A CHAVE MOSTRA O QUE O SERVIDOR GUARDA quando o pedido dela termina.
 *
 * O navegador vira o interruptor no toque, e a recusa redesenha a cena com o mesmo HTML de antes. O morph compara o
 * ATRIBUTO `checked`, que não mudou, e não mexe no nó: a chave ficava onde o dedo a pôs, dizendo que a ficha tem o que
 * ela recusou. No aceite o atributo já veio novo, e voltar a ele não muda nada.
 *
 * Um ouvinte para todas, e não uma expressão em cada `data-on:change`: a esquecida voltaria a mentir. Fica de fora a
 * chave que um SINAL governa (`data-bind`, `data-effect`), porque a verdade dela não está no atributo.
 */
type FetchDetail = { type: string; el: unknown }

export function attachSwitchTruth(doc: Document): void {
  doc.addEventListener('datastar-fetch', (event) => {
    const { type, el } = (event as CustomEvent<FetchDetail>).detail
    if (type !== 'finished' || !(el instanceof HTMLInputElement) || el.type !== 'checkbox') return
    if (ownedBySignal(el)) return
    el.checked = el.defaultChecked
  })
}

function ownedBySignal(el: Element): boolean {
  return el.getAttributeNames().some((name) => name.startsWith('data-bind') || name === 'data-effect')
}
