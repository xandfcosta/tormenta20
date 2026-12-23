package api

import (
	"context"
	"slices"
	"strings"
	"testing"
)

// A ROTA DA CLASSE só escolhe o CAMINHO: outro nome no lugar dele é recusado, e não gravado como se fosse o caminho.
func TestTheClassRouteOnlyChoosesThePath(t *testing.T) {
	f, id := arcanista(t)

	refusal := powerCommand(t, f, id, "classe/Arcanista/escola/mago", "")
	if !strings.Contains(refusal, "não é uma escolha de classe") {
		t.Errorf("a escolha \"escola\" do arcanista não foi recusada como escolha de classe: %q", refusal)
	}
	var classChoices string
	if err := f.s.pools.Writes.QueryRowContext(context.Background(),
		`SELECT classChoices FROM characters WHERE id = ?`, id).Scan(&classChoices); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(classChoices, "mago") {
		t.Errorf("a escolha recusada foi gravada como caminho: %s", classChoices)
	}
}

// A VARIANTE de uma habilidade de raça é EXCLUSIVA: a fonte elemental do golem (p27) é uma só, e escolher a água
// tira o fogo.
func TestTheRaceVariantReplacesItsSibling(t *testing.T) {
	f := newSceneFixture(t)
	golem := seedCharacter(t, f.s, f.player, "Fornalha")
	seedRaca(t, f.s, golem, "golem")

	for _, variant := range []string{"golem-fonte-fogo", "golem-fonte-agua"} {
		if refusal := powerCommand(t, f, golem, "variante/"+variant, ""); refusal != "" {
			t.Fatalf("escolher %s foi recusado: %q", variant, refusal)
		}
	}
	var choices string
	if err := f.s.pools.Writes.QueryRowContext(context.Background(),
		`SELECT raceAbilityChoices FROM characters WHERE id = ?`, golem).Scan(&choices); err != nil {
		t.Fatal(err)
	}
	if choices != `["golem-fonte-agua"]` {
		t.Errorf("as variantes do golem ficaram %s, e deviam ser só a água, que tirou o fogo", choices)
	}
}

// OS PODERES CONCEDIDOS DE DUAS FICHAS não se pisam: a linha nova ganha o id da tabela, e não o que a decisão deu a
// ela enquanto decidia, que seria o mesmo nas duas.
func TestTwoSheetsKeepTheirOwnGrantedPowers(t *testing.T) {
	f := newSceneFixture(t)
	other := seedCharacter(t, f.s, f.player, "Outra")
	grantPowers(t, f, f.charID, "dom-da-verdade")
	grantPowers(t, f, other, "coragem-total")

	for id, want := range map[int64][]string{f.charID: {"dom-da-verdade"}, other: {"coragem-total"}} {
		got, err := f.s.fixtureWrites().ListCharacterGrantedPowers(context.Background(), id)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("a ficha %d tem os poderes concedidos %v (%v), e devia ter %v", id, got, err, want)
		}
	}
}
