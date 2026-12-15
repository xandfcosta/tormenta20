package api

import (
	"context"
	"errors"
	"slices"
	"testing"

	"t20engine/domain/sheet"
	"t20engine/infra/journal"
)

// OS EFEITOS ATIVOS MUDAM COM FATO. O efeito aplicado de novo reescreve o mesmo id; a magia conjurada abre com os
// aprimoramentos e as cargas, e gastar uma é outro fato; a montaria chamada aponta para o efeito que a mantém, e
// encerrá-lo desmonta; a duração que acaba leva o efeito com as linhas dele; a porção do dia não se toma duas
// vezes. A linha do tempo refaz as tabelas da ficha.
func TestTheActiveEffectsChangeWithAFactAndTheEndedPresenceDismounts(t *testing.T) {
	f := newSceneFixture(t)
	inTx := f.s.gestureTx.Queries
	inGesture := func(what string, work func(context.Context) error) {
		t.Helper()
		if err := f.s.gestureTx.Do(journal.WithActor(t.Context(), f.player), what, work); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	fury := sheet.EffectLine{Source: "power", CatalogID: "class.cavaleiro.montaria", Scope: "scene", Modifiers: "[]"}
	var presence, again sheet.EffectDTO
	inGesture("chamar a montaria", func(ctx context.Context) (err error) {
		presence, err = sheet.ApplyEffect(ctx, inTx(ctx), f.charID, fury)
		return err
	})
	fury.Modifiers = `[{"target":{"k":"defense"},"amount":2,"bonusType":"untyped"}]`
	inGesture("chamar de novo", func(ctx context.Context) (err error) {
		again, err = sheet.ApplyEffect(ctx, inTx(ctx), f.charID, fury)
		return err
	})
	if again.ID != presence.ID || again.CreatedAt != presence.CreatedAt {
		t.Fatalf("aplicar de novo abriu outra linha: %+v e %+v", presence, again)
	}
	augments, charges := "[]", int64(3)
	var lance sheet.EffectRow
	inGesture("conjurar a lança", func(ctx context.Context) (err error) {
		lance, err = sheet.RecordEffect(ctx, inTx(ctx), f.charID, sheet.EffectApplied{
			Effect:   sheet.EffectRow{Source: "spell", CatalogID: "lanca-ignea-de-aleph", Scope: "sustained", Modifiers: "[]"},
			Augments: &augments, Charges: &charges,
		})
		return err
	})
	inGesture("gastar um dardo", func(ctx context.Context) error {
		return sheet.SetEffectCharges(ctx, inTx(ctx), f.charID, lance.ID, 2)
	})
	inGesture("montar", func(ctx context.Context) error {
		return sheet.Mount(ctx, inTx(ctx), f.charID, "cavalo", &presence.ID)
	})
	inGesture("encerrar a montaria", func(ctx context.Context) error {
		return sheet.EndEffects(ctx, inTx(ctx), f.charID, presence.ID)
	})
	if mounts, err := f.s.queries.GetCharacterMount(t.Context(), f.charID); err != nil || len(mounts) != 0 {
		t.Fatalf("encerrar o efeito da montaria deixou o personagem montado em %v (%v)", mounts, err)
	}
	inGesture("a sustentação acaba", func(ctx context.Context) error {
		return sheet.ExpireEffects(ctx, inTx(ctx), f.charID, "sustained")
	})
	potion := sheet.EffectLine{Source: "consumable", CatalogID: "pocao", Scope: "day", Modifiers: "[]"}
	inGesture("tomar a porção", func(ctx context.Context) error {
		_, err := sheet.OpenEffect(ctx, inTx(ctx), f.charID, potion)
		return err
	})
	err := f.s.gestureTx.Do(journal.WithActor(t.Context(), f.player), "tomar de novo", func(ctx context.Context) error {
		_, err := sheet.OpenEffect(ctx, inTx(ctx), f.charID, potion)
		return err
	})
	if !errors.Is(err, sheet.ErrEffectAlreadyOpen) {
		t.Fatalf("a segunda porção do dia deu %v", err)
	}

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	want := []string{"character-genesis", "effect-applied", "effect-applied", "effect-applied", "effect-charges-set",
		"mounted", "dismounted", "effects-ended", "effects-expired", "effect-applied"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem\n%v\nwant\n%v", kinds, want)
	}
}
