package campaign

import (
	"context"
	"fmt"

	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// recordCampaignFacts grava os fatos que um comando decidiu sobre a campanha. Fora de comando ela recusa, porque o
// fato sairia num commit e a projeção em outro; e a campanha sem linha do tempo também, porque toda campanha começa
// ao abrir ou, se é de antes do diário, na gênese do boot.
func recordCampaignFacts(ctx context.Context, q *sqlcgen.Queries, campaignID int64, facts ...campaignFact) error {
	if len(facts) == 0 {
		return nil
	}
	noTimeline := func() (journal.Fact, error) {
		return nil, fmt.Errorf("a campanha %d não tem linha do tempo, e o fato %s só se grava depois de ela abrir "+
			"ou da gênese do boot", campaignID, facts[0].FactKind())
	}
	recorded := make([]journal.Fact, len(facts))
	for i, fact := range facts {
		recorded[i] = fact
	}
	return appendToCampaign(ctx, q, campaignID, noTimeline, recorded...)
}

// appendToCampaign é a ÚNICA gravação na linha do tempo da campanha, como o funil da ficha: grava os fatos, projeta
// nas tabelas os que mudam linhas, aplica cada um à campanha que o comando guardou e, ao cruzar um múltiplo do
// `portraitEvery`, grava o retrato, que sai da campanha REFEITA e não das tabelas.
func appendToCampaign(
	ctx context.Context, q *sqlcgen.Queries, campaignID int64, onEmpty func() (journal.Fact, error),
	facts ...journal.Fact,
) error {
	conn, open := journal.OpenTx(ctx)
	if !open {
		return fmt.Errorf("o fato %s da campanha %d pede um comando aberto (journal.GestureTx.Do)",
			facts[0].FactKind(), campaignID)
	}
	timeline := journal.CampaignTimeline(campaignID)
	state, kept := journal.KeptInGesture[*CampaignState](ctx, rebuiltCampaignKey(campaignID))
	before := int64(0)
	if kept {
		before = state.Position
	} else {
		var err error
		if before, err = journal.FactsIn(ctx, q, timeline); err != nil {
			return err
		}
	}
	recordedAt, err := journal.Append(ctx, q, timeline, onEmpty, facts...)
	if err != nil {
		return err
	}
	for _, fact := range facts {
		changed, projects := fact.(campaignFact)
		if !projects {
			continue
		}
		if err := db.CampaignRows.Write(ctx, conn, changed.rowChanges(campaignID, recordedAt)...); err != nil {
			return fmt.Errorf("projetar o fato %s na campanha %d: %w", fact.FactKind(), campaignID, err)
		}
	}
	if kept {
		if err := state.follow(recordedAt, facts...); err != nil {
			return err
		}
	}
	if (before+int64(len(facts)))/portraitEvery == before/portraitEvery {
		return nil
	}
	if state, err = loadCampaignState(ctx, q, campaignID); err != nil {
		return err
	}
	portrait := CampaignPortrait{Rows: state.Snapshot()}
	if recordedAt, err = journal.Append(ctx, q, timeline, onEmpty, portrait); err != nil {
		return err
	}
	return state.follow(recordedAt, portrait)
}

// RecordMissingGeneses grava a gênese de toda campanha que ainda não tem linha do tempo — as de antes do diário —,
// cada uma no seu comando. Roda no boot; a campanha que já tem uma não é tocada, então rodar de novo não grava nada.
func (cmds Commands) RecordMissingGeneses(ctx context.Context) error {
	ids, err := cmds.gestureTx.Queries(ctx).ListCampaignIDsWithoutTimeline(ctx)
	if err != nil {
		return fmt.Errorf("listar as campanhas sem linha do tempo: %w", err)
	}
	for _, id := range ids {
		if err := cmds.gestureTx.Do(ctx, "gravar a gênese da campanha", func(ctx context.Context) error {
			return RecordCampaignGenesis(ctx, cmds.gestureTx.Queries(ctx), id)
		}); err != nil {
			return err
		}
	}
	return nil
}

// recordOpened grava a abertura da campanha: o comando que a abriu já escreveu a linha, e o fato leva a campanha
// inteira lida de volta pela mesma transação.
func recordOpened(ctx context.Context, q *sqlcgen.Queries, campaignID int64) error {
	return recordTheStart(ctx, q, campaignID, func(rows []db.Row) journal.Fact { return CampaignOpened{Rows: rows} })
}

// RecordCampaignGenesis grava a gênese da campanha que existia antes do diário: a campanha inteira como está, lida
// pela transação do comando. Quem a chama é o boot (`Commands.RecordMissingGeneses`), uma vez por campanha sem
// linha do tempo.
func RecordCampaignGenesis(ctx context.Context, q *sqlcgen.Queries, campaignID int64) error {
	return recordTheStart(ctx, q, campaignID, func(rows []db.Row) journal.Fact { return CampaignGenesis{Rows: rows} })
}

func recordTheStart(
	ctx context.Context, q *sqlcgen.Queries, campaignID int64, start func([]db.Row) journal.Fact,
) error {
	recorded, err := journal.FactsIn(ctx, q, journal.CampaignTimeline(campaignID))
	if err != nil {
		return err
	}
	if recorded != 0 {
		return fmt.Errorf("a campanha %d já tem %d fatos, e a abertura ou a gênese só se grava como o primeiro",
			campaignID, recorded)
	}
	conn, open := journal.OpenTx(ctx)
	if !open {
		return fmt.Errorf("o começo da campanha %d pede um comando aberto (journal.GestureTx.Do)", campaignID)
	}
	rows, err := db.CampaignRows.Rows(ctx, conn, campaignID)
	if err != nil {
		return err
	}
	return appendToCampaign(ctx, q, campaignID, func() (journal.Fact, error) { return start(rows), nil })
}
