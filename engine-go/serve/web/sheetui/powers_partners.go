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
	// Mount é a chave do parceiro no gesto de montar, vazia quando não se monta nele agora; Mounted diz que o
	// personagem já está nele, e CannotMount é por que a montaria não se monta (o tamanho, p261).
	Mount       string
	Mounted     bool
	CannotMount string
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
		// Montado, a linha já diz "montado" ao lado do nome, e o que a montaria dá vem sem o prefixo.
		if mounted := whenMountedText(p); mounted != "" {
			if !p.Mounted {
				mounted = "montado: " + mounted
			}
			parts = append(parts, mounted)
		}
		if p.Unmodeled != "" {
			parts = append(parts, p.Unmodeled)
		}
		if p.Special {
			parts = append(parts, "não conta no limite (p"+strconv.Itoa(p.Types[0].BookPage)+")")
		}
		line := partnerLine{Name: strings.TrimSpace(p.Name() + " " + p.Tier), Gives: strings.Join(parts, " · "), OutOfLimit: !p.InLimit, Mounted: p.Mounted}
		// A montaria que espera o gesto: o Montar, ou a razão de não poder (o tamanho, p261). O filhote e a que
		// passou do limite já dizem o porquê no resto da linha.
		if p.Rideable && p.InLimit && !p.Mounted {
			if line.CannotMount = p.MountRefusal; line.CannotMount == "" {
				line.Mount = p.Key()
			}
		}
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

// whenMountedText é o que a montaria dá a quem a monta, escrito: "deslocamento 15m, ataque corpo a corpo +2".
// Vazio no parceiro que não é montaria.
func whenMountedText(p engine.Partner) string {
	parts := []string{}
	if p.LandMetres > 0 {
		parts = append(parts, "deslocamento "+strconv.Itoa(p.LandMetres)+"m")
	}
	if p.FlyMetres > 0 {
		parts = append(parts, "voo "+strconv.Itoa(p.FlyMetres)+"m")
	}
	for _, m := range p.WhenMounted {
		parts = append(parts, modifierBadge(m))
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, ", ")
}
