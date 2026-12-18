package campaign

import (
	"context"
	"fmt"

	"t20engine/app"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// Rulebook são as REGRAS DA CAMPANHA: as regras opcionais desligadas, as regras da mesa e as melhorias da
// mesa — o que muda a conta das fichas de uma campanha sem tocar na linha delas (ver o GLOSSARY.md). Toda
// gravação aqui carimba as fichas da campanha no mesmo gesto e devolve as carimbadas, e a regra que deixa de
// emprestar um poder o tira da ficha no mesmo commit. Só o mestre da campanha grava: a trava é o
// `OwnedCampaign`, a mesma do ciclo.

// announced publica o ato quando a gravação deu certo, e devolve o erro dela. A Mesa só se redesenha
// quando um evento avisa: a gravação que não publica deixa a tela parada (o
// `TestEveryWriteTheTableShowsPublishesItsEvent` a acusa).
func (rb Commands) announced(ctx context.Context, err error, ev events.Event) error {
	if err == nil {
		journal.Publish(ctx, rb.bus, ev)
	}
	return err
}

// IgnoredRules são as regras opcionais que o mestre DESLIGOU nesta campanha.
//
// Devolve fatia vazia e nunca nula: `null` e `[]` chegam diferentes no JSON e
// quem lê teria de tratar os dois.
func (rb Reads) IgnoredRules(ctx context.Context, campaignID int64) []string {
	ignored, err := rb.gestureTx.Queries(ctx).ListIgnoredRulesForCampaign(ctx, campaignID)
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
func (rb Commands) SaveIgnoredRules(
	ctx context.Context, who app.Caller, campaignID int64, rules []string,
) ([]int64, error) {
	var stamped []int64
	err := rb.gestureTx.Do(ctx, "ligar a regra opcional", func(ctx context.Context) error {
		if err := rb.replaceIgnoredRules(ctx, who, campaignID, rules); err != nil {
			return err
		}
		var err error
		stamped, err = rb.stampTableSheets(ctx, campaignID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return stamped, nil
}

func (rb Commands) replaceIgnoredRules(ctx context.Context, who app.Caller, campaignID int64, rules []string) error {
	if _, err := rb.access.OwnedCampaign(ctx, who, campaignID); err != nil {
		return err
	}
	if err := recordCampaignFacts(ctx, rb.gestureTx.Queries(ctx), campaignID,
		OptionalRulesSet{Ignored: rules}); err != nil {
		return fmt.Errorf("desligar as regras %v na campanha %d: %w", rules, campaignID, err)
	}
	// A carga muda a ficha de cada um da campanha, e quem está com a Mesa aberta só sabe pelo evento.
	journal.Publish(ctx, rb.bus, events.OptionalRulesChanged{CampaignID: campaignID})
	return nil
}
