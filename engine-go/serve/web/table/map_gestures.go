package table

import (
	"fmt"

	"t20engine/domain/board"
)

// OS GESTOS DO MAPA DE FUNDO, em expressão do Datastar: arrastar, esticar e o que o cartão manda. Durante o gesto só os
// sinais andam, e o servidor sabe do encaixe quando o dedo solta.

// mapSignals nascem com a página, e a cena os reescreve com o encaixe gravado (`mapFitSignals`). O `map_card` é o cartão
// aberto, e com um mapa posto é também o modo de encaixar.
const mapSignals = "map_card: false, map_note: '', map_x: 0, map_y: 0, map_width: 1, map_lines: 0, map_hold: '', map_grab_x: 0, map_grab_y: 0, map_scale: 1"

// mapFitSignals é o encaixe gravado. O Datastar o reaplica só quando ele muda: o remendo de outro gesto que chegue no meio
// do arrasto traz o mesmo valor, e não puxa o mapa de volta.
func mapFitSignals(m mapView) string {
	return fmt.Sprintf("{map_x: %g, map_y: %g, map_width: %g, map_lines: %d}", m.X, m.Y, m.Width, m.Lines)
}

// sceneStyleOf leva ao CSS a janela e o zoom, e o encaixe do mapa quando há um.
func sceneStyleOf(v BoardView) string {
	if v.Map == nil {
		return "`" + viewportStyle + "`"
	}
	return "`" + viewportStyle + "; --map-x: ${$map_x}; --map-y: ${$map_y}; --map-width: ${$map_width}; --map-lines: ${$map_lines / 100}`"
}

func sendsMapFit(v BoardView) string {
	return fmt.Sprintf("@post('%s', {payload: {x: $map_x, y: $map_y, width: $map_width, lines: Number($map_lines)}})", v.gesture("fundo/ajustar"))
}

// O ponto do dedo em casas do mapa: o que se guarda ao pegar é a distância dele até o que se arrasta.
const (
	fingerInSquaresX = "evt.clientX / " + sceneScale + " / $square"
	fingerInSquaresY = "evt.clientY / " + sceneScale + " / $square"
)

const (
	takesTheMap = "evt.preventDefault(); evt.currentTarget.focus(); evt.target.setPointerCapture(evt.pointerId); " +
		"$map_hold = 'place'; $map_grab_x = " + fingerInSquaresX + " - $map_x; $map_grab_y = " + fingerInSquaresY + " - $map_y"
	takesTheMapCorner = "evt.stopPropagation(); evt.preventDefault(); evt.target.setPointerCapture(evt.pointerId); " +
		"$map_hold = 'width'; $map_grab_x = " + fingerInSquaresX + " - $map_width"
)

// followsTheMap arrasta em centésimos de casa, que é a precisão que o servidor guarda (`board.FitMapBackground`).
var followsTheMap = fmt.Sprintf("const near = (squares) => Math.round(squares * 100) / 100; "+
	"if ($map_hold === 'place') { $map_x = near(%[1]s - $map_grab_x); $map_y = near(%[2]s - $map_grab_y) } "+
	"else if ($map_hold === 'width') { $map_width = Math.min(%[3]d, Math.max(1, near(%[1]s - $map_grab_x))) }",
	fingerInSquaresX, fingerInSquaresY, board.MapWidthLimit)

func dropsTheMap(v BoardView) string {
	return "if ($map_hold !== '') { $map_hold = ''; " + sendsMapFit(v) + " }"
}

// nudgesTheMap move um décimo de casa por seta; quem manda o encaixe é a tecla que solta (`sendsNudge`).
const nudgesTheMap = "const step = {ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1]}[evt.key]; " +
	"if (step) { evt.preventDefault(); $map_x = Math.round($map_x * 10 + step[0]) / 10; $map_y = Math.round($map_y * 10 + step[1]) / 10 }"

func sendsNudge(v BoardView) string {
	return "evt.key.startsWith('Arrow') && " + sendsMapFit(v)
}

// widensTheMap soma casas inteiras à largura: a fração é do canto que se arrasta.
func widensTheMap(v BoardView, squares int) string {
	return fmt.Sprintf("$map_width = Math.min(%d, Math.max(1, Math.round($map_width) + (%d))); %s", board.MapWidthLimit, squares, sendsMapFit(v))
}

// mapWidthRead é a largura como se lê: em casas e em metros (T20 p236: uma casa são 1,5m).
const mapWidthRead = "((read) => `${read($map_width)} casas · ${read($map_width * 1.5)} m`)" +
	"((n) => n.toLocaleString('pt-BR', {maximumFractionDigits: 1}))"

// mapCorner é onde o mapa novo nasce: uma casa para dentro do canto do que se está vendo.
const mapCorner = "{x: Math.floor($viewport_x / $square) + 1, y: Math.floor($viewport_y / $square) + 1}"

// sendsTheMap manda o arquivo que a ilha leu e reduziu, ou diz por que ele não serve.
func sendsTheMap(v BoardView) string {
	return fmt.Sprintf("$command_error = ''; $map_note = evt.detail.note; evt.detail.picture && "+
		"@post('%s', {payload: {name: evt.detail.name, picture: evt.detail.picture, from: %s}})", v.gesture("fundo"), mapCorner)
}

func usesKeptMap(v BoardView, pictureID string) string {
	return fmt.Sprintf("$command_error = ''; $map_note = ''; @post('%s', {payload: {kept: '%s', from: %s}})", v.gesture("fundo"), pictureID, mapCorner)
}

// opensMapCard abre e fecha o cartão. A ferramenta volta ao repouso: a moldura fica por cima do mapa e tomaria o clique dela.
const opensMapCard = "$map_card = !$map_card; $map_note = ''; $command_error = ''; $tool = ''; $gm_terrain_open = false"

// measuresTheScale guarda a escala da cena num sinal: a mesa infinita a muda sem passar pelos sinais, e avisa pelo
// `desk-zoomed`.
const measuresTheScale = "$map_scale = " + sceneScale

// shownMapWidth é a largura do mapa na TELA, pela qual o navegador escolhe a versão da imagem.
const shownMapWidth = "`${Math.ceil($map_width * $square * $map_scale)}px`"
