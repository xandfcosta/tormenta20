package library

import (
	"slices"
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/search"
)

func everyEntry(t *testing.T) []Entry {
	t.Helper()
	var all []Entry
	for _, collection := range Collections {
		all = append(all, collection.Entries...)
	}
	if len(all) == 0 {
		t.Fatal("o catálogo de imagens prontas está vazio")
	}
	return all
}

// Toda imagem pronta é achável, tem nome para a busca, grupo para a lista, e autor e licença para o crédito.
func TestEveryReadyPictureIsFoundAndCredited(t *testing.T) {
	seen := map[string]bool{}
	for _, entry := range everyEntry(t) {
		if entry.Name == "" || entry.Author == "" || entry.Licence.Name == "" || entry.Licence.Address == "" {
			t.Errorf("a imagem %q está sem nome, autor ou licença: %+v", entry.ID, entry)
		}
		if !slices.Contains(Groups, entry.Group) {
			t.Errorf("a imagem %q é do grupo %+v, que a Biblioteca não mostra", entry.ID, entry.Group)
		}
		if seen[entry.ID] {
			t.Errorf("duas imagens têm o id %q", entry.ID)
		}
		seen[entry.ID] = true
	}
}

// O verbete citado por uma imagem existe, e nem ele nem um nome é de duas do mesmo feitio: a segunda nunca apareceria.
func TestNoTwoReadyPicturesClaimTheSameName(t *testing.T) {
	type claim struct {
		glyph bool
		name  string
	}
	claimed := map[claim]string{}
	take := func(entry Entry, name string) {
		key := claim{entry.Pose == Glyph, search.Fold(name)}
		if other := claimed[key]; other != "" && other != entry.ID {
			t.Errorf("o nome %q é de %q e de %q", name, other, entry.ID)
		}
		claimed[key] = entry.ID
	}
	for _, entry := range everyEntry(t) {
		take(entry, entry.Name)
		for _, id := range entry.Monsters {
			monster := book.EntryByID(id)
			if monster == nil {
				t.Errorf("a imagem %q cita a criatura %q, que não está no bestiário", entry.ID, id)
				continue
			}
			take(entry, monster.Name)
		}
	}
}

func TestTheReadyPictureFollowsTheWrittenName(t *testing.T) {
	for name, want := range map[string]string{
		"Goblin Salteador": "allen/goblin", "goblin": "allen/goblin", "Urso-Coruja": "allen/urso-coruja",
		"Bau": "wesnoth/bau", "Vampiro": "vampiro", "Dragão Jovem": "dragao",
	} {
		if got := Named(name); got == nil || got.ID != want {
			t.Errorf("%q ficou com a imagem %+v, e era %q", name, got, want)
		}
	}
	// O vampiro rebatizado não aparece como vampiro: a mesa descobriria quem ele é.
	if got := Named("Conde Strauss"); got != nil {
		t.Errorf("um nome sem imagem recebeu a de %q", got.Name)
	}
}

func TestTheCreditsNameEveryReadyPicture(t *testing.T) {
	for _, collection := range Collections {
		named := 0
		for _, credit := range collection.Credits() {
			named += len(credit.Names)
		}
		if named != len(collection.Entries) {
			t.Errorf("os créditos de %s citam %d imagens de %d", collection.Name, named, len(collection.Entries))
		}
	}
}
