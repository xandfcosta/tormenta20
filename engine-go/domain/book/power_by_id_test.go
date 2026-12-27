package book

import (
	"testing"

	"t20engine/domain/catalog/transcript"
)

// Quem guarda um id de poder não sabe de que catálogo ele veio, e o que falta num deles sai cru na ficha de alguém.
func TestEveryPowerOfTheBookIsFoundByItsID(t *testing.T) {
	seen := map[string]string{}
	expect := func(from, id, name string) {
		t.Helper()
		if other, taken := seen[id]; taken {
			t.Errorf("%s: o id é de dois catálogos, %s e %s", id, other, from)
		}
		seen[id] = from
		if power, found := PowerByID(id); !found || power.Name != name {
			t.Errorf("%s (%s): saiu %q, e devia ser %q", id, from, power.Name, name)
		}
	}
	for id, power := range ClassPowers() {
		expect("classe", id, power.Name)
	}
	for id, power := range GeneralPowers() {
		expect("geral", id, power.Name)
	}
	for _, power := range transcript.GrantedPowers {
		expect("concedido", power.ID, power.Name)
	}
	for _, origin := range Origins() {
		if origin.UniquePower.ID != "" {
			expect("origem", origin.UniquePower.ID, origin.UniquePower.Name)
		}
	}
	if _, found := PowerByID("nao-existe"); found {
		t.Error("um id fora do livro achou um poder")
	}
}
