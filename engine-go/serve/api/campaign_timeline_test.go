package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"testing"

	"t20engine/app/campaign"
	"t20engine/infra/db"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// assertCampaignRebuildsToItsTables refaz a campanha da linha do tempo inteira e a compara com as tabelas dela: a
// projeção e a campanha refeita são a mesma coisa, ou um fato gravou o que não diz.
func assertCampaignRebuildsToItsTables(t *testing.T, s *Server, campaignID int64) []string {
	t.Helper()
	ctx := context.Background()
	recorded, err := journal.TimelineOf(ctx, s.fixtureWrites(), journal.CampaignTimeline(campaignID))
	if err != nil {
		t.Fatal(err)
	}
	rebuilt := campaign.CampaignState{}
	var kinds []string
	for _, fact := range recorded {
		decoded, err := campaign.DecodeCampaignFact(fact.Kind, fact.Payload)
		if err != nil {
			t.Fatal(err)
		}
		if err := campaign.ApplyCampaignFact(&rebuilt, decoded, fact.RecordedAt); err != nil {
			t.Fatalf("refazer o fato %d (%s) da campanha %d: %v", fact.Position, fact.Kind, campaignID, err)
		}
		kinds = append(kinds, fact.Kind)
	}
	rows, err := db.CampaignRows.Rows(ctx, s.pools.Writes, campaignID)
	if err != nil {
		t.Fatal(err)
	}
	projected := db.RowState{}
	if err := projected.Start(rows); err != nil {
		t.Fatal(err)
	}
	got, _ := json.Marshal(rebuilt.Snapshot())
	want, _ := json.Marshal(projected.Snapshot())
	if string(got) != string(want) {
		t.Errorf("a campanha %d refeita dos fatos %v não é a das tabelas:\nrefeita: %s\ntabelas: %s",
			campaignID, kinds, got, want)
	}
	return kinds
}

// A CAMPANHA DE ANTES DO DIÁRIO ganha a gênese no BOOT, uma vez, com tudo o que as tabelas dela têm — também o
// silêncio, que não tem chave primária.
func TestTheCampaignFromBeforeTheJournalGetsItsGenesisAtBoot(t *testing.T) {
	f := newSceneFixture(t)
	ctx := context.Background()
	if _, err := f.s.fixtureWrites().CreateCampaignCreature(ctx, sqlcgen.CreateCampaignCreatureParams{
		Campaignid: f.campaignID, Name: "Goblin", Block: `{"nd":"1/4"}`, Createdat: dbvalue.NowISO(),
		Updatedat: dbvalue.NowISO(),
	}); err != nil {
		t.Fatal(err)
	}
	seedCampaignSilence(t, f.s, f.campaignID, sql.NullInt64{}, "a")
	seedCampaignSilence(t, f.s, f.campaignID, sql.NullInt64{}, "b")

	for range 2 {
		if err := f.s.RecordMissingGeneses(ctx); err != nil {
			t.Fatal(err)
		}
	}
	kinds := assertCampaignRebuildsToItsTables(t, f.s, f.campaignID)
	if !slices.Equal(kinds, []string{"campaign-genesis"}) {
		t.Fatalf("a linha do tempo da campanha antiga ficou %v", kinds)
	}
}
