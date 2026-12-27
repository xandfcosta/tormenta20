package sheetui

import (
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
)

// O poder que a origem deu se troca só pelo que ela deixa escolher: a lista de poderes da classe não entra.
func TestSwappingTheOriginPowerOffersOnlyWhatTheOriginGives(t *testing.T) {
	const pick = "origin-soldado-poder-poder-de-combate-escolha"
	dto := sheet.CharacterDTO{Origin: "soldado", Classes: []sheet.ClassDTO{{ClassName: "Guerreiro", Level: 2}}}
	dto = sheet.WithLevelChoices(dto, []sheet.LevelChoiceDTO{
		{ID: 1, Level: 1, Kind: sheet.LevelKindClass, Ref: "Guerreiro"}, {ID: 2, Level: 2, Kind: sheet.LevelKindClass, Ref: "Guerreiro"},
		{ID: 3, Kind: sheet.LevelKindPick, Ref: pick, Pick: "estilo-de-duas-armas"},
	})
	dialog := swapDialogOf(dto, 3)
	if dialog == nil {
		t.Fatal("a escolha da origem não abre a troca")
	}
	if dialog.Current != "Poder de Combate (escolha), Estilo de Duas Armas" || dialog.Level != 0 {
		t.Errorf("a troca abriu com %q, no nível %d", dialog.Current, dialog.Level)
	}
	allowed := map[string]bool{}
	for _, power := range book.GeneralPowers() {
		if power.Kind == "combate" && power.ID != "estilo-de-duas-armas" {
			allowed[pick+"/"+power.ID] = true
		}
	}
	if len(dialog.Options) != len(allowed) {
		t.Errorf("a troca oferece %d poderes, e a origem dá %d", len(dialog.Options), len(allowed))
	}
	for _, option := range dialog.Options {
		if !allowed[option.Target] {
			t.Errorf("a troca oferece %q (%s), que a origem não dá", option.Label, option.Target)
		}
	}
}
