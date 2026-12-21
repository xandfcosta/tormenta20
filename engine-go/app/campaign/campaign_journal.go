package campaign

import (
	"context"
	"fmt"

	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// recordCampaignFacts grava os fatos que um comando decidiu sobre `decidedOn`, a campanha refeita: se a linha do
// tempo andou desde então, ela recusa (`journal.ErrTimelineMoved`), e o `decideOnCampaign` decide de novo. Fora de
// comando ela recusa, porque o fato sairia num commit e a projeção em outro.
func recordCampaignFacts(ctx context.Context, q *sqlcgen.Queries, decidedOn *CampaignState, facts ...campaignFact) error {
	return campaignRecorder.Record(ctx, q, decidedOn, asJournalFacts(facts)...)
}

// recordCampaignFactsWithoutReading grava o fato que não depende do que a campanha tem — a passagem de campanhas
// de quem sai —, sem conferir posição. A campanha sem linha do tempo recusa, porque toda campanha começa ao abrir
// ou, se é de antes do diário, na gênese do boot.
func recordCampaignFactsWithoutReading(
	ctx context.Context, q *sqlcgen.Queries, campaignID int64, facts ...campaignFact,
) error {
	return campaignRecorder.RecordWithoutReading(ctx, q, campaignID, asJournalFacts(facts)...)
}

func asJournalFacts(facts []campaignFact) []journal.Fact {
	recorded := make([]journal.Fact, len(facts))
	for i, fact := range facts {
		recorded[i] = fact
	}
	return recorded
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

// recordTheStart grava o primeiro fato da campanha, com a campanha inteira lida das tabelas pela transação do
// comando.
func recordTheStart(
	ctx context.Context, q *sqlcgen.Queries, campaignID int64, start func([]db.Row) journal.Fact,
) error {
	return campaignRecorder.Start(ctx, q, campaignID, func() (journal.Fact, error) {
		conn, open := journal.OpenTx(ctx)
		if !open {
			return nil, fmt.Errorf("o começo da campanha %d pede um comando aberto (journal.GestureTx.Do)", campaignID)
		}
		rows, err := db.CampaignRows.Rows(ctx, conn, campaignID)
		if err != nil {
			return nil, err
		}
		return start(rows), nil
	})
}
