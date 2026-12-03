package sheetui

import (
	"strconv"
	"strings"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// OS PARCEIROS NA FICHA (p260): eles moram na folha do poder que os dá, e o bônus constante deles já está nas
// contas, decomposto com o nome do parceiro. A folha diz o resto — o patamar, o que o motor não soma e quem passou
// do limite.

// partnerLine é um parceiro na folha do poder que o dá.
type partnerLine struct {
	// Name é o tipo e o patamar ("Guardião mestre"), e Gives o que ele dá, escrito.
	Name       string
	Gives      string
	OutOfLimit bool
	// Why é a marca de quem passou do limite, com o limite.
	Why string
}

// partnersOf são as linhas dos parceiros da ficha, pelo poder; vazio sem o motor.
func partnersOf(dto sheet.CharacterDTO) map[string][]partnerLine {
	if dto.Ruleset == nil {
		return nil
	}
	ec, err := sheet.EngineCharacterFrom(dto)
	if err != nil {
		return nil
	}
	return partnerLinesByPower(dto.Ruleset.PartnersOf(ec))
}

// partnerLinesByPower são as linhas dos parceiros, agrupadas pelo poder que dá cada um: "Guardião mestre" e
// "Defesa +4", com o benefício em palavras depois do que o motor soma.
func partnerLinesByPower(partners []engine.Partner, limit int) map[string][]partnerLine {
	out := map[string][]partnerLine{}
	for _, p := range partners {
		parts := []string{}
		for _, m := range p.Modifiers {
			parts = append(parts, modifierBadge(m))
		}
		if p.Unmodeled != "" {
			parts = append(parts, p.Unmodeled)
		}
		line := partnerLine{Name: p.Type.Name + " " + p.Tier, Gives: strings.Join(parts, " · "), OutOfLimit: !p.InLimit}
		if !p.InLimit {
			noun := " parceiros"
			if limit == 1 {
				noun = " parceiro"
			}
			line.Why = "fora do limite de " + strconv.Itoa(limit) + noun + ": não soma"
		}
		out[p.SourceID] = append(out[p.SourceID], line)
	}
	return out
}
