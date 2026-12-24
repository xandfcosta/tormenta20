package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"t20engine/app"
	"t20engine/app/campaign"
	"t20engine/domain/board"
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

// recordCampaignGenesisOf grava a gênese da campanha semeada crua, como o boot grava a da campanha de antes do
// diário.
func recordCampaignGenesisOf(t *testing.T, s *Server, campaignID int64) {
	t.Helper()
	err := s.gestureTx.Do(context.Background(), "gravar a gênese da campanha", func(ctx context.Context) error {
		return campaign.RecordCampaignGenesis(ctx, s.gestureTx.Queries(ctx), campaignID)
	})
	if err != nil {
		t.Fatalf("gravar a gênese da campanha %d: %v", campaignID, err)
	}
}

// restartCampaignTimelineOf recomeça a linha do tempo da campanha pela gênese dela como está agora. É só para o
// arranjo que não passa por comando — o estado que nenhum comando grava, e o `seedMember`, que senta sem as travas
// do `Seat` —; o resto da campanha a bancada monta pelos comandos, e a linha do tempo nasce dos fatos deles.
func restartCampaignTimelineOf(t *testing.T, s *Server, campaignID int64) {
	t.Helper()
	if _, err := s.pools.Writes.Exec(`DELETE FROM facts WHERE campaignId = ?`, campaignID); err != nil {
		t.Fatalf("tirar do diário a montagem da campanha %d: %v", campaignID, err)
	}
	recordCampaignGenesisOf(t, s, campaignID)
}

