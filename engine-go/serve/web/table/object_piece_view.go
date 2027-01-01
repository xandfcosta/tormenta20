package table

import (
	"t20engine/domain/board"
	"t20engine/domain/engine"
	"t20engine/serve/web/ui"
)

// O QUE A PEÇA DE CENÁRIO MOSTRA, e por que isto saiu do `board_view.go`.
//
// O `board_view.go` responde "quem olha o mapa vê o quê?" para toda peça. Isto
// responde outra pergunta, que só existe desde a Tab. 5-4 (ALE-423): "esta peça
// é uma COISA que se ataca, e em que estado ela está?". São razões diferentes
// para mudar — a primeira muda quando o desenho do mapa muda, esta quando a
// regra do objeto muda —, e foi o teto de 500 linhas que cobrou a separação.

// objectPercent é quanto do PV da peça de cenário resta, e zero para quem não tem estatísticas.
func objectPercent(t *board.BoardToken) int {
	return ui.VitalPercent(int64(t.HpCurrent), int64(t.HpMax))
}

// sizeNameOfToken é a categoria que o diálogo de editar mostra ao abrir.
//
// A peça que o `Populate` traz da fila não tem categoria — ela nasceu com um
// LADO —, e abrir o diálogo dela com o campo vazio faria o mestre escolher de
// novo um tamanho que ele não mudou. A volta é a categoria MAIS COMUM de cada
// lado, que é o que o menu de quatro significava: lado 1 era "Médio ou menor".
func sizeNameOfToken(t *board.BoardToken) string {
	if t.Size != "" {
		return t.Size
	}
	for _, size := range engine.SizesOfTheBook() {
		if t.Footprint > 1 && engine.FootprintForSize(size) == t.Footprint {
			return size
		}
	}
	return "Médio"
}
