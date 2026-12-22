package api

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"t20engine/app"
	"t20engine/app/campaign"
	"t20engine/domain/creature"
	"t20engine/domain/engine"
	"t20engine/infra/db/dbvalue"
)

// A BANCADA DA CAMPANHA: o caso monta a campanha pelos comandos do mestre, como a tela, para a linha do tempo dela
// nascer dos fatos que o app grava. O que fica cru aqui é o que nenhum comando grava, e o ajudante diz por quê.

// masterOf é o mestre da campanha como quem pede: o comando da campanha confere o dono dentro da transação, e o
// caso que só quer gravar passa por ele como a cena passaria.
func masterOf(t *testing.T, s *Server, campaignID int64) app.Caller {
	t.Helper()
	c, err := s.fixtureWrites().GetCampaign(context.Background(), campaignID)
	if err != nil {
		t.Fatalf("ler o mestre da campanha %d: %v", campaignID, err)
	}
	return app.Caller{ID: c.Ownerid}
}

// inviteOf é o convite com que a campanha nasceu, ou o último que o mestre cunhou.
func inviteOf(t *testing.T, s *Server, campaignID int64) string {
	t.Helper()
	c, err := s.fixtureWrites().GetCampaign(context.Background(), campaignID)
	if err != nil {
		t.Fatalf("ler o convite da campanha %d: %v", campaignID, err)
	}
	if !c.Invitetoken.Valid {
		t.Fatalf("a campanha %d não tem convite", campaignID)
	}
	return c.Invitetoken.String
}

// seedTableRule grava a regra pelo editor do mestre e a liga, como o mestre faria: o comando nasce a regra
// desligada, e o `FlipTableRule` a liga. `characterID` nulo é a mesa inteira; preenchido, aquela ficha, que tem
// de estar sentada à mesa. Devolve o id que o comando deu à regra.
func seedTableRule(t *testing.T, s *Server, campaignID int64, characterID *int64, name, conditions, effect string) string {
	t.Helper()
	ctx := context.Background()
	when, then, err := engine.ParseTableRule(conditions, effect)
	if err != nil {
		t.Fatalf("a regra %q do caso não se lê: %v", name, err)
	}
	gm := masterOf(t, s, campaignID)
	if _, err := s.campaignCommands().SaveTableRule(ctx, gm, campaignID, campaign.TableRuleDraft{
		Name: name, CharacterID: characterID, When: when, Effect: then,
	}); err != nil {
		t.Fatalf("gravar a regra %q: %v", name, err)
	}
	rules, err := s.campaignReads().TableRules(ctx, campaignID)
	if err != nil || len(rules) == 0 {
		t.Fatalf("ler a regra %q que acabou de nascer: %d regras, %v", name, len(rules), err)
	}
	id := rules[len(rules)-1].ID
	flipsTableRule(t, s, campaignID, id)
	return id
}

// flipsTableRule liga a regra desligada, e desliga a ligada, pelo comando do mestre.
func flipsTableRule(t *testing.T, s *Server, campaignID int64, id string) {
	t.Helper()
	if _, err := s.campaignCommands().FlipTableRule(context.Background(), masterOf(t, s, campaignID), campaignID, id); err != nil {
		t.Fatalf("virar a regra %q: %v", id, err)
	}
}

// rewritesTableRule reescreve a regra pelo editor do mestre: `change` mexe no rascunho que a regra gravada dá.
func rewritesTableRule(t *testing.T, s *Server, campaignID int64, id string, change func(*campaign.TableRuleDraft)) {
	t.Helper()
	ctx := context.Background()
	rules, err := s.campaignReads().TableRules(ctx, campaignID)
	if err != nil {
		t.Fatalf("ler as regras da campanha %d: %v", campaignID, err)
	}
	i := slices.IndexFunc(rules, func(rule campaign.StoredTableRule) bool { return rule.ID == id })
	if i < 0 {
		t.Fatalf("a regra %q não está na campanha %d", id, campaignID)
	}
	stored := rules[i]
	draft := campaign.TableRuleDraft{
		ID: id, Name: stored.Name, CharacterID: stored.CharacterID, When: stored.When, Effect: stored.Effect,
	}
	change(&draft)
	if _, err := s.campaignCommands().SaveTableRule(ctx, masterOf(t, s, campaignID), campaignID, draft); err != nil {
		t.Fatalf("reescrever a regra %q: %v", id, err)
	}
}

// turnsOffEveryTableRule desliga toda regra ligada da campanha, pelo comando do mestre.
func turnsOffEveryTableRule(t *testing.T, s *Server, campaignID int64) {
	t.Helper()
	flipsEveryTableRuleThatIs(t, s, campaignID, true)
}

// turnsOnEveryTableRule liga toda regra desligada da campanha, pelo comando do mestre.
func turnsOnEveryTableRule(t *testing.T, s *Server, campaignID int64) {
	t.Helper()
	flipsEveryTableRuleThatIs(t, s, campaignID, false)
}

