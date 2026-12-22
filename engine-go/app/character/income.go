package character

import (
	"context"
	"fmt"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// IncomeOf é a renda que o gesto Receber do poder soma ao dinheiro desta ficha: a do verbete vezes o nível na classe
// que o dá. Zero quando o poder não tem renda.
//
//	character.IncomeOf(dto, *book.ActivationOf("class.cavaleiro.titulo", "")) // 200 no 10º nível de cavaleiro
func IncomeOf(dto sheet.CharacterDTO, spec book.Activation) int {
	return spec.IncomePerLevel * ClassPowerLevel(dto, spec.ID)
}

// ReceiveTheIncome soma ao dinheiro a renda do poder (o Título, p55 e p80). Não há contador: quem diz que uma aventura
// começou é a mesa, como no Antigo Mestre. A conta é daqui, e não do botão, para quem recebe não dizer quanto.
func (p Plays) ReceiveTheIncome(ctx context.Context, row sqlcgen.Character, dto sheet.CharacterDTO, powerID string) error {
	spec := book.ActivationOf(powerID, "")
	if spec == nil || spec.IncomePerLevel == 0 {
		return fmt.Errorf("o poder %q não tem renda a receber", powerID)
	}
	if !sheet.OwnsActivation(dto, *spec) {
		return fmt.Errorf("%s: o personagem não tem este poder", spec.Name)
	}
	income := float64(IncomeOf(dto, *spec))
	return p.decideInTx(ctx, "receber a renda", row.ID, func(d *sheet.Decision) error { return d.ChangeMoney("receber", income) })
}
