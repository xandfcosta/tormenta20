package transcript

import "testing"

// Toda magia que traz parceiro pergunta por ele do jeito que o livro o descreve; a que entrar no catálogo sem linha aqui
// falha com o nome dela.
func TestEverySpellPartnerIsPickedTheWayTheBookAsks(t *testing.T) {
	want := map[string]PartnerPicking{
		"aliado-animal":         PickedByType,    // p178
		"animar-objetos":        PickedByCount,   // p179
		"conjurar-elemental":    PickedByVariety, // p185
		"despertar-consciencia": PickedByType,    // p190
		"montaria-arcana":       PickedByType,    // p199
		"servo-morto-vivo":      PickedByAugment, // p206
	}
	for _, spell := range Spells {
		if spell.Partner == nil {
			continue
		}
		picking, listed := want[spell.ID]
		if !listed {
			t.Errorf("%s traz parceiro e não está nesta lista: diga como o livro pergunta por ele", spell.ID)
			continue
		}
		if got := spell.Partner.PickedBy(); got != picking {
			t.Errorf("%s pergunta pelo jeito %d; want %d", spell.ID, got, picking)
		}
		delete(want, spell.ID)
	}
	for id := range want {
		t.Errorf("%s devia trazer parceiro, e não traz", id)
	}
}
