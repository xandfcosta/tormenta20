package engine

import (
	"testing"
)

// AQUI MORAVA O TestEveryCatalogEntryPointAppliesTheCampaignView, que varria as
// portas de `*Catalogs` e exigia que cada uma abrisse aplicando a vista da mesa.
//
// Ele saiu porque o TIPO faz o trabalho dele, e faz melhor: computar uma ficha
// pede um `*Ruleset`, então quem tem só o livro na mão NÃO COMPILA. Um guarda
// precisa ser rodado para pegar o esquecimento; o compilador não.

// O ESCOPO DE UMA REGRA DA MESA É RESPEITADO, e o vizinho de mesa não leva junto.
//
// O caso põe DOIS heróis no mesmo mundo de propósito. Com um só, a regra
// específica e a de mesa dão o mesmo resultado, e o guarda mediria a metade em
// que o defeito é invisível por construção.
func TestATableRuleReachesOnlyWhoTheSelectorNames(t *testing.T) {
	book := primeBook(t)

	heroi := func(id int) Character {
		return Character{ID: id, Expertises: []CharacterExpertise{{Name: "Luta", Attribute: "strength"}}}
	}
	umaLuta := RuleEffect{Kind: RuleAdds, Target: ModifierTarget{K: "expertise", Name: "Luta"}, Amount: 1}

	mundo := RulesetOf(book, Amendments{Rules: []TableRule{
		{ID: "r-mesa", Name: "Bênção da mesa", Applies: EveryoneIn(), Effect: umaLuta},
		{ID: "r-so-do-7", Name: "Pacto do Sétimo", Applies: OnlyCharacter(7), Effect: umaLuta},
	}})

	lutaEm := func(world *Ruleset, ch Character) int {
		for _, ex := range world.ComputeSheet(ch, nil).Expertises {
			if ex.Name == "Luta" {
				return ex.Total
			}
		}
		t.Fatal("a perícia Luta não apareceu na ficha")
		return 0
	}
	// A base é o LIVRO, e não o mundo: medi-la dentro do mundo já traria a
	// regra da mesa embutida, e as duas contas se cancelariam.
	base := lutaEm(BookRuleset(book), heroi(7))
	lutaDe := func(ch Character) int { return lutaEm(mundo, ch) }

	if got := lutaDe(heroi(7)); got != base+2 {
		t.Errorf("o herói 7 tirou %d e esperava %d: a regra da mesa MAIS a dele", got, base+2)
	}
	if got := lutaDe(heroi(9)); got != base+1 {
		t.Errorf("o herói 9 tirou %d e esperava %d.\n"+
			"Só a regra da MESA o alcança; a do 7 é de outro personagem.", got, base+1)
	}
}

// O PERSONAGEM SEM ID NÃO É ALCANÇADO POR UMA REGRA DE UM PERSONAGEM SÓ.
//
// O `Character{}` dos fixtures e do oráculo tem `ID` zero, e um seletor que
// casasse o zero faria a regra de uma mesa aparecer no oráculo — que é a rede
// de regressão da ficha inteira. Erra para o lado do LIVRO, de propósito.
func TestACharacterSelectorNeverMatchesTheZeroId(t *testing.T) {
	if OnlyCharacter(0).Matches(Character{}) {
		t.Error("um seletor de personagem sem id casou com o personagem sem id")
	}
	if OnlyCharacter(3).Matches(Character{}) {
		t.Error("um seletor do herói 3 casou com um personagem sem id")
	}
	if !EveryoneIn().Matches(Character{}) {
		t.Error("o seletor da mesa inteira deixou de fora um personagem — ele alcança todos")
	}
	if (Selector{Kind: "uma-espécie-do-futuro"}).Matches(Character{ID: 1}) {
		t.Error("uma espécie de seletor desconhecida alcançou alguém; o lado seguro é não alcançar")
	}
}
