package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestThePreviewDrawsWithoutTouchingTheScene(t *testing.T) {
	f := newSceneFixture(t)
	tokenID := f.onBoardAt(t, 4, 2)
	f.turnPlayer(t)
	base := f.tableUrl() + "/tabuleiro/" + tokenID

	rec := f.requests(t, f.player, http.MethodPost, base+"/previa", `{"from":{"X":9,"Y":2}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("a prévia deu %d", rec.Code)
	}
	signals := signalsLine(rec.Body.String())

	// Cinco casas para o leste custam 5, que cabem no deslocamento de 6: fio de
	// uma faixa só, e a frase nomeando a ação.
	if !strings.Contains(signals, `"preview_arrow_fits":"M 4.5 2.5 L 9 2.5"`) {
		t.Errorf("a prévia não desenhou a seta da perna viva; sinais = %s", signals)
	}
	if !strings.Contains(signals, "5 de 6 quadrados") || !strings.Contains(signals, "ação de movimento") {
		t.Errorf("a prévia não diz o custo nem a ação; sinais = %s", signals)
	}
	// A DISTÂNCIA EM METROS sobre a linha, que é o pedido ao pé da letra. A tela lê o rótulo e o lugar
	// dele por `lista[i]?.t`, `.x` e `.y`: são essas três chaves, no sinal `preview_labels`, o contrato.
	var preview struct {
		Labels []struct {
			Text string   `json:"t"`
			X    *float64 `json:"x"`
			Y    *float64 `json:"y"`
		} `json:"preview_labels"`
	}
	if err := json.Unmarshal([]byte(strings.TrimPrefix(signals, "data: signals ")), &preview); err != nil {
		t.Fatalf("a linha de sinais não é JSON: %v; sinais = %s", err, signals)
	}
	if len(preview.Labels) != 1 || preview.Labels[0].Text != "7,5m" || preview.Labels[0].X == nil || preview.Labels[0].Y == nil {
		t.Errorf("a prévia não põe a distância em metros na seta, com o lugar dela; sinais = %s", signals)
	}

	// E A CENA NÃO MUDOU: nem a peça andou, nem nasceu proposta.
	screen := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String()
	if strings.Contains(screen, "board-token-ghost") {
		t.Error("a prévia deixou uma proposta na cena: arrastar viraria uma proposta por casa")
	}
	if !strings.Contains(screen, "Arcanista em 4, 2") {
		t.Error("a peça saiu do lugar por causa de uma prévia")
	}
}

// A prévia ESTENDE o caminho já desenhado em vez de recomeçá-lo.
//
// Decisão do dono ("o caminho todo + a perna viva"), e é ela que faz a leitura
// responder à pergunta do gesto: "se eu soltar aqui, quanto GASTEI?" — que uma
// perna medida sozinha não responde.
func TestThePreviewExtendsThePathAlreadyDrawn(t *testing.T) {
	f := newSceneFixture(t)
	tokenID := f.onBoardAt(t, 0, 0)
	f.turnPlayer(t)
	base := f.tableUrl() + "/tabuleiro/" + tokenID

	if rec := f.requests(t, f.player, http.MethodPost, base+"/parada", `{"from":{"X":3,"Y":0}}`); rec.Code != http.StatusOK {
		t.Fatalf("a primeira parada deu %d", rec.Code)
	}
	signals := signalsLine(f.requests(t, f.player, http.MethodPost, base+"/previa", `{"from":{"X":6,"Y":0}}`).Body.String())

	// Três mais três: o total é 6, e não 3. Recomeçar daria "3 de 6".
	if !strings.Contains(signals, "6 de 6 quadrados") {
		t.Errorf("a prévia recomeçou o caminho em vez de estendê-lo; sinais = %s", signals)
	}
	// DOIS rótulos, um por perna: a parada posta continua tendo o número dela.
	if strings.Count(signals, `"t":"4,5m"`) != 2 {
		t.Errorf("as duas pernas não ganharam rótulo próprio; sinais = %s", signals)
	}
}

// A PRÉVIA PINTA AS TRÊS FAIXAS, com a mesma conta da seta guardada.
//
// O CONTROLE está no caso acima (um caminho que cabe sai de uma cor só), então
// aqui basta o caro: quinze quadrados sobre um deslocamento de seis passam das
// duas ações e têm de acender as três.
func TestThePreviewPaintsTheThreeBands(t *testing.T) {
	f := newSceneFixture(t)
	tokenID := f.onBoardAt(t, 0, 0)
	f.turnPlayer(t)

	signals := signalsLine(f.requests(t, f.player, http.MethodPost,
		f.tableUrl()+"/tabuleiro/"+tokenID+"/previa", `{"from":{"X":15,"Y":0}}`).Body.String())

	for _, wire := range []string{"preview_arrow_fits", "preview_arrow_second", "preview_arrow_beyond"} {
		if strings.Contains(signals, `"`+wire+`":""`) {
			t.Errorf("a faixa %q saiu vazia num caminho que passa das duas ações; sinais = %s", wire, signals)
		}
	}
	if !strings.Contains(signals, "não cabe no turno") {
		t.Errorf("a prévia não diz que o caminho não cabe; sinais = %s", signals)
	}
}

// FORA DE COMBATE a prévia mede e não pinta faixa nenhuma.
//
// O CONTROLE do guarda acima: sem vez não há ação de movimento a gastar, e as
// três cores diriam respeito a um teto que a cena não tem.
func TestOutOfCombatThePreviewMeasuresWithoutBands(t *testing.T) {
	f := newSceneFixture(t)
	tokenID := f.onBoardAt(t, 0, 0)

	signals := signalsLine(f.requests(t, f.gm, http.MethodPost,
		f.tableUrl()+"/tabuleiro/"+tokenID+"/previa", `{"from":{"X":15,"Y":0}}`).Body.String())

	if !strings.Contains(signals, `"preview_arrow_second":""`) || !strings.Contains(signals, `"preview_arrow_beyond":""`) {
		t.Errorf("fora de combate a prévia pintou faixa de ação; sinais = %s", signals)
	}
	// E MEDE do mesmo jeito: o canal está aberto, então o vazio acima é o
	// resultado e não a ausência de resposta.
	if strings.Contains(signals, `"preview_arrow_fits":""`) {
		t.Errorf("a prévia não desenhou seta nenhuma fora de combate; sinais = %s", signals)
	}
	if !strings.Contains(signals, "15 quadrados") {
		t.Errorf("a prévia não mediu fora de combate; sinais = %s", signals)
	}
}

// A PRÉVIA DESENHA O QUE O GESTO VAI FAZER, e o gesto de quem não propôs começa da peça.
//
// O mestre que arrasta a peça com o movimento que o JOGADOR montou não estende o caminho dele: a
// parada do mestre sai do lugar da peça (`board.StopsSoFar`). Uma prévia que estendesse o caminho do
// jogador mostraria uma seta, e o soltar faria outra.
func TestThePreviewOfSomeoneWhoDidNotProposeStartsFromTheToken(t *testing.T) {
	f := newSceneFixture(t)
	tokenID := f.onBoardAt(t, 0, 0)
	f.turnPlayer(t)
	base := f.tableUrl() + "/tabuleiro/" + tokenID
	if rec := f.requests(t, f.player, http.MethodPost, base+"/parada", `{"from":{"X":3,"Y":0}}`); rec.Code != http.StatusOK {
		t.Fatalf("a parada do jogador deu %d", rec.Code)
	}

	signals := signalsLine(f.requests(t, f.gm, http.MethodPost, base+"/previa", `{"from":{"X":6,"Y":0}}`).Body.String())

	// UMA perna de seis casas, e não as duas de três do caminho do jogador.
	if strings.Count(signals, `"t":"4,5m"`) != 0 || !strings.Contains(signals, `"t":"9,0m"`) {
		t.Errorf("a prévia do mestre estendeu o caminho do jogador; sinais = %s", signals)
	}
}
