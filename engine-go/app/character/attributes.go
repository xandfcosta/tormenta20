package character

import (
	"context"
	"fmt"
	"slices"

	"t20engine/app"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// SetAttribute grava o valor livre de um atributo.
//
// A escolha é livre (p17), e a única recusa é a Inteligência que ficaria abaixo das perícias escolhidas no
// Especialista (p73). A Constituição mexe no PV máximo: o máximo é derivado e o atual é `máximo − dano`,
// então o teto se move sozinho, e quem chega a 0 ou menos cai (p236) pela mesma regra da queda de nível
// (`sheet.Decision.FollowMaximumChange`).
//
// Os outros cinco atributos saem da ficha refeita, e não da linha que a tela leu: a tela lê antes, e outra aba
// pode ter mudado um deles no meio.
//
//	err := commands.SetAttribute(ctx, who, 7, "constitution", 3)
func (cmds Commands) SetAttribute(ctx context.Context, who app.Caller, characterID int64, key string, value int) error {
	return cmds.decideOnSheet(ctx, who, characterID, "gravar o atributo",
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			if !slices.Contains(engine.AttributeKeys, key) {
				return fmt.Errorf("atributo %q não existe: são os seis do livro", key)
			}
			spread := map[string]int64{
				"strength": dto.Strength, "dexterity": dto.Dexterity, "constitution": dto.Constitution,
				"intelligence": dto.Intelligence, "wisdom": dto.Wisdom, "charisma": dto.Charisma,
			}
			spread[key] = int64(value)
			withSpread := func(d *sheet.CharacterDTO) {
				d.Strength, d.Dexterity, d.Constitution = spread["strength"], spread["dexterity"], spread["constitution"]
				d.Intelligence, d.Wisdom, d.Charisma = spread["intelligence"], spread["wisdom"], spread["charisma"]
			}
			if sheet.HasExpertiseChoice(dto.PowerChoices) ||
				sheet.HasRaceAbilityPicks(dto.RaceAttributeChoices, dto.SecondaryRaceChoices) {
				if refused := sheet.ChangeKeepsChosenExpertises(*dto, withSpread); refused != nil {
					return refused
				}
			}
			if err := decision.SetAttributes(sheet.AttributesSet{
				Strength: spread["strength"], Dexterity: spread["dexterity"], Constitution: spread["constitution"],
				Intelligence: spread["intelligence"], Wisdom: spread["wisdom"], Charisma: spread["charisma"],
			}); err != nil {
				return err
			}
			projected := *dto
			withSpread(&projected)
			return decision.FollowMaximumChange(*dto, projected)
		})
}
