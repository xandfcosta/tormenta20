package table

import "fmt"

// A JANELA sobre um plano INFINITO.
//
// O servidor manda o que EXISTE, em coordenada absoluta do plano, e quem decide
// o que aparece é a janela — que mora no NAVEGADOR, ao lado do zoom. A única que
// vai ao servidor é a do MESTRE com a tela da mesa aberta, e vai traduzida em
// quadrados (`followsFraming`): o servidor não recorta nada com ela, só a repassa
// à tela.
//
// Não há moldura, e ela não volta: moldura CRESCE. Pintar perto da borda
// expandia o retângulo e mexia na origem, então o mesmo ponto da tela virava
// outro quadrado entre dois cliques. E ela era uma caixa — fora dela não havia
// onde clicar, e pintar longe do grupo exigia antes fazer a moldura crescer até
// lá.
//
// Quem recorta é o NAVEGADOR. A alternativa — o cliente informar a janela e o
// servidor recortar — faria arrastar a vista virar conversa com a rede, e faria
// o stream depender de QUEM olha: cada pessoa receberia um recorte diferente do
// mesmo tabuleiro. O preço aceito é o HTML carregar o mapa inteiro.

// A janela é medida em PIXELS e não em quadrados, e a razão é o arrasto: o dedo
// anda em pixels, e converter a cada passo daria um degrau visível quando o
// quadrado é grande. O zoom continua sendo o `$square`, e os dois se compõem
// na hora de desenhar.
const (
	sinalDaVistaX = "viewport_x"
	sinalDaVistaY = "viewport_y"
	// sinalDoArrastoDaVista diz se o dedo está segurando o plano. Ele existe
	// para o CURSOR (a mão fechada) e não para a conta: o `followsView` já o lê
	// como guarda, e o `data-class` da camada o lê para trocar o desenho.
	sinalDoArrastoDaVista = "dragging_viewport"
)

// viewportStyle leva a janela e o zoom do sinal para o CSS; quem o põe na cena é o `sceneStyleOf`.
//
// Vai na CENA — a caixa que não rola e que o remendo não substitui — e desce por
// herança até o plano e a grade. No plano ele seria apagado pelo primeiro quadro
// do SSE, que é a mesma razão pela qual as variáveis do arrasto moram no `#table`.
const viewportStyle = "--quadrado: ${$square}px; --vista-x: ${$viewport_x}px; --vista-y: ${$viewport_y}px"

// oQuadradoClicado traduz o PONTO do clique em quadrado do plano.
//
// UM helper e não uma cópia por camada: a conta carrega a janela dentro dela, e
// eram cinco cópias para manter em dia. Uma que ficasse para trás clicaria no
// quadrado errado sem erro nenhum.
//
// A conta é do CLIENTE porque ela é sobre PIXELS: o servidor não sabe o zoom nem
// onde cada pessoa está olhando. O que ela decide continua sendo do servidor — o
// caminho, o custo, se cabe.
//
// O `evt.offsetX` mede a partir do ALVO do evento, e aqui ele serve porque as
// camadas de clique são irmãs do plano e cobrem a janela inteira: a quina delas
// É a quina da tela. Quem escuta na CENA (a roda) não pode usá-lo — o alvo lá
// pode ser uma peça dentro do plano deslocado —, e por isso o zoom mede pelo
// retângulo do `currentTarget`.
const (
	clicouEmX = "Math.floor((evt.offsetX + $viewport_x) / $square)"
	clicouEmY = "Math.floor((evt.offsetY + $viewport_y) / $square)"
)

// A INTERSEÇÃO MAIS PERTO do clique, e não a casa.
//
// `round` no lugar de `floor`, e a diferença é a regra da esfera: ela "surge na
// interseção de quatro quadrados" (p225), e uma interseção é um CANTO. Com
// `floor` o clique cai sempre no canto de CIMA E À ESQUERDA da casa apontada —
// até meio quadrado longe de onde o dedo estava, sem nada na tela dizendo por
// quê.
//
// A convenção do canto é a do `engine.sphereSquares`: o canto `(X,Y)` é o ponto
// no alto-esquerda da casa `(X,Y)`, e a esfera se espalha simétrica em volta
// dele.
const (
	clicouNoCantoX = "Math.round((evt.offsetX + $viewport_x) / $square)"
	clicouNoCantoY = "Math.round((evt.offsetY + $viewport_y) / $square)"
)

// planPoint é o mesmo para um ponto qualquer da janela, e não só do clique —
// o arrasto da vista precisa dele para o zoom ancorado.
func planPoint(pixelX, pixelY string) (x, y string) {
	return fmt.Sprintf("((%s) + $viewport_x) / $square", pixelX),
		fmt.Sprintf("((%s) + $viewport_y) / $square", pixelY)
}

// ── ARRASTAR A VISTA ─────────────────────────────────────────────────────────
//
// Sem rolagem nativa: ela precisa de uma caixa com tamanho para ter até onde
// rolar, e num plano infinito não existe fim.

// ViewTool é o valor do sinal quando o arrasto move a JANELA.
const ViewTool = "vista"

// sceneScale é quanto a CENA está encolhida ou ampliada na tela: 1 no lugar de sempre, e outro valor quando a mesa
// infinita do mestre está fora de 100%.
//
// O `clientX` do ponteiro e o `getBoundingClientRect` medem a TELA; o `$square` e a janela medem o MAPA. Toda conta
// que passa de um para o outro divide por ela. O `evt.offsetX` não precisa: ele já vem na medida do mapa.
const sceneScale = "(((cena) => cena.getBoundingClientRect().width / cena.offsetWidth)(document.getElementById('" + sceneId + "')) || 1)"

