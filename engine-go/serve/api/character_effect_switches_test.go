package api

import (
	"slices"
	"testing"

	"t20engine/domain/catalog/transcript"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// O FIM DO EFEITO DESLIGA O INTERRUPTOR QUE ERA SÓ DELE, ou a mesma magia aplicada de novo já nasceria somando: o
// Heroísmo só vale contra o inimigo de maior ND (p194). O interruptor que outro efeito em vigor ainda usa fica, e o
// que não é de efeito nenhum também.
func TestAnEndedEffectTurnsItsSwitchOff(t *testing.T) {
	const hero, ownSwitch = "flag:heroismo", "flag:estilo-de-duas-armas"
	expires := func(d *sheet.Decision, _ *sheet.CharacterDTO) error { return d.ExpireEffects("scene") }
	ends := func(d *sheet.Decision, _ *sheet.CharacterDTO) error { return d.EndEffectsOf("heroismo") }
	for _, c := range []struct {
		name    string
		scopes  []string
		gesture func(*sheet.Decision, *sheet.CharacterDTO) error
		want    []string
	}{
		{"a cena acaba", []string{"scene"}, expires, []string{ownSwitch}},
		{"o jogador encerra", []string{"scene"}, ends, []string{ownSwitch}},
		{"a do dia continua em vigor", []string{"scene", "day"}, expires, []string{ownSwitch, hero}},
		{"as duas acabam juntas", []string{"scene", "day"}, ends, []string{ownSwitch}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newSceneFixture(t)
			inGesture := playerGestureOf(t, f)
			for _, scope := range c.scopes {
				inGesture("aplicar o Heroísmo", sheetDecided(f.s, f.charID, func(d *sheet.Decision, _ *sheet.CharacterDTO) error {
					// A magia aplicada outra vez reescreve a linha dela; o `ApplyEffect` abre uma por duração, como os poderes.
					return d.ApplyEffect(sheet.EffectLine{Source: "power", CatalogID: "heroismo", Scope: scope, Modifiers: heroismModifiers(t)})
				}))
			}
			inGesture("ligar os interruptores", sheetDecided(f.s, f.charID, func(d *sheet.Decision, _ *sheet.CharacterDTO) error {
				if err := d.TurnConditionalOn(hero); err != nil {
					return err
				}
				return d.TurnConditionalOn(ownSwitch)
			}))
			inGesture(c.name, sheetDecided(f.s, f.charID, c.gesture))

			dto, _ := loadedSheet(t, f, f.charID)
			if got := slices.Sorted(slices.Values(dto.Conditionals)); !slices.Equal(got, c.want) {
				t.Errorf("ficaram ligados %v, want %v", got, c.want)
			}
			characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
		})
	}
}

// heroismModifiers são os modificadores do Heroísmo como a ficha os grava.
func heroismModifiers(t *testing.T) string {
	t.Helper()
	for _, spell := range transcript.Spells {
		if spell.ID == "heroismo" {
			return sheet.ModifiersColumn(engine.ModifiersFromBook(spell.Buff.Modifiers))
		}
	}
	t.Fatal("o livro não tem o Heroísmo")
	return ""
}
