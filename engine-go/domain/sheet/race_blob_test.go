package sheet

import (
	"slices"
	"testing"

	"t20engine/domain/engine"
)

// O blob de escolhas da raça que a ficha grava é o que o motor lê: a distribuição de atributo, a
// ascendência e a escolha de habilidade, cada uma sem apagar as outras. As chaves moram num tipo só.
func TestTheRaceBlobTheSheetWritesIsTheOneTheEngineReads(t *testing.T) {
	dto := CharacterDTO{Races: []RaceDTO{{Race: "lefou"}}, RaceAttributeChoices: "{}", SecondaryRaceChoices: "[]"}
	blob, err := WithFloatingPicks(dto.RaceAttributeChoices, []string{"strength", "dexterity", "constitution"})
	if err != nil {
		t.Fatal(err)
	}
	if blob, err = WithAncestry(blob, "aggelus"); err != nil {
		t.Fatal(err)
	}
	dto.RaceAttributeChoices = blob
	if err := WithRaceAbilityPick(&dto, "lefou-deformidade", "Furtividade"); err != nil {
		t.Fatal(err)
	}

	read := engine.ParseRaceChoice(dto.RaceAttributeChoices)
	if !slices.Equal(read.FloatingPicks, []string{"strength", "dexterity", "constitution"}) {
		t.Errorf("a distribuição saiu %v do blob %s", read.FloatingPicks, dto.RaceAttributeChoices)
	}
	if read.Ancestry != "aggelus" {
		t.Errorf("a ascendência saiu %q do blob %s", read.Ancestry, dto.RaceAttributeChoices)
	}
	if !slices.Equal(read.AbilityPicks["lefou-deformidade"], []string{"Furtividade"}) {
		t.Errorf("a escolha da Deformidade saiu %v do blob %s", read.AbilityPicks, dto.RaceAttributeChoices)
	}
}

// Na raça SECUNDÁRIA a escolha vai para a entrada dela no `secondaryRaceChoices`, que guarda o nome da raça
// e a distribuição dela junto: regravar a entrada não pode perder nenhum dos dois.
func TestTheSecondaryRacePickLandsInItsOwnEntry(t *testing.T) {
	dto := CharacterDTO{
		Races:                []RaceDTO{{Race: "humano"}, {Race: "lefou"}},
		RaceAttributeChoices: "{}",
		SecondaryRaceChoices: `[{"race":"lefou","floatingPicks":["wisdom"]}]`,
	}
	if err := WithRaceAbilityPick(&dto, "lefou-deformidade", "Furtividade"); err != nil {
		t.Fatal(err)
	}
	entries := engine.ParseSecondaryRaceChoices(dto.SecondaryRaceChoices)
	if len(entries) != 1 || entries[0].Race != "lefou" || !slices.Equal(entries[0].FloatingPicks, []string{"wisdom"}) {
		t.Fatalf("a entrada do lefou saiu %s", dto.SecondaryRaceChoices)
	}
	if !slices.Equal(entries[0].AbilityPicks["lefou-deformidade"], []string{"Furtividade"}) {
		t.Errorf("a escolha da Deformidade não chegou à entrada do lefou: %s", dto.SecondaryRaceChoices)
	}
	if dto.RaceAttributeChoices != "{}" {
		t.Errorf("a escolha da secundária escreveu no blob da primária: %s", dto.RaceAttributeChoices)
	}
}
