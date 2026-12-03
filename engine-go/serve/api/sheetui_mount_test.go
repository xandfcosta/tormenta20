package api

import (
	"strings"
	"testing"
)

// MONTAR E DESMONTAR (p261): o gesto mora na folha do poder que dá a montaria, e a aba Efeitos mostra a montaria
// em vigor e o Desmontar. A recusa vem do motor, com a razão.

const knightsHorse = "class.cavaleiro.caminho-montaria:cavalo"

func TestTheKnightMountsTheHorseAndDismounts(t *testing.T) {
	f := newSceneFixture(t)
	id := seedCharacterAtLevel(t, f.s, f.player, "Cavaleiro montado", "Cavaleiro", 5, 0, 0)
	seedPowerChoices(t, f.s, id, `["class.cavaleiro.caminho-montaria"]`, `{}`)

	page := powerScreen(t, f, id)
	if !strings.Contains(page, "Cavalo veterano") || !strings.Contains(page, "montado: deslocamento 15m") || !strings.Contains(page, ">Montar<") {
		t.Error("a folha da Montaria devia mostrar o cavalo veterano, o que ele dá montado e o Montar")
	}
	if refusal := powerCommand(t, f, id, "monta/"+knightsHorse, ""); refusal != "" {
		t.Fatalf("montar o cavalo foi recusado: %q", refusal)
	}
	effects := effectScreen(t, f, id)
	if !strings.Contains(effects, "Montado: cavalo veterano") || !strings.Contains(effects, "Desmontar") || !strings.Contains(effects, "Cavalgar CD 10") || strings.Contains(effects, ">Tirar Montado") {
		t.Error("a aba Efeitos devia mostrar a montaria em vigor, o Desmontar e o teste de quem não é treinado")
	}
	if page := powerScreen(t, f, id); strings.Contains(page, ">Montar<") || !strings.Contains(page, ">Desmontar<") || strings.Contains(page, "montado: deslocamento") {
		t.Error("montado, a folha não oferece montar de novo, oferece o Desmontar, e não repete o \"montado:\" do que ela dá")
	}

	if refusal := sheetPost(t, f, id, "/efeitos/montaria", ""); refusal != "" {
		t.Fatalf("desmontar foi recusado: %q", refusal)
	}
	if strings.Contains(effectScreen(t, f, id), "Desmontar") {
		t.Error("a pé, a montaria some dos Efeitos")
	}
}

// O pônei é Médio, e o personagem Médio não o monta (p261): a folha diz por quê, e o gesto é recusado.
func TestThePonyIsRefusedToAMediumRider(t *testing.T) {
	f := newSceneFixture(t)
	id := seedCharacterAtLevel(t, f.s, f.player, "Druida do pônei", "Druida", 1, 0, 0)
	seedPowerChoices(t, f.s, id, `["class.druida.companheiro-animal"]`, `{"class.druida.companheiro-animal":["ponei"]}`)

	if page := powerScreen(t, f, id); !strings.Contains(page, "maior que você") {
		t.Error("a folha do Companheiro Animal devia dizer por que o pônei não se monta")
	}
	if refusal := powerCommand(t, f, id, "monta/class.druida.companheiro-animal:ponei", ""); !strings.Contains(refusal, "Médio") {
		t.Errorf("montar o pônei sendo Médio devia ser recusado dizendo o tamanho: %q", refusal)
	}
	if strings.Contains(effectScreen(t, f, id), "Desmontar") {
		t.Error("a recusa gravou a montaria mesmo assim")
	}
}
