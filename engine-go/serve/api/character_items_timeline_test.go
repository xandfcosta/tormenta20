package api

import (
	"context"
	"slices"
	"testing"

	"t20engine/domain/sheet"
	"t20engine/infra/journal"
)

// A MOCHILA MUDA COM FATO, um por decisão, e a linha do tempo refaz as tabelas do item e do que pende dele. O item
// que sai leva os encantos, as escolhas, as doses e as marcas, cada tabela dita no fato, e a recusa da cascata não
// o barra; a melhoria que sai leva a escolha dela, e a Injeção Alquímica que sai leva as doses.
func TestTheBagChangesWithAFactAndTheRemovedItemTakesWhatHangsOnIt(t *testing.T) {
	f := newSceneFixture(t)
	inTx := f.s.gestureTx.Queries
	inGesture := func(what string, work func(context.Context) error) {
		t.Helper()
		if err := f.s.gestureTx.Do(journal.WithActor(t.Context(), f.player), what, work); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	id := f.charID
	sword, oil := "espada-longa", "oleo-de-veneno"
	var weapon, flask sheet.ItemRow
	inGesture("pôr a espada", func(ctx context.Context) (err error) {
		weapon, err = sheet.AddItem(ctx, inTx(ctx), id, sheet.ItemRow{CatalogID: &sword, Name: "Espada longa",
			Quantity: 1, Slots: 1})
		return err
	})
	inGesture("pôr o óleo", func(ctx context.Context) (err error) {
		flask, err = sheet.AddItem(ctx, inTx(ctx), id, sheet.ItemRow{CatalogID: &oil, Name: "Óleo", Quantity: 3,
			Slots: 0.5})
		return err
	})
	steps := []struct {
		what string
		work func(context.Context) error
	}{
		{"somar o óleo", func(ctx context.Context) error { return sheet.SetItemQuantity(ctx, inTx(ctx), flask.ID, 4) }},
		{"editar a espada", func(ctx context.Context) error {
			return sheet.EditItem(ctx, inTx(ctx), weapon.ID, "Lâmina do avô", 1, 1)
		}},
		{"empunhar", func(ctx context.Context) error { return sheet.EquipItem(ctx, inTx(ctx), weapon.ID, "wielded") }},
		{"melhorar", func(ctx context.Context) error {
			return sheet.ImproveItem(ctx, inTx(ctx), weapon.ID,
				[]string{sheet.AlchemicalInjection, "melhoria-harmonizada-arma"}, "mitral")
		}},
		{"escolher a harmonizada", func(ctx context.Context) error {
			return sheet.SetImprovementChoice(ctx, inTx(ctx), weapon.ID, "melhoria-harmonizada-arma", "encanto-tumular")
		}},
		{"carregar duas doses", func(ctx context.Context) error {
			if err := sheet.LoadDose(ctx, inTx(ctx), weapon.ID, oil); err != nil {
				return err
			}
			return sheet.LoadDose(ctx, inTx(ctx), weapon.ID, oil)
		}},
		{"gastar uma", func(ctx context.Context) error {
			spent, err := sheet.SpendDose(ctx, inTx(ctx), weapon.ID, oil)
			if err == nil && !spent {
				t.Error("a arma tinha duas doses e o golpe não gastou nenhuma")
			}
			return err
		}},
		{"devolver", func(ctx context.Context) error { return sheet.ReturnDose(ctx, inTx(ctx), weapon.ID, oil) }},
		{"tirar a harmonizada", func(ctx context.Context) error {
			return sheet.ImproveItem(ctx, inTx(ctx), weapon.ID, []string{sheet.AlchemicalInjection}, "mitral")
		}},
		{"encantar", func(ctx context.Context) error {
			return sheet.EnchantItem(ctx, inTx(ctx), weapon.ID, []string{"anticriatura", "formidavel"},
				map[string]string{"anticriatura": "morto-vivo"})
		}},
		{"reencantar", func(ctx context.Context) error {
			return sheet.EnchantItem(ctx, inTx(ctx), weapon.ID, []string{"anticriatura"},
				map[string]string{"anticriatura": "construto"})
		}},
		{"categoria maior", func(ctx context.Context) error { return sheet.ToggleOversizedItem(ctx, inTx(ctx), weapon.ID) }},
		{"escolher o deus", func(ctx context.Context) error { return sheet.SetItemChoice(ctx, inTx(ctx), weapon.ID, "khalmyr") }},
		{"feita por mim", func(ctx context.Context) error { return sheet.ToggleItemMadeByOwner(ctx, inTx(ctx), weapon.ID) }},
		{"tirar o óleo", func(ctx context.Context) error { return sheet.RemoveItem(ctx, inTx(ctx), flask.ID) }},
	}
	for _, step := range steps {
		inGesture(step.what, step.work)
	}
	choices, err := f.s.queries.ImprovementChoicesOfItem(t.Context(), weapon.ID)
	if err != nil || len(choices) != 0 {
		t.Fatalf("tirar a harmonizada devia levar a escolha dela: %v (%v)", choices, err)
	}
	inGesture("sem a injeção", func(ctx context.Context) error {
		return sheet.ImproveItem(ctx, inTx(ctx), weapon.ID, nil, "")
	})
	if doses, err := f.s.queries.DosesOfItem(t.Context(), weapon.ID); err != nil || len(doses) != 0 {
		t.Fatalf("sem a Injeção Alquímica, as doses não têm onde estar: %v (%v)", doses, err)
	}
	inGesture("tirar a espada", func(ctx context.Context) error { return sheet.RemoveItem(ctx, inTx(ctx), weapon.ID) })

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	want := []string{"character-genesis", "item-added", "item-added", "item-quantity-set", "item-edited",
		"item-equipped", "item-improved", "improvement-choice-set", "dose-loaded", "dose-loaded", "dose-spent",
		"dose-returned", "item-improved", "item-enchanted", "item-enchanted", "item-resized", "item-choice-set",
		"item-made-by-owner", "item-removed", "item-improved", "item-removed"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem\n%v\nwant\n%v", kinds, want)
	}
}
