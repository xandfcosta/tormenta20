package api

import (
	"strings"
	"testing"

	"t20engine/app"
	"t20engine/infra/journal"
)

// O ITEM DE OUTRA FICHA NÃO SE MEXE POR ESTA. O id do item vem do endereço, que se escreve à mão, e quem pede alcança
// as duas fichas: cada gesto da mochila recusa o item que não é da ficha do endereço, e o item fica como estava.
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
		"usar":     commands.UseItem(asPlayer, player, f.charID, foreign, nil, nil),
		"carregar": commands.LoadDose(asPlayer, player, f.charID, foreign, foreign),
	} {
		if err == nil || !strings.Contains(err.Error(), "não é desta ficha") {
			t.Errorf("%s o item %d da outra ficha por esta deu %v; devia recusar", what, foreign, err)
		}
	}

	item, err := f.s.fixtureWrites().GetItem(t.Context(), foreign)
	if err != nil || item.Characterid != other || item.Name != "Espada longa" || item.Equipped.Valid {
		t.Fatalf("o item da outra ficha devia ficar como estava: %+v (%v)", item, err)
	}
}
