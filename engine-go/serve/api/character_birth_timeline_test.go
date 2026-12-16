package api

import (
	"context"
	"slices"
	"testing"

	"t20engine/domain/sheet"
)

// A FICHA COMEÇA A LINHA DO TEMPO ONDE NASCE. O nascimento e a cópia ao entrar na campanha gravam todas as tabelas
// da ficha, e o fato do mesmo commit leva a ficha inteira, lida de volta: a nascida e a copiada começam por ele, e
// a linha do tempo refaz as tabelas sem precisar da gênese preguiçosa do primeiro fato seguinte.
func TestTheSheetStartsItsTimelineWhereItIsBornOrCopied(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	gm := seedUser(t, s, "mestre@t20.local")
	player := seedUser(t, s, "jogador@t20.local")
	sword, wielded := "espada-longa", "wielded"
	born, err := s.characterBirths().Create(ctx, player, "Lin", sheet.CreateBody{
		Name: "Lin", Races: []string{"humano"}, Origin: "soldado",
		Classes:  []sheet.ClassEntry{{ClassName: "Guerreiro", Level: 1}},
		Items:    []sheet.StartingItem{{CatalogID: &sword, Equipped: &wielded}},
		Strength: 2, Dexterity: 1, Constitution: 1, Size: "medium", Displacement: 9,
	}, 1, nil, map[string]bool{"Luta": true})
	if err != nil {
		t.Fatalf("fazer nascer: %v", err)
	}
	kinds := characterTimelineReplaysToTheStoredSheet(t, sceneFixture{s: s, charID: born}, func(int64, string) {})
	if !slices.Equal(kinds, []string{"character-born"}) {
		t.Fatalf("a ficha nascida começa por %v, e devia começar pelo nascimento", kinds)
	}

	campaignID, err := s.campaignLifecycle().Open(ctx, gm, "Mesa Nova", "")
	if err != nil {
		t.Fatalf("abrir campanha: %v", err)
	}
	if err := s.campaignSeating().Seat(ctx, player, campaignID, born, s.campaignLifecycle().InviteOf(ctx, campaignID)); err != nil {
		t.Fatalf("sentar à mesa: %v", err)
	}
	var copied int64
	if err := s.db.QueryRowContext(ctx, `SELECT characterId FROM campaign_members WHERE campaignId = ?`,
		campaignID).Scan(&copied); err != nil {
		t.Fatalf("achar a cópia: %v", err)
	}
	kinds = characterTimelineReplaysToTheStoredSheet(t, sceneFixture{s: s, charID: copied}, func(int64, string) {})
	if !slices.Equal(kinds, []string{"character-copied"}) {
		t.Fatalf("a cópia começa por %v, e devia começar pela cópia", kinds)
	}
}
