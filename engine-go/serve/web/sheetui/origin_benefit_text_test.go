package sheetui

import (
	"fmt"
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
)

// TODO BENEFÍCIO QUE É PODER DIZ O QUE FAZ no Escolher: escolher entre Atraente, Sortudo e Torcida só pelo nome é escolher por
// nome decorado. O que a origem dá pelo nome traz o texto e a página do poder, que é onde a regra está. A perícia só diz que é
// perícia: o nome dela já é o texto.
func TestEveryOriginBenefitSaysWhatItDoes(t *testing.T) {
	named := map[string]book.GeneralPower{}
	for _, power := range book.GeneralPowers() {
		named[power.Name] = power
	}
	skills, powers, tormenta := 0, 0, 0
	for _, origin := range book.Origins() {
		for _, option := range originChoice(sheet.CharacterDTO{Origin: origin.ID, OriginChoices: "[]"}).Options {
			if option.Kind == "Perícia" {
				skills++
				if option.Detail != "" {
					t.Errorf("%s, %s: a perícia não precisa de texto, e diz %q", origin.Name, option.Label, option.Detail)
				}
				continue
			}
			powers++
			if option.Detail == "" {
				t.Errorf("%s, %s (%s): o benefício não diz o que faz", origin.Name, option.Label, option.Kind)
			}
			if option.Label == "Poder da Tormenta (escolha)" {
				tormenta++
				if option.Kind != "Poder da Tormenta" {
					t.Errorf("%s: a escolha de poder da Tormenta saiu como %q", origin.Name, option.Kind)
				}
			}
			power, isNamed := named[option.Label]
			if isNamed && (option.Detail != power.Description || option.Kind != fmt.Sprintf("Poder geral · p%d", power.BookPage)) {
				t.Errorf("%s, %s: saiu %q com o texto %q, e devia ser o do poder, na p%d",
					origin.Name, option.Label, option.Kind, option.Detail, power.BookPage)
			}
			if option.Value == origin.UniquePower.ID && option.Kind != fmt.Sprintf("Poder da origem · p%d", origin.BookPage) {
				t.Errorf("%s, %s: o poder único da origem saiu como %q", origin.Name, option.Label, option.Kind)
			}
		}
	}
	if skills == 0 || powers == 0 || tormenta == 0 {
		t.Fatalf("o teste não mediu os três tipos: %d perícias, %d poderes e %d escolhas da Tormenta", skills, powers, tormenta)
	}
}
