package api

import (
	"context"
	"testing"

	"t20engine/app"
	"t20engine/app/character"
)

// A LEITURA QUE FALHA NÃO É RESPOSTA. Nos dois casos abaixo o erro virava um dado plausível — "nenhuma regra
// desligada", "sem herói nesta mesa" —, e a tela e o comando seguiam em frente sobre ele sem ninguém saber.

func hideTable(t *testing.T, s *Server, table string) {
	t.Helper()
	if _, err := s.pools.Writes.Exec("ALTER TABLE " + table + " RENAME TO " + table + "_hidden"); err != nil {
		t.Fatalf("esconder a tabela %s: %v", table, err)
	}
}

func TestTheSheetRefusesWhenTheOptionalRulesCannotBeRead(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t.com")
	sheetID := seedCharacterAtLevel(t, s, owner, "Guerreiro", "Guerreiro", 3, 14, 12)
	seedMember(t, s, seedCampaign(t, s, owner), sheetID)
	ctx := context.Background()
	row, err := s.fixtureWrites().GetCharacter(ctx, sheetID)
	if err != nil {
		t.Fatalf("ler a linha da ficha %d: %v", sheetID, err)
	}
	damageOf := func() (hp int) {
		t.Helper()
		if err := s.pools.Writes.QueryRow("SELECT COALESCE(SUM(hpDamage), 0) FROM character_damage WHERE characterId = ?",
			sheetID).Scan(&hp); err != nil {
			t.Fatalf("ler o dano gravado: %v", err)
		}
		return hp
	}
	before := damageOf()
	hideTable(t, s, "campaign_ignored_rules")

	if _, err := character.LoadSheet(ctx, s.fixtureWrites(), s.catalogs, row); err == nil {
		t.Error("a tela montou a ficha sem saber quais regras a mesa desligou")
	}
	if err := s.characterCommands().TouchVital(ctx, app.Caller{ID: owner}, sheetID, "pv", -2); err == nil {
		t.Error("o comando decidiu e gravou sem saber quais regras a mesa desligou")
	}
	if after := damageOf(); after != before {
		t.Errorf("o comando recusado gravou o dano: foi de %d para %d", before, after)
	}
}
