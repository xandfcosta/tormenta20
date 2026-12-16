package api

import (
	"context"
	"slices"
	"strings"
	"testing"

	"t20engine/domain/sheet"
)

// A FICHA COMEÇA A LINHA DO TEMPO ONDE NASCE. O nascimento e a cópia ao entrar na campanha gravam todas as tabelas
// da ficha, e o fato do mesmo commit leva a ficha inteira, lida de volta: a nascida e a copiada começam por ele, e
// a linha do tempo refaz as tabelas sem precisar da gênese preguiçosa do primeiro fato seguinte. Na nascida, as
// escolhas de nível vêm DEPOIS do nascimento, no mesmo gesto, com os fatos delas.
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
	if !slices.Equal(kinds, []string{"character-born", "level-choices-placed"}) {
		t.Fatalf("a ficha nascida tem %v, e devia começar pelo nascimento, seguido da situação das escolhas", kinds)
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

// O NASCIMENTO É O PRIMEIRO FATO, ou não é gravado com recusa: a ficha que já tem linha do tempo (aqui, a gênese
// preguiçosa de um fato anterior) não ganharia o character-born em silêncio, e o gesto falha dizendo quantos fatos
// ela já tem.
func TestTheBirthRefusesASheetThatAlreadyHasATimeline(t *testing.T) {
	f := newSceneFixture(t)
	inGesture := playerGestureOf(t, f)
	inGesture("ligar o ritual", func(ctx context.Context) error {
		return sheet.TurnConditionalOn(ctx, f.s.gestureTx.Queries(ctx), f.charID, "ritual")
	})
	err := f.s.gestureTx.Do(t.Context(), "nascer de novo", func(ctx context.Context) error {
		return sheet.RecordBirth(ctx, f.s.gestureTx.Queries(ctx), f.charID)
	})
	if err == nil || !strings.Contains(err.Error(), "já tem 2 fatos") {
		t.Fatalf("o nascimento sobre uma linha do tempo começada devia recusar, e deu %v", err)
	}
}
