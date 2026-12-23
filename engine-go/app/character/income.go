package character

import (
	"context"
	"fmt"

	"t20engine/app"
	"t20engine/domain/book"
	"t20engine/domain/sheet"
)

// IncomeOf é a renda que o gesto Receber do poder soma ao dinheiro desta ficha: a do verbete vezes o nível na classe
// que o dá. Zero quando o poder não tem renda.
//
//	character.IncomeOf(dto, *book.ActivationOf("class.cavaleiro.titulo", "")) // 200 no 10º nível de cavaleiro
func IncomeOf(dto sheet.CharacterDTO, spec book.Activation) int {
	return spec.IncomePerLevel * sheet.ClassPowerLevel(dto, spec.ID)
}

// ReceiveTheIncome soma ao dinheiro a renda do poder (o Título, p55 e p80). Não há contador: quem diz que uma aventura
// começou é a mesa, como no Antigo Mestre. A conta é daqui, e não do botão, para quem recebe não dizer quanto.
//
//	err := commands.ReceiveTheIncome(ctx, who, 7, "class.cavaleiro.titulo")
func (cmds Commands) ReceiveTheIncome(ctx context.Context, who app.Caller, characterID int64, powerID string) error {
	spec := book.ActivationOf(powerID, "")
	if spec == nil || spec.IncomePerLevel == 0 {
		return fmt.Errorf("o poder %q não tem renda a receber", powerID)
	}
	return cmds.decideOnSheet(ctx, who, characterID, "receber a renda",
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			if !sheet.OwnsActivation(*dto, *spec) {
				return fmt.Errorf("%s: o personagem não tem este poder", spec.Name)
			}
			return decision.ChangeMoney("receber", float64(IncomeOf(*dto, *spec)))
		})
}
