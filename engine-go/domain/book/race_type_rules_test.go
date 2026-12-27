package book

import "testing"

// O TIPO DE CRIATURA das raças (ALE-469), com o vocabulário do bestiário.
// Sete raças jogáveis declaram tipo próprio no livro ("Você é uma criatura do
// tipo…", p24-31); as outras são humanoides. A Memória Póstuma (p29) escolhe
// entre as humanoides (ALE-504).
func TestEveryRaceHasACreatureType(t *testing.T) {
	exceptions := map[string]string{
		"lefou": "monstro", "golem": "construto", "medusa": "monstro", "osteon": "morto-vivo",
		"silfide": "espirito", "suraggel": "espirito", "trog": "monstro",
	}
	measured := 0
	for key, race := range RaceTraitsByKey() {
		if key != race.ID {
			continue // o índice também é por nome
		}
		measured++
		want, special := exceptions[race.ID]
		if !special {
			want = "humanoide"
		}
		delete(exceptions, race.ID)
		if race.Type != want {
			t.Errorf("%s é %s no livro (p24-31), e o catálogo diz %q", race.ID, want, race.Type)
		}
	}
	for id, kind := range exceptions {
		t.Errorf("%s é %s no livro (p24-31), e nenhuma raça do catálogo tem esse id", id, kind)
	}
	if measured < 17 {
		t.Fatalf("mediu %d raças, e o livro tem 17", measured)
	}
}
