package api

import (
	"context"
	"database/sql"
	"slices"
	"testing"

	"t20engine/app/campaign"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// A REGRA DA MESA É DA MESA, E O MOLDE NÃO A VÊ.
//
// Cada campanha carrega a própria versão de Arton. Numa delas o medalhão de
// prata concede +1 em Luta além do +1 de limite de PM da p160; fora dela, o item
// é só o do livro.
//
// O que se prende é a metade que NENHUM teste do motor alcança: a ligação é
// `characters.campaignId`, e o MOLDE tem essa coluna nula. Uma regra que
// casasse por dono, por membro ou pelo id do molde vazaria a regra de uma mesa
// para o elenco inteiro — e para as outras mesas do mesmo herói, que é a coisa
// que o modelo de clone existe para impedir.
//
// O caminho é o de PRODUÇÃO: o clone nasce do `campaign.Commands.Seat`, e não de um
// INSERT que a bancada escreve. Um arranjo curto mediria o arranjo.
func TestTheCampaignWorldReachesTheClonedSheetAndNotTheTemplate(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()

	owner := seedUser(t, s, "mestre@t20.local")
	campaignID := seedCampaign(t, s, owner)
	templateID := seedCharacter(t, s, owner, "Herói")
	seedFighterWithMedallion(t, s, templateID)

	if err := s.campaignCommands().Seat(ctx, owner, campaignID, templateID, ""); err != nil {
		t.Fatalf("sentar o herói à mesa: %v", err)
	}
	var clonedID int64
	if err := s.pools.Writes.QueryRowContext(ctx,
		`SELECT id FROM characters WHERE sourceCharacterId = ? AND campaignId = ?`,
		templateID, campaignID).Scan(&clonedID); err != nil {
		t.Fatalf("achar a cópia do herói na mesa: %v", err)
	}

	// Antes da regra os dois têm de ser IGUAIS. É o controle que separa "a
	// regra chegou" de "o clone já era diferente do molde".
	before, cloneBefore := lutaOf(t, s, templateID), lutaOf(t, s, clonedID)
	if before != cloneBefore {
		t.Fatalf("a cópia já nasceu com Luta diferente do molde (%d contra %d) — o caso mediria o clone, não a regra",
			cloneBefore, before)
	}

	seedTableRule(t, s, campaignID, nil, "Medalhão da mesa",
		`[{"kind":"item","value":"medalhao-de-prata"}]`, oneLuta)

	if got := lutaOf(t, s, clonedID); got != before+1 {
		t.Errorf("a Luta na mesa deu %d e esperava %d (+1 da regra) — o mundo da campanha não alcançou a ficha jogada", got, before+1)
	}
	if got := lutaOf(t, s, templateID); got != before {
		t.Errorf("a Luta do MOLDE virou %d e era %d — a regra de uma mesa vazou para o elenco.\n"+
			"A ligação é `characters.campaignId`, e a do molde é NULA.", got, before)
	}
}

// seedFighterWithMedallion dá ao herói a perícia e o item que o caso mede.
func seedFighterWithMedallion(t *testing.T, s *Server, characterID int64) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.fixtureWrites().CreateExpertise(ctx, sqlcgen.CreateExpertiseParams{
		Characterid: characterID, Name: "Luta", Attribute: "strength", Trained: 1,
	}); err != nil {
		t.Fatalf("semear a perícia Luta: %v", err)
	}
	if _, err := s.fixtureWrites().CreateItem(ctx, sqlcgen.CreateItemParams{
		Characterid: characterID,
		Catalogid:   sql.NullString{String: "medalhao-de-prata", Valid: true},
		Name:        "Medalhão de prata", Quantity: 1, Slots: 0,
		Equipped:     sql.NullString{String: "wielded", Valid: true},
		Improvements: "[]", Createdat: dbvalue.NowISO(),
	}); err != nil {
		t.Fatalf("semear o medalhão: %v", err)
	}
	restartStartedTimelineOf(t, s, characterID)
}

// oneLuta é o efeito de regra que o caso mede: +1 na perícia Luta.
const oneLuta = `{"kind":"adds","target":{"k":"expertise","name":"Luta"},"amount":1}`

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

