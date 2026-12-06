package sheet

import (
	"encoding/json"
	"slices"
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// TODO PODER CONCEDIDO PODE SER A CONDIÇÃO "TEM O PODER" DE UMA REGRA DA MESA. A regra guarda o id do poder, e o
// motor casa o nome que a ficha grava em `godPowers` com esse id pelo verbete do poder. Um poder que o motor não
// conheça nunca casa: a regra "devoto com Anfíbio ganha +2 em Atletismo" ficaria muda sem erro em lugar nenhum. Por
// isso o caso varre os verbetes, e não uma amostra.
func TestEveryGrantedPowerCanBeTheConditionOfATableRule(t *testing.T) {
	catalogs, err := book.EngineCatalogs()
	if err != nil {
		t.Fatalf("carregar os catálogos do motor: %v", err)
	}
	offered := map[string]bool{}
	for _, option := range book.RuleOptions(engine.RuleOnPower) {
		offered[option.ID] = true
	}
	// Todo poder concedido tem um deus, então a união dos poderes de cada deus é o catálogo inteiro.
	var powers []book.GrantedPower
	seen := map[string]bool{}
	_, _, gods := book.CharacterCatalogs()
	for _, g := range gods {
		for _, power := range book.GrantedPowersOf(g.ID) {
			if !seen[power.ID] {
				seen[power.ID] = true
				powers = append(powers, power)
			}
		}
	}
	for _, power := range powers {
		if !offered[power.ID] {
			t.Errorf("a regra da mesa não oferece %s (%s) como condição", power.Name, power.ID)
		}
		god := power.Gods[0]
		chosen, _ := json.Marshal([]string{power.Name})
		ec, err := EngineCharacterFrom(CharacterDTO{God: &god, GodPowers: string(chosen)})
		if err != nil {
			t.Fatalf("%s: converter a ficha: %v", power.Name, err)
		}
		if !engine.BookRuleset(catalogs).OwnsPower(ec, power.ID) {
			t.Errorf("o devoto de %s que escolheu %s não tem o poder para a regra da mesa", god, power.Name)
		}
	}
	// O CONTROLE: os 72 da tabela da p127, e um que o motor não alcançava antes de a lista ser uma só.
	if len(powers) != 72 || !slices.ContainsFunc(powers, func(p book.GrantedPower) bool { return p.ID == "anfibio" }) {
		t.Fatalf("%d poderes concedidos, e o caso precisa dos 72, Anfíbio entre eles", len(powers))
	}
}
