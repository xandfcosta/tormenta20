package sheet

import (
	"slices"
	"strings"
	"testing"
)

const (
	raspao, reflex, crusher = "class.guerreiro.golpe-de-raspao", "class.guerreiro.ataque-reflexo", "class.guerreiro.destruidor"
	magicArt                = "class.bardo.arte-magica"
)

// warriorBard é o Guerreiro 4 / Bardo 3: as vagas do guerreiro são dos níveis 2 a 4, e as do bardo, 6 e 7.
func warriorBard(choices ...LevelChoiceDTO) CharacterDTO {
	dto := CharacterDTO{Classes: []ClassDTO{{ClassName: "Guerreiro", Level: 4}, {ClassName: "Bardo", Level: 3}}}
	rows := []LevelChoiceDTO{}
	for i, class := range []string{"Guerreiro", "Guerreiro", "Guerreiro", "Guerreiro", "Bardo", "Bardo", "Bardo"} {
		rows = append(rows, LevelChoiceDTO{ID: int64(i + 1), Level: int64(i + 1), Kind: LevelKindClass, Ref: class})
	}
	for i, choice := range choices {
		choice.ID = int64(100 + i)
		rows = append(rows, choice)
	}
	return WithLevelChoices(dto, rows)
}

func chosenPower(ref string, level int64) LevelChoiceDTO {
	return LevelChoiceDTO{Kind: LevelKindPower, Ref: ref, Level: level}
}

func placedLevels(dto CharacterDTO, ref string) []int64 {
	levels := []int64{}
	for _, row := range PlanLevelRows(dto) {
		if row.Ref == ref && (row.Kind == LevelKindPower || row.Kind == LevelKindPick) {
			levels = append(levels, row.Level)
		}
	}
	return levels
}

// O poder de classe entra num nível DA classe (p33): o do bardo não aparece num nível de guerreiro, de antes de o
// personagem ser bardo.
func TestAClassPowerIsPlacedOnALevelOfItsClass(t *testing.T) {
	for name, tc := range map[string]struct {
		dto  CharacterDTO
		want map[string][]int64
	}{
		"o do bardo, com o guerreiro vazio": {warriorBard(chosenPower(magicArt, 0)), map[string][]int64{magicArt: {6}}},
		"o geral, na vaga mais baixa":       {warriorBard(chosenPower("esquiva", 0)), map[string][]int64{"esquiva": {2}}},
		"o geral cede o nível ao da classe": {
			warriorBard(chosenPower("esquiva", 2), chosenPower(raspao, 3), chosenPower(reflex, 4), chosenPower(crusher, 0)),
			map[string][]int64{crusher: {2}, "esquiva": {6}, raspao: {3}, reflex: {4}},
		},
		"o geral com escolha leva a escolha junto": {
			warriorBard(chosenPower("foco-em-pericia", 2), LevelChoiceDTO{Kind: LevelKindPick, Ref: "foco-em-pericia", Pick: "Luta", Level: 2},
				chosenPower(raspao, 3), chosenPower(reflex, 4), chosenPower(crusher, 0)),
			map[string][]int64{crusher: {2}, "foco-em-pericia": {6, 6}},
		},
		"o gravado num nível de outra classe fica": {warriorBard(chosenPower(magicArt, 2)), map[string][]int64{magicArt: {2}}},
	} {
		t.Run(name, func(t *testing.T) {
			for ref, want := range tc.want {
				if got := placedLevels(tc.dto, ref); !slices.Equal(got, want) {
					t.Errorf("%s ficou em %v; want %v", ref, got, want)
				}
			}
			placed := WithLevelChoices(tc.dto, PlanLevelRows(tc.dto))
			for ref := range tc.want {
				if again, once := placedLevels(placed, ref), placedLevels(tc.dto, ref); !slices.Equal(again, once) {
					t.Errorf("situar de novo levou %s de %v para %v", ref, once, again)
				}
			}
		})
	}
}

// Um geral que outro exige não sai para depois dele: quem cede o nível é o que ninguém pede.
func TestAPowerAnotherOneAsksForDoesNotGiveItsLevel(t *testing.T) {
	dto := warriorBard(chosenPower("ataque-poderoso", 2), chosenPower("trespassar", 3), chosenPower(raspao, 4), chosenPower(reflex, 0))
	if needs := prerequisitesOf("trespassar"); len(needs) == 0 {
		t.Fatal("o Trespassar não pede poder nenhum: o caso não prova nada")
	}
	if got := placedLevels(dto, "ataque-poderoso"); !slices.Equal(got, []int64{2}) {
		t.Errorf("o Ataque Poderoso foi para %v; want o 2º, antes do Trespassar", got)
	}
	if got := placedLevels(dto, reflex); !slices.Equal(got, []int64{3}) {
		t.Errorf("o Ataque Reflexo ficou em %v; want o 3º, que o Trespassar cedeu", got)
	}
}

// A vaga de uma classe não serve ao poder de outra (p33, decisão do dono); o geral cabe em qualquer uma.
func TestThePowersOfAClassFitOnlyItsOwnSlots(t *testing.T) {
	fourth := chosenPower("class.guerreiro.ambidestria", 0)
	err := chosenFitPowers(warriorBard(chosenPower(raspao, 2), chosenPower(reflex, 3), chosenPower(crusher, 4), fourth))
	if err == nil || !strings.Contains(err.Error(), "4 poderes de Guerreiro") || !strings.Contains(err.Error(), "3 vagas") {
		t.Errorf("o quarto poder de guerreiro: %v; want a recusa com a conta da classe", err)
	}
	if err := chosenFitPowers(warriorBard(chosenPower(raspao, 2), chosenPower(reflex, 3), chosenPower(crusher, 4), chosenPower("esquiva", 0))); err != nil {
		t.Errorf("o geral na vaga do bardo: %v", err)
	}
}
