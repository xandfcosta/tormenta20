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

// Só a linha AUSENTE quer dizer "sem herói nesta mesa". O caso é o do admin, que lê as campanhas sem passar pela
// tabela dos sentados.
func TestTheCampaignListRefusesWhenTheHeroCannotBeRead(t *testing.T) {
	for _, table := range []string{"campaign_members", "character_level_choices"} {
		t.Run(table, func(t *testing.T) {
			s := newTestServer(t)
			owner := seedUser(t, s, "dono@t.com")
			seedMember(t, s, seedCampaign(t, s, owner), seedCharacterAtLevel(t, s, owner, "Guerreiro", "Guerreiro", 3, 14, 12))
			who := app.Caller{ID: owner, IsAdmin: true}
			seen, err := s.campaignReads().Visible(context.Background(), who)
			if err != nil || len(seen) != 1 || seen[0].Character == nil {
				t.Fatalf("o controle: a lista devia trazer a mesa com o herói, e deu %+v (%v)", seen, err)
			}
			hideTable(t, s, table)

			if seen, err := s.campaignReads().Visible(context.Background(), who); err == nil {
				t.Errorf("a lista saiu com o herói %+v, sem conseguir ler a %s", seen[0].Character, table)
			}
		})
	}
}
