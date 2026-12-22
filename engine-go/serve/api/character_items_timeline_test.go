package api

import (
	"context"
	"slices"
	"testing"

	"t20engine/app"
	"t20engine/domain/sheet"
	"t20engine/infra/journal"
)

// A MOCHILA MUDA COM FATO, um por decisão, e a linha do tempo refaz as tabelas do item e do que pende dele. O item
// que sai leva os encantos, as escolhas, as doses e as marcas, cada tabela dita no fato, e a recusa da cascata não
// o barra; a melhoria que sai leva a escolha dela, e a Injeção Alquímica que sai leva as doses.
func TestTheBagChangesWithAFactAndTheRemovedItemTakesWhatHangsOnIt(t *testing.T) {
	f := newSceneFixture(t)
	inTx := f.s.gestureTx.Queries
	inGesture := playerGestureOf(t, f)
	id := f.charID
	commands, player := f.s.characterCommands(), app.Caller{ID: f.player}
	asPlayer := journal.WithActor(t.Context(), f.player)
	done := func(what string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	oil := "acido"
	weapon, err := commands.AddCatalogItem(asPlayer, player, id, "espada-longa")
	done("pôr a espada", err)
	flask, err := commands.AddCatalogItem(asPlayer, player, id, oil)
	done("pôr o óleo", err)
	for range 2 {
		summed, err := commands.AddCatalogItem(asPlayer, player, id, oil)
		done("somar o óleo", err)
		if summed != flask {
			t.Fatalf("o óleo somado devolveu a linha %d, e a pilha é a %d", summed, flask)
		}
	}
	done("editar a espada", commands.EditItem(asPlayer, player, id, weapon, "Lâmina do avô", 1, 1))
	done("empunhar", commands.EquipItem(asPlayer, player, id, weapon, "wielded"))
	inGesture("melhorar", func(ctx context.Context) error {
		return sheet.ImproveItem(ctx, inTx(ctx), weapon,
			[]string{sheet.AlchemicalInjection, "melhoria-harmonizada-arma"}, "mitral")
	})
	inGesture("escolher a harmonizada", func(ctx context.Context) error {
		return sheet.SetImprovementChoice(ctx, inTx(ctx), weapon, "melhoria-harmonizada-arma", "encanto-tumular")
	})
	for range 2 {
		done("carregar uma dose", commands.LoadDose(asPlayer, player, id, flask, weapon))
	}
	steps := []struct {
		what string
		work func(context.Context) error
	}{
		{"gastar uma", func(ctx context.Context) error {
			spent, err := sheet.SpendDose(ctx, inTx(ctx), weapon, oil)
			if err == nil && !spent {
				t.Error("a arma tinha duas doses e o golpe não gastou nenhuma")
			}
			return err
		}},
		{"devolver", func(ctx context.Context) error { return sheet.ReturnDose(ctx, inTx(ctx), weapon, oil) }},
		{"tirar a harmonizada", func(ctx context.Context) error {
			return sheet.ImproveItem(ctx, inTx(ctx), weapon, []string{sheet.AlchemicalInjection}, "mitral")
		}},
		{"encantar", func(ctx context.Context) error {
			return sheet.EnchantItem(ctx, inTx(ctx), weapon, []string{"anticriatura", "formidavel"},
				map[string]string{"anticriatura": "morto-vivo"})
		}},
		{"reencantar", func(ctx context.Context) error {
			return sheet.EnchantItem(ctx, inTx(ctx), weapon, []string{"anticriatura"},
				map[string]string{"anticriatura": "construto"})
		}},
		{"categoria maior", func(ctx context.Context) error { return sheet.ToggleOversizedItem(ctx, inTx(ctx), weapon) }},
		{"escolher o deus", func(ctx context.Context) error { return sheet.SetItemChoice(ctx, inTx(ctx), weapon, "khalmyr") }},
		{"feita por mim", func(ctx context.Context) error { return sheet.ToggleItemMadeByOwner(ctx, inTx(ctx), weapon) }},
	}
	for _, step := range steps {
		inGesture(step.what, step.work)
	}
	done("tirar o óleo", commands.RemoveItem(asPlayer, player, id, flask))
	choices, err := f.s.fixtureWrites().ImprovementChoicesOfItem(t.Context(), weapon)
	if err != nil || len(choices) != 0 {
		t.Fatalf("tirar a harmonizada devia levar a escolha dela: %v (%v)", choices, err)
	}
	inGesture("sem a injeção", func(ctx context.Context) error {
		return sheet.ImproveItem(ctx, inTx(ctx), weapon, nil, "")
	})
	if doses, err := f.s.fixtureWrites().DosesOfItem(t.Context(), weapon); err != nil || len(doses) != 0 {
		t.Fatalf("sem a Injeção Alquímica, as doses não têm onde estar: %v (%v)", doses, err)
	}
	done("tirar a espada", commands.RemoveItem(asPlayer, player, id, weapon))

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	want := []string{"character-genesis", "item-added", "item-added", "item-quantity-set", "item-quantity-set",
		"item-edited", "item-equipped", "item-improved", "improvement-choice-set", "dose-loaded", "item-quantity-set",
		"dose-loaded", "item-quantity-set", "dose-spent",
		"dose-returned", "item-improved", "item-enchanted", "item-enchanted", "item-resized", "item-choice-set",
		"item-made-by-owner", "item-removed", "item-improved", "item-removed"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem\n%v\nwant\n%v", kinds, want)
	}
}
