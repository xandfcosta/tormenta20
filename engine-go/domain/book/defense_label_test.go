package book

import (
	"testing"

	"t20engine/domain/engine"
)

// O CAÍDO parte a Defesa em duas, e a tela diz as duas (T20 p394).
//
// "O personagem sofre −5 na Defesa contra ataques corpo a corpo e recebe +5 na
// Defesa contra ataques à distância (cumulativos com outras condições)" — as
// palavras do livro, conferidas na p394 (PDF 400).
//
// Os números são escritos à MÃO a partir da regra e não derivados do
// `DefenseBreakdown` que o teste monta: um erro na conta sairia dos dois lados.
func TestTheDefenseLabelSplitsWhenAConditionIsDirectional(t *testing.T) {
	for _, c := range []struct {
		name    string
		defense engine.DefenseBreakdown
		want    string
	}{
		{"caído, 22−5 de perto e 22+5 de longe", engine.DefenseBreakdown{Total: 22, VsMelee: 17, VsRanged: 27}, "17 CaC · 27 Dist"},
		// O caso comum é UM número: partir sempre incomodaria todo mundo por causa de uma condição rara.
		{"nada direcional", engine.DefenseBreakdown{Total: 22, VsMelee: 22, VsRanged: 22}, "22"},
		// O `condDefenseVs` aceita qualquer escopo, e a condição que mexer só num lado entra pelo mesmo caminho.
		{"só o corpo a corpo mexido", engine.DefenseBreakdown{Total: 20, VsMelee: 15, VsRanged: 20}, "15 CaC · 20 Dist"},
		{"só a distância mexida", engine.DefenseBreakdown{Total: 20, VsMelee: 20, VsRanged: 25}, "20 CaC · 25 Dist"},
	} {
		if got := DefenseLabel(c.defense); got != c.want {
			t.Errorf("%s: a Defesa saiu %q, want %q", c.name, got, c.want)
		}
	}
}
