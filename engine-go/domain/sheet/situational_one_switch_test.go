package sheet

import (
	"slices"
	"testing"

	"t20engine/domain/engine"
)

// UMA CIRCUNSTÂNCIA, UM INTERRUPTOR (ALE-399).
//
// O agrupamento de situacionais só existia por FLAG: um condicional de
// `context` virava um grupo por MODIFICADOR. Isso nunca apareceu porque nenhuma
// entrada do catálogo tinha dois `context` com a mesma nota — até a Torcida,
// que dá "+2 em testes de perícia e Defesa" (p131) e portanto são dois.
//
// O resultado na tela eram DUAS linhas idênticas, "com torcida a seu favor /
// Torcida" repetida, sem nada que as distinguisse. Nenhum limiar pega isso: foi
// o olho, e é por isso que o guarda nasce aqui.
//
// O conserto não foi mexer no agrupamento e sim no DADO: circunstância com mais
// de um modificador usa `flagOn` com flag compartilhada, que é o mecanismo que
// o `SituationalGroupsOf` já tinha para desenhar uma linha só.
func TestOneCircumstanceOffersOneSwitch(t *testing.T) {
	fromTheCrowd := func(condition *engine.ModifierCondition) []engine.ConditionalEffect {
		out := []engine.ConditionalEffect{}
		for _, target := range []engine.ModifierTarget{{K: "expertiseAll"}, {K: "defense"}} {
			c := engine.ConditionalEffect{
				Term: "torcida::" + target.K, SourceID: "torcida", Source: "Torcida",
				Amount: 2, Target: target, Note: "com torcida a seu favor",
			}
			if condition.C == "flagOn" {
				c.Flag = condition.Flag
			}
			out = append(out, c)
		}
		return out
	}

	withFlag := SituationalGroupsOf(fromTheCrowd(&engine.ModifierCondition{C: "flagOn", Flag: "torcida"}))
	if len(withFlag) != 1 {
		t.Errorf("a Torcida ofereceu %d interruptores e a circunstância é UMA — a tela "+
			"desenha uma linha por grupo, então %d grupos são %d linhas idênticas",
			len(withFlag), len(withFlag), len(withFlag))
	}
	if len(withFlag) == 1 && len(withFlag[0].Members) != 2 {
		t.Errorf("o interruptor da Torcida acende %d modificadores e o livro dá DOIS "+
			"(perícia e Defesa, p131) — meio bônus é pior que nenhum",
			len(withFlag[0].Members))
	}

	// O CONTROLE, e ele é o defeito original: sem flag, cada modificador vira um
	// grupo. Se algum dia o agrupamento passar a colapsar por nota, este caso
	// avisa que o dado pode voltar a ser `context`.
	withoutFlag := SituationalGroupsOf(fromTheCrowd(&engine.ModifierCondition{C: "context"}))
	if len(withoutFlag) != 2 {
		t.Errorf("sem flag saíram %d grupos; o agrupamento mudou, e aí a escolha de "+
			"`flagOn` para circunstância de dois modificadores merece ser revista",
			len(withoutFlag))
	}
}

// O Aprimorado soma +1 ao bônus que a luneta já dá, na mesma situação: os dois têm o mesmo endereço, e um
// interruptor é uma linha só.
func TestTheImprovedSpyglassIsOneSwitch(t *testing.T) {
	spyglass := "luneta"
	wielded := "wielded"
	effects, _, err := CharacterEffects(CharacterDTO{Ruleset: bookWorld(t), Level: 1, Items: []ItemDTO{{
		ID: 1, CatalogID: &spyglass, Name: "Luneta", Equipped: &wielded, Improvements: `["melhoria-aprimorado"]`,
	}}})
	if err != nil {
		t.Fatal(err)
	}
	groups := SituationalGroupsOf(effects.Conditional)
	if len(groups) != 1 {
		t.Fatalf("a luneta aprimorada ofereceu %d linhas, want 1: %+v", len(groups), groups)
	}
	amounts := []int{}
	for _, member := range groups[0].Members {
		amounts = append(amounts, member.Amount)
	}
	if !slices.Equal(amounts, []int{5, 1}) {
		t.Errorf("a linha da luneta aprimorada tem as parcelas %v, want [5 1]", amounts)
	}
}
