package api

import (
	"strings"
	"testing"

	"t20engine/app"
	"t20engine/infra/journal"
)

// O ITEM DE OUTRA FICHA NÃO SE MEXE POR ESTA. O id do item vem do endereço, que se escreve à mão, e quem pede alcança
// as duas fichas: cada gesto da mochila e do item escolhido recusa o item que não é da ficha do endereço, e o item fica
// como estava. O encanto pede como o mestre da campanha desta ficha, que é quem encanta.
func TestTheBagRefusesAnotherSheetsItem(t *testing.T) {
	f := newSceneFixture(t)
	other := seedCharacter(t, f.s, f.player, "Outro")
	commands, player := f.s.characterCommands(), app.Caller{ID: f.player}
	asPlayer := journal.WithActor(t.Context(), f.player)
	foreign, err := commands.AddCatalogItem(asPlayer, player, other, "espada-longa")
	if err != nil {
		t.Fatal(err)
	}

	for what, err := range map[string]error{
		"tirar":    commands.RemoveItem(asPlayer, player, f.charID, foreign),
		"editar":   commands.EditItem(asPlayer, player, f.charID, foreign, "Roubada", 1, 1),
		"empunhar": commands.EquipItem(asPlayer, player, f.charID, foreign, "wielded"),
		"guardar":  commands.EquipItem(asPlayer, player, f.charID, foreign, ""),
		"usar":     commands.UseItem(asPlayer, player, f.charID, foreign, nil, nil),
		"carregar": commands.LoadDose(asPlayer, player, f.charID, foreign, foreign),
		"melhorar": commands.ImproveItem(asPlayer, player, f.charID, foreign, []string{"melhoria-certeira"}, ""),
		"encantar": commands.EnchantItem(journal.WithActor(t.Context(), f.gm), app.Caller{ID: f.gm}, f.charID, foreign,
			[]string{"encanto-formidavel"}, nil),
		"categoria maior": commands.ToggleOversizedWeapon(asPlayer, player, f.charID, foreign),
		"feita por mim":   commands.ToggleItemMadeByOwner(asPlayer, player, f.charID, foreign),
		"escola":          commands.ChooseItemSchool(asPlayer, player, f.charID, foreign, "evocacao"),
		"deus":            commands.ChooseItemGod(asPlayer, player, f.charID, foreign, "wynna"),
		"parceiro":        commands.ChooseItemPartner(asPlayer, player, f.charID, foreign, "montaria"),
		"magia da melhoria": commands.ChooseImprovementSpell(asPlayer, player, f.charID, foreign,
			"melhoria-harmonizado-esoterico", "bola-de-fogo"),
		"habilidade da melhoria": commands.ChooseImprovementAbility(asPlayer, player, f.charID, foreign,
			"melhoria-harmonizada-arma", "class.paladino.golpe-divino-1d8"),
	} {
		if err == nil || !strings.Contains(err.Error(), "não é desta ficha") {
			t.Errorf("%s o item %d da outra ficha por esta deu %v; devia recusar", what, foreign, err)
		}
	}

	item, err := f.s.fixtureWrites().GetItem(t.Context(), foreign)
	if err != nil || item.Characterid != other || item.Name != "Espada longa" || item.Equipped.Valid || item.Improvements != "[]" {
		t.Fatalf("o item da outra ficha devia ficar como estava: %+v (%v)", item, err)
	}
}
