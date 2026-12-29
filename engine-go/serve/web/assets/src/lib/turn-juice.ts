/**
 * AS DUAS ANIMAÇÕES DA FILA — a piscada do vital e o pulso de quem entra na vez.
 *
 * Elas vieram do `features/session-tracker/turn-juice.ts` da SPA na ALE-272
 * (fatia 10c), quando o piloto passou a ter as próprias fontes. O que ficou
 * para trás foi o `createTurnJuice`, que ligava as duas a uma lista REATIVA do
 * Solid: a fila do piloto é remendada pelo servidor, e quem chama estas duas
 * aqui é o `table.ts` lendo o DOM.
 *
 * As duas animações que EXPLICAM o que chegou pelo socket (ALE-174).
 *
 * O problema que elas resolvem não é falta de polimento — a auditoria mediu 60
 * fps cravado em todas as cenas. É que numa lista de nove combatentes um
 * número troca sozinho e ninguém viu QUEM sangrou, nem para onde o holofote
 * andou.
 *
 * **Por que WAAPI e não animação CSS de mount.** Medido nesta lista: o estado
 * do socket chega como objeto novo a cada sync e o `For` reconcilia por
 * REFERÊNCIA, então as linhas remontam inteiras — carimbei os seis botões de
 * uma lista e ZERO sobreviveram a um único sync. Uma animação de entrada
 * replayaria em TODAS as linhas a cada ponto de vida que muda em qualquer uma
 * delas, que é o mecanismo da ALE-97. Disparar por DIFERENÇA de valor é imune
 * a isso, porque quem decide não é o nascimento do nó.
 *
 * **O gate de movimento reduzido não vem de graça.** A regra global do
 * `index.css` mata animação DECLARATIVA; `el.animate` passa por baixo dela.
 * Quem chama tem de perguntar ao `createPrefersReducedMotion` primeiro — é por
 * isso que estas funções não consultam a media query sozinhas: elas rodam
 * dentro de um efeito que já tem o acessor à mão, e uma consulta escondida
 * aqui dentro seria uma dependência reativa invisível.
 *
 * Nenhuma delas pede `will-change`: são disparos únicos, o compositor promove
 * sozinho, e `will-change` permanente em nove linhas só queimaria memória de
 * camada.
 */

/**
 * Ambiente sem WAAPI (o jsdom da suíte) responde nada em vez de explodir.
 *
 * EXPORTADA desde a ALE-174: o `token-move` faz a mesma pergunta antes de
 * animar, e uma segunda cópia da checagem divergiria no dia em que o alvo
 * pudesse ser outra coisa que não um `Element`.
 */
export function podeAnimar(target: Element | null | undefined): target is Element {
  return !!target && typeof (target as HTMLElement).animate === 'function'
}

/**
 * Pisca a linha que acabou de tomar dano ou cura.
 *
 * A cor diz o SINAL: vermelho de crítico para quem perdeu, dourado de vida
 * cheia para quem ganhou. Pinta por cima com um véu próprio em vez de mexer no
 * fundo da linha, porque `opacity` mora no compositor e `background-color`
 * não — e porque a linha da vez já tem fundo dourado, que um flash dourado
 * apagaria.
 *
 * O véu nasce e morre com a animação: guardá-lo no DOM significaria nove nós
 * permanentes esperando um evento raro.
 *
 * # O véu mora FORA da linha, e o quadro de espera não basta (ALE-322)
 *
 * Ele era filho da `<li>`, pendurado um quadro depois do remendo para escapar do
 * morph. Esse quadro ganha do morph do PRÓPRIO gesto e de mais nada: o
 * reconciliador remove todo filho que não veio no HTML do servidor — e o véu
 * nunca vem —, então **o remendo SEGUINTE o apaga**, seja de que gesto for.
 * O `data-ignore-morph` do bundle não socorre: ele exige o atributo nos DOIS
 * lados, e o lado do servidor nunca o tem.
 *
 * MEDIDO, com a versão antiga: um gesto isolado deixava o véu viver 361ms (quase
 * os 380 pedidos), e **dois gestos a 60ms de distância matavam o primeiro véu em
 * 17ms** — invisível. Quem sangra duas vezes seguidas não vê a primeira piscada.
 *
 * `position:fixed` sobre o retângulo da linha, filho do `<body>`: o remendo tem
 * seletor, e nada que o servidor mande alcança um irmão do `<body>`. Medido
 * depois: 50 de 50 piscadas completam, inclusive em rajada. A linha não anda
 * durante 380ms — e se andar, o véu fica onde estava, que é o mesmo preço que o
 * `pulsarVez` já paga por animar transformação.
 *
 * **O que isto NÃO afirma:** que era a causa do intermitente da ALE-322. Aquele
 * nunca foi reproduzido, e o cenário que este conserto apaga — dois gestos em
 * rajada — não é o que o guarda de lá faz. O conserto se justifica pelo defeito
 * que ELE tem medição: a piscada que não acontece para quem apanha duas vezes.
 *
 * @example piscarVital(linha, { curou: false })
 */