// pegaAVista guarda de onde o dedo saiu. Em PIXELS da janela, não do plano: o
// que se mede é o deslocamento do dedo, e ele não depende do zoom.
const pegaAVista = "$dragging_viewport = true; $viewport_start_x = evt.clientX / " + sceneScale + " + $viewport_x; " +
	"$viewport_start_y = evt.clientY / " + sceneScale + " + $viewport_y; evt.currentTarget.setPointerCapture(evt.pointerId)"

// followsView move a janela junto com o dedo.
//
// A janela anda ao CONTRÁRIO do dedo: arrastar para a direita traz o conteúdo da
// esquerda, que é como todo mapa se comporta. Por isso o sinal é
// `início - atual` e não o inverso.
const followsView = "$dragging_viewport && ($viewport_x = $viewport_start_x - evt.clientX / " + sceneScale + ", " +
	"$viewport_y = $viewport_start_y - evt.clientY / " + sceneScale + ")"

const dropView = "$dragging_viewport = false"

// wheelMovesViewport: a roda ROLA o plano, e `Ctrl+roda` amplia (convenção de
// mapa).
//
// A roda escreve na janela em vez de o navegador rolar uma caixa, e por isso ela
// precisa do `preventDefault`: sem ele, a página inteira rolaria atrás do
// tabuleiro.
var wheelMovesViewport = fmt.Sprintf(
	"evt.preventDefault(); if (evt.ctrlKey) { const janela = evt.currentTarget.getBoundingClientRect(); %s } "+
		"else { $%s += evt.deltaX; $%s += evt.deltaY }",
	zoomAnchored("evt.deltaY < 0 ? "+step(ZoomStep)+" : "+step(-ZoomStep),
		"(evt.clientX - janela.left) / "+sceneScale, "(evt.clientY - janela.top) / "+sceneScale),
	sinalDaVistaX, sinalDaVistaY)

// centerViewport põe um ponto do plano, em quadrados, no meio da `cena`, que quem chama já tem na mão.
//
// Sem caixa que rola, o que se move é a janela — e ela é PURA aritmética no
// cliente, como todo o resto do enquadramento.
func centerViewport(x, y string) string {
	return fmt.Sprintf(
		"$viewport_x = (%s) * $square - cena.clientWidth / 2; "+
			"$viewport_y = (%s) * $square - cena.clientHeight / 2",
		x, y)
}

// sceneId é como o centralizar acha a janela para medir: a CENA, que é a caixa
// que ancora os overlays e tem o tamanho da janela.
const sceneId = "board-scene"

// viewportFollowsFocus devolve o que a ROLAGEM NATIVA fazia de graça.
//
// O navegador TENTA trazer o elemento focado para a vista, mas ele rola um
// ANCESTRAL ROLÁVEL, e aqui não existe nenhum: a cena recorta com
// `overflow: hidden` e a página não rola. Sem isto, quem navega por teclado foca
// uma peça que nunca vai conseguir ver.
//
// A conta é a do "rolar o mínimo": só o quanto o alvo transborda de cada lado. O
// alvo INTEIRAMENTE dentro não move nada, e é por isso que o clique numa camada
// (que cobre a janela) e nos botões do trilho (que ficam dentro dela) não
// empurram a vista — os dois `Math.max` dão zero.
//
// `alvo.width &&` pula o que não tem caixa: um alvo de tamanho zero daria uma
// conta sobre um retângulo em lugar nenhum.
const viewportFollowsFocus = "const janela = evt.currentTarget.getBoundingClientRect(), " +
	"alvo = evt.target.getBoundingClientRect(); alvo.width && (" +
	"$viewport_x += (Math.max(0, alvo.right - janela.right) - Math.max(0, janela.left - alvo.left)) / " + sceneScale + ", " +
	"$viewport_y += (Math.max(0, alvo.bottom - janela.bottom) - Math.max(0, janela.top - alvo.top)) / " + sceneScale + ")"

// AS SETAS NÃO PERCORREM O PLANO, e isto é medido e não escolhido.
//
// Elas já têm dono: o `scene.js` mapeia as quatro para "mover o foco" na
// gramática espacial do teclado e chama `preventDefault` + `stopPropagation` no
// `document`. O evento **nunca chega à janela**, que é onde o `__window` escuta
// — e o `-` do zoom chega, que é o controle positivo do próprio canal.
//
// Quem percorre o plano pelo teclado é o FOCO, com o `viewportFollowsFocus`
// acima. Escrever um ramo de seta aqui seria uma promessa que a tela não cumpre.

// viewportSignals são o estado do enquadramento no navegador.
//
// A janela nasce em ZERO, e isso quer dizer "o quadrado (0,0) do plano está na
// quina de cima da tela". É um lugar arbitrário num plano sem bordas — e é por
// isso que o mapa CENTRALIZA nas peças ao abrir (`centersOnOpening`), em vez de
// deixar o mestre procurar o próprio grupo.
var viewportSignals = fmt.Sprintf("%s: 0, %s: 0, %s: false, viewport_start_x: 0, viewport_start_y: 0, framed_board: ''",
	sinalDaVistaX, sinalDaVistaY, sinalDoArrastoDaVista)
