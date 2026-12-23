package character

import (
	"context"

	"t20engine/app"
	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// UsePower gasta um uso de um poder instantâneo: cobra o PM, soma o contador, grava o que o poder concede e cobra
// da vez a ação que ele pede — a Marca da Presa custa movimento (p50). O poder que DÁ movimento (a ajuda do
// escudeiro, p54) pergunta antes se a vez o recebe, e o acende na mesma transação; o PV que o uso custou vai à
// faixa da mesa, também nela.
//
// Os `choice.Steps` são os degraus A MAIS que o jogador pagou, no poder que os vende — a Marca da Presa (p50)
// troca o dado pela linha seguinte da tabela a cada um. Zero no poder que não vende degrau.
//
//	err := cmds.UsePower(ctx, who, 7, "class.cacador.marca-da-presa", sheet.UseChoice{Steps: 1})
func (cmds Commands) UsePower(ctx context.Context, who app.Caller, characterID int64, powerID string, choice sheet.UseChoice) error {
	return cmds.decideOnTheTurn(ctx, who, characterID, "usar o poder "+powerID,
		func(d *sheet.Decision, dto *sheet.CharacterDTO) (onTheTable, error) {
			// A FICHA VEM ANTES DO PREÇO: a ação do poder é a de quem o usa, e um item empunhado a muda
			// (`book.ActivationHeld`).
			spec := book.ActivationOf(powerID, "")
			cost := engine.ActionFree
			if spec != nil {
				cost = sheet.ActivationCost(*spec, *dto)
			}
			var hpPaid *SpellCast
			charges, err := cmds.costsTheTurn(ctx, characterID, engine.TurnCharge{
				Action: cost, GivesMovement: spec != nil && spec.GivesMovement,
			}, func() (err error) {
				hpPaid, err = cmds.usePower(d, dto, spec, powerID, choice)
				return err
			})
			if err != nil || hpPaid == nil {
				return charges, err
			}
			return cmds.recordsTheRoll(charges, characterID, hpPaid.TableRoll(dto.Name, characterID, dto.OwnerID)), nil
		})
}

// usePower decide o uso, e devolve o custo em PV rolado, para a faixa da mesa o informar (`dieRoller.theHPCost`);
// nil quando o uso não custa PV. O livro confere (`sheet.UseAskedOf`), o dado rola o PV, e a decisão grava
// (`sheet.Decision.SpendTheUse`); a declaração não rola nada.
func (cmds Commands) usePower(
	d *sheet.Decision, dto *sheet.CharacterDTO, spec *book.Activation, powerID string, choice sheet.UseChoice,
) (*SpellCast, error) {
	asked, err := sheet.UseAskedOf(*dto, spec, powerID, choice)
	if err != nil {
		return nil, err
	}
	if asked.Declaration != "" {
		return nil, d.SpendTheUse(dto, asked, nil)
	}
	hpPaid, err := cmds.rollDie.theHPCost(asked.Spec, choice.HPTold)
	if err != nil {
		return nil, err
	}
	var hpLost *int
	if hpPaid != nil {
		hpLost = &hpPaid.Parts[0].Total
	}
	return hpPaid, d.SpendTheUse(dto, asked, hpLost)
}
