package sheetui

import (
	"fmt"
	"net/http"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// O RAIO ARCANO NA ABA AÇÕES (ver GLOSSARY, **raio arcano**): uma linha no grupo da ação padrão, e o Rolar abre o
// diálogo da ação da magia — o dado, o "ou rolei" e, com o Raio Elemental, o tipo. O gesto cobra a ação da vez e põe
// o raio na faixa da magia, porque ele conta como magia (p39).

// arcaneBoltPath é o endereço do gesto, depois de `/personagens/{id}`.
const arcaneBoltPath = "/acoes/raio-arcano"

// boltElementOption é um tipo do Raio Elemental no seletor do diálogo, com o que ele custa e o que deixa.
type boltElementOption struct {
	Value string
	Label string
}

// arcaneBoltRow é a linha do Raio Arcano, ou falso sem o poder.
func arcaneBoltRow(dto sheet.CharacterDTO, computed engine.ComputedSheet) (actionRow, bool) {
	bolt, has := sheet.ArcaneBoltOf(dto, computed)
	if !has {
		return actionRow{}, false
	}
	essence := bolt.Essence()
	const name = "Raio Arcano"
	detail := []string{writtenSpellPart(essence), fmt.Sprintf("Reflexos reduz à metade · CD %d", bolt.DC), "alcance " + bolt.Range}
	dialog := "arcane-bolt"
	row := actionRow{
		Name: name, Detail: strings.Join(detail, " · "), Can: true,
		Rolls: []actionRoll{{Label: "Rolar", Dialog: dialog, Before: handResets, Path: arcaneBoltPath, Primary: true}},
		SpellSheet: &spellActionSheet{
			Dialog: dialog, Title: name, Lines: handRollLinesOf([]book.SpellRoll{essence}, name),
			Roll: actionRoll{Label: "Rolar", Path: arcaneBoltPath},
		},
	}
	if bolt.Elemental {
		// A LINHA DO DADO acompanha o seletor: o tipo escolhido no lugar da essência.
		row.SpellSheet.Lines[0].WrittenLive = fmt.Sprintf("'%s de ' + ($arcane_bolt_element || 'essência')", bolt.Dice)
		row.SpellSheet.Elements = []boltElementOption{{Value: "", Label: "Essência"}}
		for _, e := range sheet.ArcaneBoltElements {
			row.SpellSheet.Elements = append(row.SpellSheet.Elements, boltElementOption{
				Value: e.Kind, Label: fmt.Sprintf("%s (+%d PM) · quem falha fica %s", capitalized(e.Kind), sheet.ArcaneBoltElementPM, e.Condition),
			})
		}
	}
	return row, true
}

// firesArcaneBolt dispara o Raio Arcano, com o elemento do diálogo (`character.Commands.FireArcaneBolt`).
func firesArcaneBolt(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	return s.commands.FireArcaneBolt(r.Context(), s.caller(r), row.ID, signals.ArcaneBoltElement, signals.spellHandTotals())
}
