package table

import (
	"fmt"
	"slices"
	"strconv"
)

// O ENQUADRAMENTO do tabuleiro: o zoom e o centralizar.
//
// Arquivo próprio porque é uma responsabilidade fechada e ela tem um DONO: o
// NAVEGADOR. Nada aqui vai ao servidor, e é essa escolha que tirou a ida à rede
// de cada passo de arrasto — a janela é um par de sinais, o `--quadrado` é o
// zoom, e o servidor nunca sabe onde cada pessoa está olhando. Por isso o
// remendo do stream redesenha as peças sem que ninguém perca o enquadramento.
//
// O que o servidor DÁ é o alvo: ele sabe onde as peças estão, e é ele quem
// escreve o número que o centralizar persegue.

// ── O ZOOM do plano ──────────────────────────────────────────────────────────
//
// `--quadrado` É o zoom: a grade, as peças, os marcadores e o terreno derivam
// todos do mesmo número, e a conta do clique já divide por `$square`. Mudar UM
// valor reenquadra a cena inteira.

// Os LIMITES: abaixo de 20 a peça vira um ponto e o rótulo some; acima de 96 uma
// tela de 1024 mostra 10 quadrados, menos que dois deslocamentos padrão (9m = 6
// quadrados, p106), e o mestre deixa de ver para onde dá para andar.
const (
	quadradoMinimo = 20
	quadradoMaximo = 96
	// Os TRÊS são exportados porque a bancada do hospedeiro prova que a PÁGINA
	// semeia o mesmo número que o código usa — escrever 44 no `data-signals`
	// seria a terceira cópia da mesma escolha, e a que fica para trás é sempre a
	// da página.
	DefaultSquare = 44
	ZoomStep      = 8
)

// zoomPlan soma um passo ao zoom, preso aos limites.
//
// O passo é EXPRESSÃO e não número: a roda decide o sinal dele já no navegador
// (`deltaY < 0 ? ...`), e ela precisa dos mesmos limites que os botões. Escritos
// à mão lá, seriam a segunda cópia dos tetos — e a que divergiria no dia em que
// o zoom máximo mudasse.
func zoomPlan(step string) string {
	return fmt.Sprintf("$square = Math.min(%d, Math.max(%d, $square + (%s)))",
		quadradoMaximo, quadradoMinimo, step)
}

// ZoomAtLimit é a pergunta que desabilita o botão que não faria nada.
func ZoomAtLimit(delta int) string {
	if delta < 0 {
		return fmt.Sprintf("$square <= %d", quadradoMinimo)
	}
	return fmt.Sprintf("$square >= %d", quadradoMaximo)
}

// zoomAnchored muda o zoom SEM tirar de baixo do ponto o quadrado que estava lá.
//
// Sem âncora o zoom acontece a partir da QUINA da janela, e num plano infinito
// isso arrasta a cena inteira debaixo do dedo: aproximar para olhar o ogro do
// meio da tela empurra o ogro para fora dela, e três passos bastam para perder o
// grupo.
//
// A conta é a de sempre nesta família de ferramentas: guarde o ponto do plano
// que está sob a âncora, mude a escala, e reescreva a janela para que aquele
// mesmo ponto do plano volte para a mesma âncora. Os dois `const` vêm ANTES do
// `zoomPlan` porque leem `$square`.
func zoomAnchored(step, pixelX, pixelY string) string {
	x, y := planPoint(pixelX, pixelY)
	return fmt.Sprintf("const ancorax = %s, ancoray = %s; %s; $%s = ancorax * $square - (%s); $%s = ancoray * $square - (%s)",
		x, y, zoomPlan(step), sinalDaVistaX, pixelX, sinalDaVistaY, pixelY)
}

// zoomMidScene é o zoom SEM ponteiro: os botões e as teclas.
//
// A âncora é o MEIO da janela porque é ali que está o que a pessoa escolheu
// olhar. A quina seria o mesmo defeito do parágrafo acima, só que sem ninguém
// para culpar pelo lugar do dedo.
func zoomMidScene(step string) string {
	return fmt.Sprintf("const janela = document.getElementById(%q); %s",
		sceneId, zoomAnchored(step, "janela.clientWidth / 2", "janela.clientHeight / 2"))
}

// zoomPeloTeclado: `+` e `-`.
//
// A guarda de alvo de digitação é a mesma do atalho da barra: sem ela, digitar
// um "-" no nome de um combatente reenquadraria o tabuleiro atrás do formulário.
var zoomPeloTeclado = typingTargetWithout + bareKey +
	fmt.Sprintf("(evt.key === '+' || evt.key === '=' ? (() => { %s })() : "+
		"evt.key === '-' ? (() => { %s })() : null)",
		zoomMidScene(step(ZoomStep)), zoomMidScene(step(-ZoomStep)))

// ── CENTRALIZAR NAS PEÇAS ────────────────────────────────────────────────────
//
// Num plano sem bordas "voltar ao começo" não significa nada: o que o mestre
// quer é ACHAR O GRUPO. Por isso o alvo é a caixa que contém as peças, e não a
// origem do plano.
//
// Ele CENTRALIZA e não aproxima: mexer no zoom junto tiraria da pessoa a escala
// que ela acabou de escolher, e achar o grupo é a pergunta que ela fez.
//
// A conta é do navegador porque ela é sobre PIXELS e sobre a janela — quantos
// quadrados cabem na tela é coisa que só o dedo sabe. O que vem do servidor é o
// ALVO em quadrados, e ele vem porque só o servidor sabe onde as peças estão.

