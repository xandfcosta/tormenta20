package api

import (
	"slices"
	"testing"

	"t20engine/app"
	"t20engine/domain/sheet"
	"t20engine/infra/journal"
)

// A MOCHILA MUDA COM FATO, um por decisão, pelos comandos da ficha, e a linha do tempo refaz as tabelas do item e do que pende dele. O item
// que sai leva os encantos, as escolhas, as doses e as marcas, cada tabela dita no fato, e a recusa da cascata não
// o barra; a melhoria que sai leva a escolha dela, e a Injeção Alquímica que sai leva as doses.
func TestTheBagChangesWithAFactAndTheRemovedItemTakesWhatHangsOnIt(t *testing.T) {
	f := newSceneFixture(t)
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
	master, asMaster := app.Caller{ID: f.gm}, journal.WithActor(t.Context(), f.gm)
	done("melhorar", commands.ImproveItem(asPlayer, player, id, weapon,
		[]string{sheet.AlchemicalInjection, "melhoria-harmonizada-arma"}, "material-mitral"))
	done("escolher a harmonizada", commands.ChooseImprovementAbility(asPlayer, player, id, weapon,
		"melhoria-harmonizada-arma", "class.paladino.golpe-divino-1d8"))
	for range 2 {
		done("carregar uma dose", commands.LoadDose(asPlayer, player, id, flask, weapon))
	}
	inGesture("gastar uma", sheetDecided(f.s, id, func(d *sheet.Decision, _ *sheet.CharacterDTO) error {
		spent, err := d.SpendDose(weapon, oil)
		if err == nil && !spent {
			t.Error("a arma tinha duas doses e o golpe não gastou nenhuma")
		}
		return err
	}))
	inGesture("devolver", sheetDecided(f.s, id, func(d *sheet.Decision, _ *sheet.CharacterDTO) error {
		return d.ReturnDose(weapon, oil)
	}))
	done("tirar a harmonizada", commands.ImproveItem(asPlayer, player, id, weapon,
		[]string{sheet.AlchemicalInjection}, "material-mitral"))
	done("encantar", commands.EnchantItem(asMaster, master, id, weapon,
		[]string{"encanto-anticriatura", "encanto-formidavel"}, map[string]string{"encanto-anticriatura": "morto-vivo"}))
	done("reencantar", commands.EnchantItem(asMaster, master, id, weapon,
		[]string{"encanto-anticriatura"}, map[string]string{"encanto-anticriatura": "construto"}))
	done("categoria maior", commands.ToggleOversizedWeapon(asPlayer, player, id, weapon))
	symbol, err := commands.AddCatalogItem(asPlayer, player, id, "simbolo-sagrado")
	done("pôr o símbolo", err)
	done("escolher o deus", commands.ChooseItemGod(asPlayer, player, id, symbol, "khalmyr"))
	done("feita por mim", commands.ToggleItemMadeByOwner(asPlayer, player, id, weapon))
	done("tirar o óleo", commands.RemoveItem(asPlayer, player, id, flask))
	choices, err := f.s.fixtureWrites().ImprovementChoicesOfItem(t.Context(), weapon)
	if err != nil || len(choices) != 0 {
		t.Fatalf("tirar a harmonizada devia levar a escolha dela: %v (%v)", choices, err)
	}
	done("sem a injeção", commands.ImproveItem(asPlayer, player, id, weapon, nil, ""))
	if doses, err := f.s.fixtureWrites().DosesOfItem(t.Context(), weapon); err != nil || len(doses) != 0 {
		t.Fatalf("sem a Injeção Alquímica, as doses não têm onde estar: %v (%v)", doses, err)
	}
	done("tirar o símbolo", commands.RemoveItem(asPlayer, player, id, symbol))
	done("tirar a espada", commands.RemoveItem(asPlayer, player, id, weapon))

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	want := []string{"character-genesis", "item-added", "item-added", "item-quantity-set", "item-quantity-set",
		"item-edited", "item-equipped", "item-improved", "improvement-choice-set", "dose-loaded", "item-quantity-set",
		"dose-loaded", "item-quantity-set", "dose-spent",
		"dose-returned", "item-improved", "item-enchanted", "item-enchanted", "item-resized", "item-added",
		"item-choice-set", "item-made-by-owner", "item-removed", "item-improved", "item-removed", "item-removed"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem\n%v\nwant\n%v", kinds, want)
	}
}
