package campaign

import (
	"context"
	"fmt"

	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/events"
)

// A REGRA E A MELHORIA SÃO PASSOS DA CONTA, e não escrita na ficha. O poder que a regra deixou de emprestar e a
// melhoria que o mestre apagou ficam guardados na ficha e param de somar: o motor só soma o concedido que a ficha
// pode ter agora (`engine.Ruleset`), e a melhoria fora da mesa soma zero. Por isso o comando da campanha grava só o
// fato dela, e a ficha recalculada diz o resto (ADR 0014). O que ele grava junto é o CARIMBO das fichas da mesa:
// a regra muda a conta delas sem tocar na linha, e o carimbo é a versão que a mesa compara para reler a ficha
// aberta.

// tableSheets são as fichas da mesa, lidas antes da transação que as carimba.
func (cmds Commands) tableSheets(ctx context.Context, campaignID int64) ([]int64, error) {
	members, err := cmds.gestureTx.Queries(ctx).ListMembers(ctx, campaignID)
	if err != nil {
		return nil, fmt.Errorf("ler a mesa %d: %w", campaignID, err)
	}
	sheets := make([]int64, 0, len(members))
	for _, member := range members {
		sheets = append(sheets, member.Characterid)
	}
	return sheets, nil
}

// stampSheets carimba as fichas, dentro do comando de quem chama.
func (cmds Commands) stampSheets(ctx context.Context, sheets []int64) error {
	stamp := dbvalue.NowISO()
	for _, characterID := range sheets {
		if err := cmds.gestureTx.Queries(ctx).TouchCharacter(ctx,
			sqlcgen.TouchCharacterParams{UpdatedAt: stamp, ID: characterID}); err != nil {
			return fmt.Errorf("carimbar a ficha %d: %w", characterID, err)
		}
	}
	return nil
}

// recordAndStamp grava os fatos decididos sobre a campanha refeita e carimba as fichas da mesa num commit só, e
// publica o evento depois dele. É a transação inteira dos comandos de regra: o que decide veio antes.
func (cmds Commands) recordAndStamp(
	ctx context.Context, which string, campaign *CampaignState, sheets []int64, changed events.Event,
	facts ...campaignFact,
) error {
	err := cmds.gestureTx.Do(ctx, which, func(ctx context.Context) error {
		if err := recordCampaignFacts(ctx, cmds.gestureTx.Queries(ctx), campaign, facts...); err != nil {
			return err
		}
		return cmds.stampSheets(ctx, sheets)
	})
	return cmds.announced(ctx, err, changed)
}