export function piscarVital(target: Element | null | undefined, options: { curou: boolean }): void {
  if (!podeAnimar(target)) return
  const box = target.getBoundingClientRect()
  if (box.width === 0 || box.height === 0) return
  // A COR sai da linha: as tintas valem dentro da cena, e o véu mora no `<body>`, onde o `var()` delas é transparente.
  const inScene = getComputedStyle(target)
  const veil = document.createElement('div')
  veil.setAttribute('aria-hidden', 'true')
  // O DATA-ATRIBUTO é o que o guarda procura. Sem ele o teste teria de casar
  // forma de DOM (`li > div[aria-hidden]`), que ninguém prometeu — e que deixou
  // de ser verdade no instante em que o véu saiu de dentro da linha.
  veil.setAttribute('data-vital-blink', options.curou ? 'curou' : 'feriu')
  veil.style.cssText = [
    'position:fixed',
    `top:${box.top}px`,
    `left:${box.left}px`,
    `width:${box.width}px`,
    `height:${box.height}px`,
    `border-radius:${inScene.borderRadius}`,
    'pointer-events:none',
    'z-index:40',
    `background:${inScene.getPropertyValue(options.curou ? '--ds-map-green' : '--ds-map-danger')}`,
  ].join(';')
  document.body.appendChild(veil)

  const animation = veil.animate([{ opacity: 0.45 }, { opacity: 0 }], {
    duration: 380,
    easing: 'ease-out',
  })
  animation.finished.then(() => veil.remove()).catch(() => veil.remove())
}

/**
 * Pulso único na linha que ENTRA na vez.
 *
 * Escala e brilho, 250ms, uma vez só: o anel dourado sozinho teleporta de uma
 * linha para outra e a mesa não vê o holofote andar. Só `transform` e
 * `box-shadow`, e a escala é de 1.5% — o suficiente para o olho pegar o
 * movimento sem empurrar as linhas vizinhas.
 *
 * @example pulsarVez(linhaDaVez)
 */
export function pulsarVez(target: Element | null | undefined): void {
  if (!podeAnimar(target)) return
  target.animate(
    [
      { transform: 'scale(1)', boxShadow: '0 0 0 0 transparent' },
      {
        transform: 'scale(1.015)',
        boxShadow: '0 0 14px 2px color-mix(in oklch, var(--ds-map-gold) 45%, transparent)',
        offset: 0.4,
      },
      { transform: 'scale(1)', boxShadow: '0 0 0 0 transparent' },
    ],
    { duration: 250, easing: 'ease-out' },
  )
}

/**
 * O que ENTRA na tela: um crachá de condição, um item que aparece numa lista.
 *
 * Fade e zoom de 150ms, uma vez só. É a animação de MOUNT que a ALE-174 chama de
 * P4, e ela é a única das cinco que pode ser de mount de verdade — as outras
 * disparam por diferença de valor, porque o nó delas sobrevive ao remendo.
 *
 * O que a torna possível foi medido: aplicar uma condição CRIA o `<ul>` dos
 * crachás, que não existia com a lista vazia. Onde o morph reusa o nó — a linha
 * de um combatente que entra na fila — não há mount, e uma animação presa a ele
 * não tocaria nunca.
 *
 * @example surgir(cracha)
 */
export function emerge(target: Element | null | undefined): void {
  if (!podeAnimar(target)) return
  target.animate(
    [
      { opacity: 0, transform: 'scale(0.92)' },
      { opacity: 1, transform: 'scale(1)' },
    ],
    { duration: 150, easing: 'ease-out' },
  )
}