// flipsEveryTableRule vira toda regra da campanha que está `enabled`, pelo comando do mestre: é desligar todas,
// ou ligar todas, de uma vez.
func flipsEveryTableRule(t *testing.T, s *Server, campaignID int64, enabled bool) {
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

// lutaOf computa a ficha INTEIRA pelo caminho de produção e devolve o total da
// perícia — `LoadAndCompute` é o que as sete telas chamam.
func lutaOf(t *testing.T, s *Server, characterID int64) int {
	t.Helper()
	ctx := context.Background()
	row, err := s.fixtureWrites().GetCharacter(ctx, characterID)
	if err != nil {
		t.Fatalf("ler a linha da ficha %d: %v", characterID, err)
	}
	computed, err := sheet.LoadAndCompute(ctx, s.fixtureWrites(), s.catalogs, row)
	if err != nil {
		t.Fatalf("computar a ficha %d: %v", characterID, err)
	}
	return lutaIn(t, computed)
}

func lutaIn(t *testing.T, computed engine.ComputedSheet) int {
	t.Helper()
	for _, ex := range computed.Expertises {
		if ex.Name == "Luta" {
			return ex.Total
		}
	}
	t.Fatal("a perícia Luta não apareceu na ficha computada")
	return 0
}

// O ESCOPO DE UMA REGRA DA MESA SOBREVIVE AO BANCO.
//
// O motor já prova que o seletor escolhe quem é alcançado; o que só o banco
// prova é a TRADUÇÃO: `campaign_rules.characterId` nulo é a mesa inteira, e
// preenchido é aquela ficha.
//
// DOIS heróis na MESMA mesa, de propósito. Com um só, a regra específica e a
// da mesa dão o mesmo número, e o caso mediria a metade em que o defeito é
// invisível por construção.
func TestATableRuleScopedToOneHeroDoesNotReachTheOther(t *testing.T) {
	s := newTestServer(t)

	owner := seedUser(t, s, "mestre@t20.local")
	guest := seedUser(t, s, "jogadora@t20.local")
	campaignID := seedCampaign(t, s, owner)

	mine := seatOwnHero(t, s, owner, campaignID, "Herói do mestre", "")
	theirs := seatOwnHero(t, s, guest, campaignID, "Heroína", inviteOf(t, s, campaignID))

	before, otherBefore := lutaOf(t, s, mine), lutaOf(t, s, theirs)
	if before != otherBefore {
		t.Fatalf("os dois heróis já nasceram com Luta diferente (%d e %d) — o caso mediria a diferença deles",
			before, otherBefore)
	}

	seedTableRule(t, s, campaignID, nil, "Bênção da mesa", `[]`, oneLuta)
	seedTableRule(t, s, campaignID, &theirs, "Pacto da Heroína", `[]`, oneLuta)

	if got := lutaOf(t, s, theirs); got != before+2 {
		t.Errorf("a heroína tirou %d e esperava %d: a regra da MESA mais a DELA", got, before+2)
	}
	if got := lutaOf(t, s, mine); got != before+1 {
		t.Errorf("o herói do mestre tirou %d e esperava %d.\n"+
			"Só a regra da mesa o alcança — a outra tem `characterId` preenchido com a ficha DELA.",
			got, before+1)
	}
}

// seatOwnHero cria o molde e o SENTA à mesa pelo caminho de produção, devolvendo
// o id da CÓPIA — que é a ficha jogada, e a única que uma regra da mesa alcança.
func seatOwnHero(t *testing.T, s *Server, ownerID, campaignID int64, name, invite string) int64 {
	t.Helper()
	ctx := context.Background()
	templateID := seedCharacter(t, s, ownerID, name)
	seedFighterWithMedallion(t, s, templateID)
	if err := s.campaignCommands().Seat(ctx, ownerID, campaignID, templateID, invite); err != nil {
		t.Fatalf("sentar %q à mesa: %v", name, err)
	}
	var clonedID int64
	if err := s.pools.Writes.QueryRowContext(ctx,
		`SELECT id FROM characters WHERE sourceCharacterId = ? AND campaignId = ?`,
		templateID, campaignID).Scan(&clonedID); err != nil {
		t.Fatalf("achar a cópia de %q na mesa: %v", name, err)
	}
	return clonedID
}
