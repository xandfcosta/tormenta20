package sheetui

import (
	"strings"

	"github.com/a-h/templ"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// O TIPO DO PARCEIRO NA FOLHA DA MAGIA (Aliado Animal, p178; Montaria Arcana, p199): quem conjura escolhe, e o
// Conjurar espera a escolha. Quem recusa é o servidor (`sheet.CastAskedOf`).

// spellPartnerChoice é a escolha do tipo: as opções e, em expressões do Datastar, quando cada campo aparece. Shown
// falso é o aprimoramento com que a magia não traz parceiro, e SecondShown vazio, a magia que só traz um.
type spellPartnerChoice struct {
	Options     []filterOption
	Shown       string
	SecondShown string
}

// spellPartnerChoiceOf é a escolha da magia, ou nil na que não traz parceiro.
func spellPartnerChoiceOf(spell book.Spell, world *engine.Ruleset) *spellPartnerChoice {
	if spell.Partner == nil || world == nil {
		return nil
	}
	choice := &spellPartnerChoice{Shown: "true"}
	for _, id := range spell.Partner.Types {
		kind, known := world.PartnerType(id)
		if !known {
			continue
		}
		label := kind.Name
		if kind.Mount != nil {
			label = "Montaria: " + strings.ToLower(kind.Name)
		}
		choice.Options = append(choice.Options, filterOption{Value: id, Label: label})
	}
	for i, augment := range spell.Augments {
		switch {
		case augment.Partner == nil:
		case augment.Partner.None:
			choice.Shown = "!(" + augmentSignal(i) + " > 0)"
		case augment.Partner.Count > 1:
			choice.SecondShown = augmentSignal(i) + " > 0"
		}
	}
	if choice.SecondShown != "" {
		choice.SecondShown = choice.Shown + " && " + choice.SecondShown
	}
	return choice
}

// missing é a expressão de quando falta escolher.
//
//	choice.missing() // "(true && $spell_partner == '')"
func (c spellPartnerChoice) missing() string {
	missing := "(" + c.Shown + " && $spell_partner == '')"
	if c.SecondShown != "" {
		missing += " || (" + c.SecondShown + " && $spell_partner_2 == '')"
	}
	return missing
}

// castConfirmAttrs são os atributos do Conjurar da folha: trancado pela recusa do livro, ou, na magia que traz
// parceiro, enquanto o tipo não foi escolhido — o clique fecha a folha, e a recusa do servidor jogaria fora os
// aprimoramentos já marcados.
func castConfirmAttrs(v View, spell learnedSpellRow) templ.Attributes {
	locked := v.Spells.ShapeSilence != "" || spell.CastLock != ""
	attrs := templ.Attributes{
		"type": "button", "aria-label": "Confirmar " + spell.Name, "commandfor": spellSheetID(spell), "command": "close",
		"data-on:click": sheetPost(v, "/magias/conjura/"+spell.Command), "disabled": locked,
	}
	if spell.Partner != nil && !locked {
		attrs["data-attr:disabled"] = spell.Partner.missing()
	}
	return attrs
}
