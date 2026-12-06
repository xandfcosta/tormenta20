package book

import (
	"sync"

	"t20engine/domain/catalog/transcript"
	"t20engine/domain/engine"
)

// generalPowersFromTranscript são os poderes gerais do livro (p125-137) na forma da tela, lidos direto em Go.
// O poder geral não tem arma natural: o `NaturalWeapon` é dos poderes da Tormenta, que ainda chegam pelo JSON.
func generalPowersFromTranscript() []GeneralPower {
	out := make([]GeneralPower, len(transcript.GeneralPowers))
	for i, p := range transcript.GeneralPowers {
		out[i] = GeneralPower{
			ID:            p.ID,
			Kind:          p.Kind,
			Name:          p.Name,
			Description:   p.Description,
			BookPage:      p.BookPage,
			Choice:        powerChoiceFromTranscript(p.Choice),
			Prerequisites: prerequisitesFromTranscript(p.Prerequisites),
			MinLevel:      p.MinLevel,
			SpellAugment:  spellAugmentFromTranscript(p.SpellAugment),
		}
	}
	return out
}

// powerModifiersFromTranscript é o par id e modificadores de cada poder geral, com a conversão de unidade do
// motor.
func powerModifiersFromTranscript() []PowerModifiers {
	out := make([]PowerModifiers, len(transcript.GeneralPowers))
	for i, p := range transcript.GeneralPowers {
		out[i] = PowerModifiers{ID: p.ID, Modifiers: engine.ModifiersFromBook(p.Modifiers)}
	}
	return out
}

var generalPowersWithModifiersOnce = sync.OnceValue(powerModifiersFromTranscript)
