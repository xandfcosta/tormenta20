package book

import (
	"slices"
	"testing"
)

// O BESTIÁRIO ORDENA PELO ND E, NO EMPATE, PELO NOME COMO SE LÊ EM PORTUGUÊS: o mestre procura o nível de ameaça
// primeiro, e "Águia" vem antes de "Bandido". Pela ordem dos bytes o acento a mandaria para o fim da lista.
func TestTheBestiaryOrdersByChallengeAndThenByName(t *testing.T) {
	sorted := FilterCreatures([]Entry{
		{Name: "Zumbi", ND: 1}, {Name: "Dragão", ND: 12}, {Name: "Bandido", ND: 1}, {Name: "Águia", ND: 1},
	}, CreatureFilter{NDMin: CRMin, NDMax: CRMax})

	var names []string
	for _, entry := range sorted {
		names = append(names, entry.Name)
	}
	if want := []string{"Águia", "Bandido", "Zumbi", "Dragão"}; !slices.Equal(names, want) {
		t.Errorf("a ordem saiu %v, queria %v", names, want)
	}
}
