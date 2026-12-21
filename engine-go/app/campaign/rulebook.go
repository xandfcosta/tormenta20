package campaign

import (
	"context"
	"fmt"

	"t20engine/app"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// AS REGRAS DA CAMPANHA: as regras opcionais desligadas, as regras da mesa e as melhorias da
// mesa — o que muda a conta das fichas de uma campanha sem tocar na linha delas (ver o GLOSSARY.md). Toda
// gravação aqui carimba as fichas da campanha no mesmo commit e devolve as carimbadas; o poder que a regra deixa
// de emprestar fica na ficha e para de somar (ver `tableSheets`). Só o mestre da campanha grava: a trava é o
// `ownedCampaign`, a mesma do ciclo, e ela e toda recusa vêm antes da transação (ADR 0014).

// announced publica o ato quando a gravação deu certo, e devolve o erro dela. A Mesa só se redesenha
// quando um evento avisa: a gravação que não publica deixa a tela parada (o
// `TestEveryWriteTheTableShowsPublishesItsEvent` a acusa).
func (cmds Commands) announced(ctx context.Context, err error, ev events.Event) error {
	if err == nil {
		journal.Publish(ctx, cmds.bus, ev)
	}
	return err
}

// IgnoredRules são as regras opcionais que o mestre DESLIGOU nesta campanha.
//
// Devolve fatia vazia e nunca nula: `null` e `[]` chegam diferentes no JSON e
// quem lê teria de tratar os dois.
func (reads Reads) IgnoredRules(ctx context.Context, campaignID int64) []string {
	ignored, err := reads.gestureTx.Queries(ctx).ListIgnoredRulesForCampaign(ctx, campaignID)
	if err != nil || ignored == nil {
		return []string{}
	}
	return ignored
}

// SaveIgnoredRules troca o conjunto INTEIRO, e carimba as fichas da mesa no mesmo gesto:
// a carga muda a CONTA de cada uma sem tocar na linha dela, e o carimbo é o que faz a ficha aberta na Mesa se
// reler. Devolve as fichas carimbadas, para quem chama avisá-las.
//
// Substituição e não delta de propósito — o conjunto é pequeno e fechado, e
// mandar o estado final faz a operação ser idempotente. Um delta reenviado
// alternaria a regra duas vezes, que é exatamente o que um clique repetido numa
// conexão ruim produz.
func (cmds Commands) SaveIgnoredRules(
	ctx context.Context, who app.Caller, campaignID int64, rules []string,
) ([]int64, error) {
	var sheets []int64
	err := cmds.decideOnCampaign(ctx, who, campaignID, func(campaign *CampaignState) (err error) {
		if sheets, err = cmds.tableSheets(ctx, campaignID); err != nil {
			return err
		}
		// A carga muda a ficha de cada um da campanha, e quem está com a Mesa aberta só sabe pelo evento.
		return cmds.recordAndStamp(ctx, "ligar a regra opcional", campaign, sheets,
			events.OptionalRulesChanged{CampaignID: campaignID}, OptionalRulesSet{Ignored: rules})
	})
	if err != nil {
		return nil, fmt.Errorf("desligar as regras %v na campanha %d: %w", rules, campaignID, err)
	}
	return sheets, nil
}
