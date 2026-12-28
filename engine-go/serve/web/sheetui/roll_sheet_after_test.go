package sheetui

import (
	"strings"
	"testing"

	"t20engine/domain/engine"
)

// O ROLAR DA FOLHA LIMPA O QUE O DA LINHA LIMPA: o impulso escolhido na tira, o adicional da Harmonizada e a dose.
// O que ficasse escolhido viajaria no próximo golpe da mesma arma sem ninguém o ver.
func TestTheSheetRollClearsTheBoostLikeTheRowRoll(t *testing.T) {
	offered := []attackBoost{{PowerID: "class.guerreiro.ataque-especial", Name: "Ataque Especial", Can: true}}
	unarmed := weaponTile{Name: engine.UnarmedName, Damage: "1d3", Doses: []doseChoice{{ID: "acido", Name: "Ácido"}}}
	lightning := engine.PaidExtraStrike{PowerID: engine.ImpulsiveStrikePowerID, Name: "Golpe Relâmpago", PM: 1, Unarmed: true}

	sheet := paidExtraRow(0, unarmed, lightning, offered, true).Sheet
	if sheet == nil {
		t.Fatal("a folha do Golpe Relâmpago não foi pendurada")
	}
	for what, cleared := range map[string]string{
		"o impulso":   "$boost_power = ''",
		"o adicional": "$boost_addon = ''",
		"a dose":      "$dose_choice = ''",
	} {
		if !strings.Contains(sheet.After, cleared) {
			t.Errorf("o Rolar da folha não limpa %s: depois dele vem %q", what, sheet.After)
		}
	}
}
