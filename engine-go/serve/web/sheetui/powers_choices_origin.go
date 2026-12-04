package sheetui

import (
	"slices"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
)

// A ORIGEM NO ESCOLHER: os benefícios, um interruptor cada, e o poder que um benefício
// marcado deixa escolher ("um poder de combate a sua escolha", p91).

// originChoiceCard são os benefícios da origem, com o teto de dois.
type originChoiceCard struct {
	Name    string
	Options []filterOption
	Chosen  []string
	// Ceiling é quantos benefícios a origem cobra (`originBenefitCeiling`).
	Ceiling int
	Left    int
}

// originPickChoice é o poder que um benefício marcado da origem deixa escolher: os poderes
// gerais do tipo dele, e o escolhido.
type originPickChoice struct {
	BenefitID string
	Name      string
	// Label é o rótulo da lista: "Poderes de combate", ou o rótulo da escolha do poder único.
	Label string
	// Path é a rota que grava a opção, sem ela: a do poder escolhido no benefício, ou a da escolha de um poder.
	Path   string
	Picker pickerChoice
}

// originChoice monta o cartão da origem.
func originChoice(dto sheet.CharacterDTO) *originChoiceCard {
	origin, found := book.Origins()[dto.Origin]
	if !found {
		return nil
	}
	chosen := sheet.UnmarshalStrings(dto.OriginChoices)
	ceiling := originBenefitCeiling(origin)
	card := &originChoiceCard{
		Name: origin.Name, Chosen: chosen,
		Ceiling: ceiling, Left: ceiling - len(chosen),
	}
	for _, b := range sheet.OriginBenefitsOf(origin) {
		card.Options = append(card.Options, filterOption{
			Value: b.ID, Label: b.Name, Active: contemTraco(chosen, b.ID),
		})
	}
	return card
}

// originPicksOf monta um seletor por benefício marcado que deixa escolher um poder, com os
// poderes gerais do tipo dele.
func originPicksOf(dto sheet.CharacterDTO) []originPickChoice {
	var out []originPickChoice
	for _, pick := range sheet.OriginPowerPicks(dto) {
		choice := originPickChoice{
			BenefitID: pick.Benefit.ID, Name: pick.Benefit.Name, Label: "Poderes de " + pick.Benefit.PowerPick,
			Path:   "/poderes/origem/" + pick.Benefit.ID + "/poder/",
			Picker: pickerChoice{Chosen: pick.Chosen},
		}
		for _, power := range sheet.GeneralPowersOfKind(pick.Benefit.PowerPick) {
			choice.Picker.Options = append(choice.Picker.Options, filterOption{
				Value: power.ID, Label: power.Name, Active: power.ID == pick.Chosen,
			})
		}
		out = append(out, choice)
	}
	if unique := uniqueChoiceOf(dto); unique != nil {
		out = append(out, *unique)
	}
	return out
}

// uniqueChoiceOf é o passo da escolha do poder único marcado da origem — a perícia do animal do Amigo Especial
// (p85) —, que se grava pela rota da escolha de um poder.
func uniqueChoiceOf(dto sheet.CharacterDTO) *originPickChoice {
	origin, found := book.Origins()[dto.Origin]
	unique := origin.UniquePower
	if !found || unique.Choice == nil || !slices.Contains(sheet.UnmarshalStrings(dto.OriginChoices), unique.ID) {
		return nil
	}
	chosen := ""
	if picks := sheet.PowerPicks(dto.PowerChoices)[unique.ID]; len(picks) > 0 {
		chosen = picks[0]
	}
	choice := &originPickChoice{
		BenefitID: unique.ID, Name: unique.Name, Label: unique.Choice.Label,
		Path: "/poderes/escolha/" + unique.ID + "/", Picker: pickerChoice{Chosen: chosen},
	}
	for _, o := range unique.Choice.Offered() {
		choice.Picker.Options = append(choice.Picker.Options, filterOption{Value: o.ID, Label: o.Name, Active: o.ID == chosen})
	}
	return choice
}
