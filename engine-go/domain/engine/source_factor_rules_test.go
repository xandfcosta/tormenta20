package engine

import (
	"testing"
)

// O FATOR QUE MULTIPLICA UMA FONTE, e a Fúria Titânica é quem o pede
// (ALE-429, p42).
//
//	"Fúria Titânica. No 20º nível, o bônus que você recebe nos testes de ataque
//	 e rolagens de dano quando usa Fúria é dobrado. Por exemplo, se gastar 5 PM,
//	 em vez de um bônus de +5, recebe um bônus de +10." (p42)
//
// O EXEMPLO TRABALHADO é o caso de baixo, e ele separa duas leituras da mesma
// frase: "dobra o bônus" podia ser o total do ALVO — e aí Luta, Força e arma
// dobrariam junto — ou a PARCELA da Fúria. O livro responde com números: 5 PM
// gastos dão +10, e não o dobro do ataque inteiro.
func TestTheTitanicFuryDoublesTheFuryParcelAndNothingElse(t *testing.T) {
	world := BookRuleset(primeBook(t))
	furiaLigada := map[string]bool{FlagGroupID("class.barbaro.furia"): true}
	ataqueDe := func(ch Character, ligados map[string]bool) int {
		efeitos := resolveInWorld(world.ActiveItemsFor(ch), ligados)
		return StatFor(efeitos, ModifierTarget{K: "attack", Scope: RageScope}).Total
	}
	barbaro := func(level int) Character {
		return Character{
			Level: level, Strength: 4,
			Classes: []CharacterClass{{ClassName: "Bárbaro", Level: level}},
		}
	}

	// SEM DEGRAU: o +2 da base (p41) dobrado é +4.
	semTitanica := ataqueDe(barbaro(19), furiaLigada)
	comTitanica := ataqueDe(barbaro(20), furiaLigada)
	if semTitanica != 2 {
		t.Fatalf("o bárbaro de 19º tem +%d de ataque em fúria, e a p41 dá +2 — "+
			"a bancada mediu outra coisa", semTitanica)
	}
	if comTitanica != 4 {
		t.Errorf("o bárbaro de 20º tem +%d de ataque em fúria, e a Fúria Titânica "+
			"dobra o +2 da base: +4", comTitanica)
	}

	// O EXEMPLO DO LIVRO: 5 PM gastos são a base mais três degraus, e o degrau
	// pago mora num efeito ativo com a chave do PODER — é a parcela que a
	// Titânica dobra. +5 vira +10, e não o dobro do ataque inteiro.
	comDegrau := barbaro(20)
	comDegrau.ActiveEffects = []ActiveEffectRow{{
		CatalogID: "class.barbaro.furia", Scope: "scene",
		Modifiers: effectModifiers(`[{"target":{"k":"attack","scope":"rage"},"amount":5,"bonusType":"morale"}]`),
	}}
	if got := ataqueDe(comDegrau, furiaLigada); got != 10 {
		t.Errorf("com 5 PM gastos o ataque ficou em +%d, e o exemplo da p42 dá +10", got)
	}

	// E NADA ALÉM DA FÚRIA: o +1 de outra fonte no MESMO alvo entra uma vez só. Um
	// fator que multiplicasse o total do alvo daria +6.
	comOutraFonte := barbaro(20)
	comOutraFonte.ActiveEffects = []ActiveEffectRow{{
		CatalogID: "outra-fonte", Scope: "scene",
		Modifiers: effectModifiers(`[{"target":{"k":"attack","scope":"rage"},"amount":1,"bonusType":"untyped"}]`),
	}}
	if got := ataqueDe(comOutraFonte, furiaLigada); got != 5 {
		t.Errorf("com +1 de outra fonte o ataque em fúria ficou em +%d, e só a parcela da Fúria "+
			"dobra: 2x2 + 1 = +5", got)
	}

	// Com a fúria DESLIGADA, a Titânica não dá nada.
	semFuria := ataqueDe(barbaro(20), map[string]bool{})
	if semFuria != 0 {
		t.Errorf("fora da fúria o bárbaro de 20º tem +%d de bônus de ataque, e a "+
			"Titânica só vale \"quando usa Fúria\" (p42)", semFuria)
	}
}