// centerTokens põe o grupo no meio da tela.
//
// O que se move é a JANELA, que é um par de sinais, e não a rolagem do palco:
// num plano infinito não há caixa com fim para o navegador prender a rolagem, e
// por isso também não há conta de limite.
//
// O gesto SALTA e não desliza, e isso é medição e não gosto: com `smooth` (no
// `scrollTo` ou no CSS) a rolagem não acontecia, o `scrollTop` ficava em ZERO e
// não havia erro em lugar nenhum. Um botão que anima e não chega é pior que um
// botão que salta.
func centerTokens(v BoardView) string {
	x, y := centerScene(v)
	return fmt.Sprintf("const cena = document.getElementById(%q); %s", sceneId,
		centerViewport(fmt.Sprintf("%d + 0.5", x), fmt.Sprintf("%d + 0.5", y)))
}

// centersOnOpening enquadra o mapa quando o botão de centralizar aparece na tela: na primeira vez, no `openingPoint`;
// ao voltar de outro tabuleiro da mesma sessão, onde a pessoa tinha deixado a vista.
//
// O `data-on-intersect` espera o mapa APARECER: no celular ele nasce atrás de outra aba, a cena mede zero, e centralizar
// na carga levaria a janela para o lugar errado. O `$framed_board` guarda qual mapa está enquadrado, porque o alvo mora
// na expressão: cada peça que anda a reescreve, o Datastar a arma de novo, e sem a guarda a vista de quem arrastou o
// mapa voltaria sozinha.
//
// A vista do mapa que sai é guardada na CHEGADA do outro, e não a cada arrasto, porque até ali os sinais ainda são os
// dele. Ela é guardada em QUADRADOS do meio da tela, e não em pixels: o zoom é um só para todos os mapas, e a vista em
// pixels apontaria outro lugar se ele mudasse no meio.
func centersOnOpening(v BoardView) string {
	board := v.Base + "#" + v.BoardID
	midX, midY := planPoint("cena.clientWidth / 2", "cena.clientHeight / 2")
	return fmt.Sprintf("$framed_board !== %[1]q && (() => { "+
		"const cena = document.getElementById(%[2]q), views = cena.boardViews ??= {}; "+
		"if ($framed_board) views[$framed_board] = [%[3]s, %[4]s]; "+
		"const [x, y] = views[%[1]q] ?? (%[5]s); "+
		"$framed_board = %[1]q; %[6]s })()",
		board, sceneId, midX, midY, openingPoint(v), centerViewport("x", "y"))
}

// openingPoint é onde o mapa abre: o meio do grupo, ou a peça de quem olha quando o grupo não cabe na tela, porque
// abrir no meio dele cortaria a própria peça na borda. Quem sabe se cabe é o navegador, então vão os dois pontos.
//
// Só a ABERTURA escolhe: o botão promete "Centralizar nas peças", e continua achando o grupo.
func openingPoint(v BoardView) string {
	x, y := centerScene(v)
	group := fmt.Sprintf("[%d + 0.5, %d + 0.5]", x, y)
	i := slices.IndexFunc(v.Tokens, func(p boardToken) bool { return p.ID == v.ViewerTokenID })
	if i < 0 {
		return group
	}
	own := v.Tokens[i]
	left, top, right, bottom := tokensBox(v.Tokens)
	return fmt.Sprintf("%d * $square <= cena.clientWidth && %d * $square <= cena.clientHeight ? %s : [%d + %d / 2, %d + %d / 2]",
		right-left+1, bottom-top+1, group, own.X, own.Footprint, own.Y, own.Footprint)
}

// centerScene é o quadrado do meio de todas as peças.
//
// SEM PEÇA o alvo é a ORIGEM do plano: num plano infinito e vazio, o (0,0) é o
// único lugar sobre o qual duas pessoas concordam.
func centerScene(v BoardView) (x, y int) {
	if len(v.Tokens) == 0 && v.Map != nil {
		// A altura do mapa só o navegador sabe; um terço da largura cai dentro de um mapa deitado e de um em pé.
		return int(v.Map.X + v.Map.Width/2), int(v.Map.Y + v.Map.Width/3)
	}
	if len(v.Tokens) == 0 {
		return 0, 0
	}
	left, top, right, bottom := tokensBox(v.Tokens)
	return (left + right) / 2, (top + bottom) / 2
}

// tokensBox é a caixa que contém as peças, em quadrados do PLANO e com as bordas dentro. Pede ao menos uma peça.
//
// O corpo da peça entra na conta e não só a âncora dela: uma Colossal ocupa 6×6
// (p107), e centralizar pela quina deixaria metade do dragão fora da janela.
func tokensBox(tokens []boardToken) (left, top, right, bottom int) {
	left, top, right, bottom = tokens[0].X, tokens[0].Y, tokens[0].X, tokens[0].Y
	for _, p := range tokens {
		left, top = min(left, p.X), min(top, p.Y)
		right, bottom = max(right, p.X+p.Footprint-1), max(bottom, p.Y+p.Footprint-1)
	}
	return left, top, right, bottom
}

// CenterTarget é o que o botão PROMETE, e ele muda com a cena.
//
// Duas frases porque são dois alvos: com peças na mesa o gesto acha o grupo, e
// numa cena vazia ele devolve a janela ao meio do mapa. Uma frase só mentiria
// numa das duas — e "Centralizar nas peças" numa cena sem peça nenhuma é
// exatamente o tipo de rótulo que ensina que o botão está quebrado.
func CenterTarget(v BoardView) string {
	if len(v.Tokens) == 0 {
		return "Centralizar o mapa"
	}
	return "Centralizar nas peças"
}

// step escreve um passo de zoom como número em JavaScript.
func step(delta int) string { return strconv.Itoa(delta) }
