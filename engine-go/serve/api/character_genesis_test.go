package api

import (
	"context"
	"slices"
	"strings"
	"testing"

	"t20engine/domain/sheet"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// A FICHA DE ANTES DO DIÁRIO ganha a gênese no BOOT, uma vez, e só então aceita fatos: o fato sobre a ficha sem
// linha do tempo recusa, em vez de a gênese nascer escondida no primeiro gesto.
func TestTheSheetFromBeforeTheJournalGetsItsGenesisAtBoot(t *testing.T) {
	f := newSceneFixture(t)
	ctx := context.Background()
	id, err := f.s.queries.CreateCharacter(ctx, sqlcgen.CreateCharacterParams{
		OwnerId: f.player, Name: "Antiga", Origin: "soldado", Level: 1, Size: "Médio", Displacement: 9,
		Proficiencies: "[]", RaceAttributeChoices: "{}", SecondaryRaceChoices: "[]", OriginChoices: "[]",
		ClassChoices: "{}", CreatedAt: dbvalue.NowISO(), UpdatedAt: dbvalue.NowISO(),
	})
	if err != nil {
		t.Fatal(err)
	}
	inGesture := func(ctx context.Context) error {
		row, err := f.s.gestureTx.Queries(ctx).GetCharacter(ctx, id)
		if err != nil {
			return err
		}
		return sheet.SetTibar(ctx, f.s.gestureTx.Queries(ctx), row, 10)
	}
	err = f.s.gestureTx.Do(ctx, "receber antes da gênese", inGesture)
	if err == nil || !strings.Contains(err.Error(), "não tem linha do tempo") {
		t.Fatalf("o fato sobre a ficha sem linha do tempo devia recusar, e deu %v", err)
	}

	for range 2 {
		if err := f.s.RecordMissingGeneses(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.s.gestureTx.Do(ctx, "receber depois da gênese", inGesture); err != nil {
		t.Fatalf("depois do boot, o gesto devia passar: %v", err)
	}
	recorded, err := journal.TimelineOf(ctx, f.s.queries, journal.CharacterTimeline(id))
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, fact := range recorded {
		kinds = append(kinds, fact.Kind)
	}
	if !slices.Equal(kinds, []string{"character-genesis", "tibar-set"}) {
		t.Fatalf("a linha do tempo da ficha antiga ficou %v", kinds)
	}
}
