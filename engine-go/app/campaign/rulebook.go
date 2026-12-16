package campaign

import (
	"context"
	"fmt"

	"t20engine/app"
	"t20engine/app/session"
	"t20engine/domain/engine"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// Rulebook são as REGRAS DA CAMPANHA: as regras opcionais desligadas, as regras da mesa e as melhorias da
// mesa — o que muda a conta das fichas de uma campanha sem tocar na linha delas (ver o GLOSSARY.md). Toda
// gravação aqui carimba as fichas da campanha no mesmo gesto e devolve as carimbadas, e a regra que deixa de
// emprestar um poder o tira da ficha no mesmo commit. Só o mestre da campanha grava: a trava é o
// `OwnedCampaign`, a mesma do ciclo.
type Rulebook struct {
	gestureTx journal.GestureTx
	access    session.Access
	// catalogs é o catálogo de AGORA, perguntado a cada gesto e não guardado: ele pode ser trocado depois de as
	// regras nascerem. A regra da mesa o pede para ler o que cada ficha escolhe sob o próprio deus.
	catalogs func() *engine.Catalogs
	// bus leva o ATO a quem está na Mesa: o fluxo dela só se redesenha quando um evento avisa.
	bus *events.Bus
}

func NewRulebook(
	gestureTx journal.GestureTx, lock session.Access, catalogs func() *engine.Catalogs, bus *events.Bus,
) Rulebook {
	return Rulebook{gestureTx: gestureTx, access: lock, catalogs: catalogs, bus: bus}
}

// announced publica o ato quando a gravação deu certo, e devolve o erro dela. A Mesa só se redesenha
// quando um evento avisa: a gravação que não publica deixa a tela parada (o
// `TestEveryWriteTheTableShowsPublishesItsEvent` a acusa).
func (rb Rulebook) announced(ctx context.Context, err error, ev events.Event) error {
	if err == nil {
		journal.Publish(ctx, rb.bus, ev)
	}
	return err
}

// IgnoredRules são as regras opcionais que o mestre DESLIGOU nesta campanha.
//
// Devolve fatia vazia e nunca nula: `null` e `[]` chegam diferentes no JSON e
// quem lê teria de tratar os dois.
func (rb Rulebook) IgnoredRules(ctx context.Context, campaignID int64) []string {
	ignored, err := rb.gestureTx.Queries(ctx).ListIgnoredRulesForCampaign(ctx, campaignID)
	if err != nil || ignored == nil {
		return []string{}
	}
	return ignored
}

// SaveIgnoredRules troca o conjunto INTEIRO, limpa e reinsere, e carimba as fichas da mesa no mesmo gesto:
// a carga muda a CONTA de cada uma sem tocar na linha dela, e o carimbo é o que faz a ficha aberta na Mesa se
// reler. Devolve as fichas carimbadas, para quem chama avisá-las.
//
// Substituição e não delta de propósito — o conjunto é pequeno e fechado, e
// mandar o estado final faz a operação ser idempotente. Um delta reenviado
// alternaria a regra duas vezes, que é exatamente o que um clique repetido numa
// conexão ruim produz.
func (rb Rulebook) SaveIgnoredRules(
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

func (rb Rulebook) replaceIgnoredRules(ctx context.Context, who app.Caller, campaignID int64, rules []string) error {
	if _, err := rb.access.OwnedCampaign(ctx, who, campaignID); err != nil {
		return err
	}
	if err := rb.gestureTx.Queries(ctx).ClearIgnoredRulesForCampaign(ctx, campaignID); err != nil {
		return fmt.Errorf("limpar as regras ignoradas da campanha %d: %w", campaignID, err)
	}
	now := dbvalue.NowISO()
	for _, rule := range rules {
		if err := rb.gestureTx.Queries(ctx).IgnoreRuleInCampaign(ctx, sqlcgen.IgnoreRuleInCampaignParams{
			Campaignid: campaignID, Rule: rule, Updatedat: now,
		}); err != nil {
			return fmt.Errorf("desligar a regra %q na campanha %d: %w", rule, campaignID, err)
		}
	}
	// A carga muda a ficha de cada um da campanha, e quem está com a Mesa aberta só sabe pelo evento.
	journal.Publish(ctx, rb.bus, events.OptionalRulesChanged{CampaignID: campaignID})
	return nil
}
