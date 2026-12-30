package library

import (
	"testing"

	"t20engine/domain/book"
)

// Toda silhueta é achável, tem nome para a busca e autor para o crédito, que a licença dela exige.
func TestEverySilhouetteHasANameAndAnAuthor(t *testing.T) {
	seen := map[string]bool{}
	for _, entry := range Entries {
		if entry.Name == "" || entry.Author == "" || (entry.Kind != Creature && entry.Kind != Object) {
			t.Errorf("a silhueta %q está incompleta: %+v", entry.ID, entry)
		}
		if seen[entry.ID] {
			t.Errorf("duas silhuetas têm o id %q", entry.ID)
		}
		seen[entry.ID] = true
	}
	if len(seen) == 0 {
		t.Fatal("a lista de silhuetas está vazia")
	}
}

// O verbete citado por uma silhueta existe, e nenhum é citado por duas: a segunda nunca apareceria.
func TestEverySilhouetteNamesRealMonsters(t *testing.T) {
	claimed := map[string]string{}
	for _, entry := range Entries {
		for _, id := range entry.Monsters {
			if book.EntryByID(id) == nil {
				t.Errorf("a silhueta %q cita a criatura %q, que não está no bestiário", entry.ID, id)
			}
			if other := claimed[id]; other != "" {
				t.Errorf("a criatura %q está em %q e em %q", id, other, entry.ID)
			}
			claimed[id] = entry.ID
		}
	}
}

func TestTheSilhouetteFollowsTheWrittenName(t *testing.T) {
	for name, want := range map[string]string{
		"Goblin Salteador": "goblin", "goblin": "goblin", "Bau": "bau", "Vampiro": "vampiro",
	} {
		if got := Named(name); got == nil || got.ID != want {
			t.Errorf("%q ficou com a silhueta %+v, e era %q", name, got, want)
		}
	}
	// O vampiro rebatizado não aparece como vampiro: a mesa descobriria quem ele é.
	if got := Named("Conde Strauss"); got != nil {
		t.Errorf("um nome sem silhueta recebeu a de %q", got.Name)
	}
}

func TestTheCreditsNameEverySilhouette(t *testing.T) {
	named := 0
	for _, credit := range Credits() {
		named += len(credit.Names)
	}
	if named != len(Entries) {
		t.Errorf("os créditos citam %d silhuetas de %d", named, len(Entries))
	}
}
