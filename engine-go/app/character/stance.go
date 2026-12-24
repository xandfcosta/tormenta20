package character

import (
	"context"

	"t20engine/app"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// AS POSTURAS.
//
// Entrar em Fúria não é uma escrita: a irmã do grupo cai, o PM sai, o pagamento é registrado, os condicionais da
// postura sobem e as CONCESSÕES dela (a reserva de PV temporários da Alma de Bronze, p41) se aplicam. O registro
// do pagamento existe para SAIR não devolver PM — é para isso que a tabela `character_stances` serve.
//
// TUDO NUMA DECISÃO SÓ, com a vez cobrada na mesma transação: o que falha no meio desfaz a entrada inteira — a
// concessão que falha leva junto o PM e a postura —, porque uma ação é um commit (ver "O diário" em
// docs/infra.md). Houve uma regra contrária, a da concessão aplicada depois do commit para não derrubar a postura
// paga; ela valia enquanto cada escrita tinha a sua transação, e caiu com o gesto único.

// EnterStance entra numa postura com os degraus escolhidos, e cobra da vez a ação que ela pede: livre na Fúria
// (p40), padrão na Inspiração (p44), movimento nas Posturas de Combate (p54).
//
//	err := cmds.EnterStance(ctx, who, 7, "class.barbaro.furia", 1)
func (cmds Commands) EnterStance(ctx context.Context, who app.Caller, characterID int64, powerID string, steps int) error {
	return cmds.decideOnTheTurn(ctx, who, characterID, "entrar na postura "+powerID,
		func(d *sheet.Decision, dto *sheet.CharacterDTO) (onTheTable, error) {
			return cmds.costsTheTurn(ctx, characterID, engine.TurnCharge{Action: sheet.StanceActionCost(powerID, *dto)}, withoutRoll(func() error {
				return d.AssumeStance(dto, powerID, steps)
			}))
		})
}
