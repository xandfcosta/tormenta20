package character

import (
	"context"

	"t20engine/app"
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
			attrs := sheet.AttributesOfSheet(*dto)
			if err := attrs.Set(key, int64(value)); err != nil {
				return err
			}
			projected := *dto
			attrs.Spread(&projected)
			if sheet.HasExpertiseChoice(dto.PowerChoices) ||
				sheet.HasRaceAbilityPicks(dto.RaceAttributeChoices, dto.SecondaryRaceChoices) {
				if refused := sheet.ChangeKeepsChosenExpertises(*dto, attrs.Spread); refused != nil {
					return refused
				}
			}
			if err := decision.SetAttributes(attrs); err != nil {
				return err
			}
			return decision.FollowMaximumChange(*dto, projected)
		})
}