func flipsEveryTableRuleThatIs(t *testing.T, s *Server, campaignID int64, enabled bool) {
	t.Helper()
	rules, err := s.campaignReads().TableRules(context.Background(), campaignID)
	if err != nil {
		t.Fatalf("ler as regras da campanha %d: %v", campaignID, err)
	}
	for _, rule := range rules {
		if rule.Enabled == enabled {
			flipsTableRule(t, s, campaignID, rule.ID)
		}
	}
}

// seedsRuleNoCommandWrites grava a regra ligada direto na tabela, e recomeça a linha do tempo com ela. É para a
// regra que o editor recusaria hoje e que existe mesmo assim: a de um valor que a errata tirou do livro depois, ou
// a de uma condição que esta versão não conhece. Nenhum comando grava esse estado, e a bancada não tem outro jeito
// de montá-lo.
func seedsRuleNoCommandWrites(t *testing.T, f sceneFixture, name, conditions, effect string) string {
	t.Helper()
	id := "regra-" + strings.ReplaceAll(strings.ToLower(name), " ", "-")
	if _, err := f.s.pools.Writes.ExecContext(context.Background(),
		`INSERT INTO campaign_rules (id, campaignId, name, enabled, conditions, effect, updatedAt) VALUES (?, ?, ?, 1, ?, ?, ?)`,
		id, f.campaignID, name, conditions, effect, dbvalue.NowISO()); err != nil {
		t.Fatalf("gravar a regra %q: %v", name, err)
	}
	restartCampaignTimelineOf(t, f.s, f.campaignID)
	return id
}

// seedTableImprovement grava a melhoria pelo comando do mestre e devolve o id que ela ganhou.
func seedTableImprovement(
	t *testing.T, s *Server, campaignID int64, characterID *int64, name, family, effect string,
) string {
	t.Helper()
	ctx := context.Background()
	then, err := engine.ParseRuleEffect(effect)
	if err != nil {
		t.Fatalf("o efeito da melhoria %q do caso não se lê: %v", name, err)
	}
	before := tableImprovementIDs(t, s, campaignID)
	if _, err := s.campaignCommands().SaveTableImprovement(ctx, masterOf(t, s, campaignID), campaignID,
		campaign.TableImprovementDraft{Name: name, CharacterID: characterID, Family: family, Effect: then}); err != nil {
		t.Fatalf("gravar a melhoria %q: %v", name, err)
	}
	for _, id := range tableImprovementIDs(t, s, campaignID) {
		if !slices.Contains(before, id) {
			return id
		}
	}
	t.Fatalf("a melhoria %q não nasceu na campanha %d", name, campaignID)
	return ""
}

func tableImprovementIDs(t *testing.T, s *Server, campaignID int64) []string {
	t.Helper()
	stored, err := s.campaignReads().TableImprovements(context.Background(), campaignID)
	if err != nil {
		t.Fatalf("ler as melhorias da campanha %d: %v", campaignID, err)
	}
	ids := make([]string, len(stored))
	for i, improvement := range stored {
		ids[i] = improvement.ID
	}
	return ids
}

// rewritesTableImprovement reescreve a melhoria pelo editor do mestre: `change` mexe no rascunho que a melhoria
// gravada dá.
func rewritesTableImprovement(
	t *testing.T, s *Server, campaignID int64, id string, change func(*campaign.TableImprovementDraft),
) {
	t.Helper()
	ctx := context.Background()
	stored, err := s.campaignReads().TableImprovements(ctx, campaignID)
	if err != nil {
		t.Fatalf("ler as melhorias da campanha %d: %v", campaignID, err)
	}
	i := slices.IndexFunc(stored, func(improvement campaign.StoredTableImprovement) bool { return improvement.ID == id })
	if i < 0 {
		t.Fatalf("a melhoria %q não está na campanha %d", id, campaignID)
	}
	draft := campaign.TableImprovementDraft{ID: id, Name: stored[i].Name, CharacterID: stored[i].CharacterID,
		Family: stored[i].Family, Effect: stored[i].Effect}
	change(&draft)
	if _, err := s.campaignCommands().SaveTableImprovement(ctx, masterOf(t, s, campaignID), campaignID, draft); err != nil {
		t.Fatalf("reescrever a melhoria %q: %v", id, err)
	}
}

// seedsNPC guarda o NPC no elenco da campanha pelo comando do mestre, com o bloco escrito em JSON como o editor o
// manda; o bloco passa pela mesma validação do editor. Devolve o id que o comando deu a ele.
func seedsNPC(t *testing.T, s *Server, campaignID int64, name, blockJSON string) int64 {
	t.Helper()
	var block creature.Block
	if err := json.Unmarshal([]byte(blockJSON), &block); err != nil {
		t.Fatalf("o bloco de %q do caso não se lê: %v", name, err)
	}
	id, err := s.campaignCommands().SaveNPC(context.Background(), masterOf(t, s, campaignID), campaignID, name, block)
	if err != nil {
		t.Fatalf("guardar o NPC %q: %v", name, err)
	}
	return id
}
