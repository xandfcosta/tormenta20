package sheetui

import (
	"testing"

	"t20engine/domain/engine"
)

// A PARCELA DO DANO TROCADO DIZ O ATRIBUTO QUE A CARTA TROUXE (ALE-672). A licença do catálogo aceita qualquer
// atributo; a tela não pode supor a Inteligência do Armeiro (p68).
func TestTheSwappedDamageRowNamesTheAttributeTheCardCarries(t *testing.T) {
	card := engine.WeaponCard{Skill: "Luta", AttributeDamage: 3, DamageBonus: 3,
		DamageSwapAttribute: "wisdom", DamageSwapNote: "Exemplo: Sabedoria no lugar de Força"}
	if _, terms := weaponSumTerms(card); len(terms) == 0 || terms[0].Label != "Sabedoria" || terms[0].Note != card.DamageSwapNote {
		t.Errorf("a conta do dano trocado pela Sabedoria não diz Sabedoria com a frase da licença: %+v", terms)
	}
}