// A CAMPANHA DE ANTES DO DIÁRIO ganha a gênese no BOOT, uma vez, com tudo o que as tabelas dela têm.
func TestTheCampaignFromBeforeTheJournalGetsItsGenesisAtBoot(t *testing.T) {
	f := newSceneFixture(t)
	ctx := context.Background()
	if _, err := f.s.fixtureWrites().CreateCampaignCreature(ctx, sqlcgen.CreateCampaignCreatureParams{
		Campaignid: f.campaignID, Name: "Goblin", Block: `{"nd":"1/4"}`, Createdat: dbvalue.NowISO(),
		Updatedat: dbvalue.NowISO(),
	}); err != nil {
		t.Fatal(err)
	}
	// A bancada semeia a campanha já com a gênese; sem ela, a campanha é a de antes do diário.
	if _, err := f.s.pools.Writes.Exec(`DELETE FROM facts WHERE campaignId = ?`, f.campaignID); err != nil {
		t.Fatal(err)
	}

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

// TODO COMANDO DA CAMPANHA GRAVA O FATO QUE EXPLICA O QUE ELE MUDOU: depois de renomear, cunhar o convite, mexer no
// elenco, nas regras opcionais, nas regras e nas melhorias da mesa e sentar um personagem, a campanha refeita da
// linha do tempo é a mesma das tabelas, e cada comando deixou o fato dele.
func TestEveryCampaignCommandRecordsTheFactThatRebuildsIt(t *testing.T) {
	f := newSceneFixture(t)
	ctx := context.Background()
	gm := app.Caller{ID: f.gm}
	if err := f.s.campaignCommands().Rename(ctx, gm, f.campaignID, "Ruínas", "A mesa de sábado"); err != nil {
		t.Fatal(err)
	}
	invite, err := f.s.campaignCommands().RotateInvite(ctx, gm, f.campaignID)
	if err != nil {
		t.Fatal(err)
	}
	cast := f.s.campaignCommands()
	npc, err := cast.SaveNPC(ctx, gm, f.campaignID, "Goblin", aBookBlock(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := cast.RewriteNPC(ctx, gm, f.campaignID, npc, "Goblin chefe", aBookBlock(t)); err != nil {
		t.Fatal(err)
	}
	_, recordClone, err := cast.CloneNPC(ctx, gm, f.campaignID, npc, "Goblin sentinela")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.s.gestureTx.Do(ctx, "copiar o npc", recordClone); err != nil {
		t.Fatal(err)
	}
	if _, err := cast.EraseNPC(ctx, gm, f.campaignID, npc); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.campaignCommands().SaveIgnoredRules(ctx, gm, f.campaignID, []string{"carga"}); err != nil {
		t.Fatal(err)
	}
	savesRule(t, f, `{"table_rule_name":"Tauron","table_rule_scope":"mesa","table_rule_count":1,"table_rule_kind_1":"devotion","table_rule_value_1":"tauron","table_rule_effect":"powers-of","table_rule_god":"arsenal"}`)
	rule, _, _ := theOnlyRule(t, f)
	savesRule(t, f, fmt.Sprintf(`{"table_rule_id":%q,"table_rule_name":"Tauron","table_rule_scope":"mesa","table_rule_count":1,"table_rule_kind_1":"devotion","table_rule_value_1":"tauron","table_rule_effect":"powers-of","table_rule_god":"khalmyr"}`, rule))
	f.requests(t, f.gm, http.MethodPost, rulesURL(f, "/"+rule+"/ligar"), "")
	f.requests(t, f.gm, http.MethodPost, rulesURL(f, "/"+rule+"/excluir"), "")
	improvement := createsImprovement(t, f, improvementSignals("Runa", "apparel", "expertise", "Luta", 1))
	f.requests(t, f.gm, http.MethodPost, improvementsURL(f, "/"+improvement+"/excluir"), "")
	seatOwnHero(t, f.s, seedUser(t, f.s, "convidada@t.com"), f.campaignID, "Convidada", invite)

	kinds := assertCampaignRebuildsToItsTables(t, f.s, f.campaignID)
	for _, want := range []string{"campaign-renamed", "invite-rotated", "npc-added", "npc-rewritten", "npc-erased",
		"optional-rules-set", "table-rule-added", "table-rule-rewritten", "table-rule-flipped", "table-rule-removed",
		"table-improvement-added", "table-improvement-removed", "character-seated"} {
		if !slices.Contains(kinds, want) {
			t.Errorf("a linha do tempo da campanha não tem o fato %s: %v", want, kinds)
		}
	}
}

// O ACERVO DE LUGARES É DA CAMPANHA, e grava o fato dele: criar, montar no rascunho, guardar ao encerrar a aba e
// apagar deixam a campanha refeita igual às tabelas.
func TestThePlacesOfTheCampaignRecordTheFactThatRebuildsThem(t *testing.T) {
	s, campaignID, sessionID := mesaComTaverna(t)
	ctx := context.Background()
	places, saved := s.campaignCommands(), s.campaignReads()
	crypt, err := places.CreatePlace(ctx, masterOf(t, s, campaignID), campaignID, "Cripta", "stone")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := places.EditPlace(ctx, masterOf(t, s, campaignID), campaignID, crypt.ID, func(b *board.BoardState) error {
		b.Tokens = append(b.Tokens, board.BoardToken{Label: "Zumbi", X: 1, Y: 1, Footprint: 1})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := archivesPlace(ctx, s, masterOf(t, s, campaignID), campaignID, boardRead(s.boards.Get(ctx, sessionID, defaultTab))); err != nil {
			t.Fatal(err)
		}
	}
	if err := places.RemovePlace(ctx, masterOf(t, s, campaignID), campaignID, crypt.ID); err != nil {
		t.Fatal(err)
	}

	kinds := assertCampaignRebuildsToItsTables(t, s, campaignID)
	for _, want := range []string{"place-created", "place-scene-saved", "place-removed"} {
		if !slices.Contains(kinds, want) {
			t.Errorf("a linha do tempo da campanha não tem o fato %s: %v", want, kinds)
		}
	}
	if saved := saved.Places(ctx, campaignID); len(saved) != 1 || saved[0].Name != "Taverna do Javali" {
		t.Errorf("guardar a mesma cena duas vezes devia deixar UMA taverna no acervo, e ficou %+v", saved)
	}
}
