package api

import (
	"context"
	"slices"
	"testing"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/journal"
)

// O DECISOR DECIDE PELA LINHA DO TEMPO, e não pelas tabelas: com a forma selvagem na linha do tempo e a tabela
// apagada por fora, voltar ao normal ainda é fato. As tabelas são só o que se lê para desenhar.
func TestTheDeciderDecidesOverTheTimelineAndNotOverTheTables(t *testing.T) {
	f := newSceneFixture(t)
	inGesture := playerGestureOf(t, f)
	inGesture("assumir a forma", func(ctx context.Context) error {
		return sheet.TakeWildShape(ctx, f.s.gestureTx.Queries(ctx), f.charID,
			engine.WildShape{Form: "lobo", Tier: "basica", DamageType: "perfuracao"}, 3)
	})
	if _, err := f.s.db.Exec(`DELETE FROM character_wild_shape WHERE characterId = ?`, f.charID); err != nil {
		t.Fatal(err)
	}
	inGesture("voltar ao normal", func(ctx context.Context) error {
		return sheet.LeaveWildShape(ctx, f.s.gestureTx.Queries(ctx), f.charID)
	})
	if kinds := timelineKindsOf(t, f); !slices.Contains(kinds, "wild-shape-left") {
		t.Fatalf("voltar ao normal não virou fato, então o decisor leu a tabela e não a linha do tempo: %v", kinds)
	}
}

// O RETRATO sai a cada 50 fatos, e a ficha refeita parte dele: com um fato ilegível ANTES do retrato, o decisor
// continua decidindo, porque não lê nada antes do último retrato.
func TestTheDeciderStartsFromTheLastPortrait(t *testing.T) {
	f := newSceneFixture(t)
	inGesture := playerGestureOf(t, f)
	for range 55 {
		inGesture("assumir a forma", func(ctx context.Context) error {
			return sheet.TakeWildShape(ctx, f.s.gestureTx.Queries(ctx), f.charID,
				engine.WildShape{Form: "lobo", Tier: "basica", DamageType: "perfuracao"}, 3)
		})
	}
	recorded, err := journal.TimelineOf(t.Context(), f.s.queries, journal.CharacterTimeline(f.charID))
	if err != nil {
		t.Fatal(err)
	}
	var portraits []int64
	for _, fact := range recorded {
		if fact.Kind == "character-portrait" {
			portraits = append(portraits, fact.Position)
		}
	}
	if !slices.Equal(portraits, []int64{51}) {
		t.Fatalf("o retrato devia sair uma vez, logo depois do 50º fato (posição 51), e saiu em %v", portraits)
	}
	characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})

	if _, err := f.s.db.Exec(`UPDATE facts SET payload = 'ilegível' WHERE characterId = ? AND position = 10`,
		f.charID); err != nil {
		t.Fatal(err)
	}
	inGesture("voltar ao normal", func(ctx context.Context) error {
		return sheet.LeaveWildShape(ctx, f.s.gestureTx.Queries(ctx), f.charID)
	})
	if kinds := timelineKindsOf(t, f); kinds[len(kinds)-1] != "wild-shape-left" {
		t.Fatalf("voltar ao normal devia ser o último fato, e a linha do tempo acaba em %v", kinds[len(kinds)-3:])
	}
}

func timelineKindsOf(t *testing.T, f sceneFixture) []string {
	t.Helper()
	recorded, err := journal.TimelineOf(t.Context(), f.s.queries, journal.CharacterTimeline(f.charID))
	if err != nil {
		t.Fatal(err)
	}
	kinds := make([]string, 0, len(recorded))
	for _, fact := range recorded {
		kinds = append(kinds, fact.Kind)
	}
	return kinds
}
