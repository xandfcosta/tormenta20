package sheetui

import (
	"strings"
	"testing"

	"t20engine/domain/engine"
)

// A folha do poder que dá parceiro diz, de cada um, o tipo, o patamar e o que ele dá — e marca o que passou do
// limite, que aparece e não soma (p260). Sem a marca a ficha mostraria quatro companheiros e somaria três, e
// quem lê não teria como saber qual ficou de fora.
func TestThePartnerLinesSayTheTierTheBonusAndTheLimit(t *testing.T) {
	defense := engine.Modifier{Target: engine.ModifierTarget{K: "defense"}, Amount: 4, BonusType: "untyped"}
	partners := []engine.Partner{
		{SourceID: "class.druida.companheiro-animal", Types: []engine.PartnerType{{ID: "guardiao", Name: "Guardião"}}, Tier: "mestre", InLimit: true, Modifiers: []engine.Modifier{defense}},
		{SourceID: "class.druida.companheiro-animal", Types: []engine.PartnerType{{ID: "ajudante", Name: "Ajudante"}}, Tier: "mestre", Unmodeled: "+4 em três perícias"},
	}
	lines := partnerLinesByHome(partners, 3, nil)["class.druida.companheiro-animal"]
	if len(lines) != 2 {
		t.Fatalf("dois parceiros do mesmo poder deram %d linhas: %+v", len(lines), lines)
	}
	if got := lines[0].Name + " · " + lines[0].Gives; !strings.Contains(got, "Guardião mestre") || !strings.Contains(got, "Defesa +4") {
		t.Errorf("o guardião mestre saiu %q; a linha diz o tipo, o patamar e o +4 na Defesa", got)
	}
	if lines[0].OutOfLimit {
		t.Error("o guardião está no limite e saiu marcado fora dele")
	}
	if got := lines[1].Name + " · " + lines[1].Gives; !strings.Contains(got, "Ajudante mestre") || !strings.Contains(got, "+4 em três perícias") {
		t.Errorf("o ajudante saiu %q; o que o motor não soma vai em palavras", got)
	}
	if !lines[1].OutOfLimit || !strings.Contains(lines[1].Why, "3") {
		t.Errorf("o ajudante passou do limite de 3 e saiu %+v; a marca diz o limite", lines[1])
	}
}
