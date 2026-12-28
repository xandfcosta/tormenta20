package sheetui

import (
	"slices"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
)

// A MONTARIA EM VIGOR, na aba Efeitos: o que ela dá já está nas contas, e o cartão diz o resto das regras de
// montar (p261) — o que a ficha mostra e não arbitra. Se o personagem caiu, quem diz é o mestre, e o jogador
// desmonta aqui.

// ridingLine é a montaria em que o personagem está: o nome, o porte e o que ela dá, e as regras de montar.
type ridingLine struct {
	Name, Meta, Text string
}

// ridingInPlay é a montaria em que o personagem está, ou nil a pé.
func ridingInPlay(dto sheet.CharacterDTO) *ridingLine {
	if dto.Mount == "" || dto.Ruleset == nil {
		return nil
	}
	ec, err := sheet.EngineCharacterFrom(dto)
	if err != nil {
		return nil
	}
	riding, mounted := dto.Ruleset.RidingOf(ec)
	if !mounted {
		return nil
	}
	p := riding.Partner
	// A Montaria Arcana aceita o Misticismo no lugar de Cavalgar, e o treino nele conta (p199).
	skills := []string{"Cavalgar"}
	if spell, known := book.SpellByID(p.SpellID); known && spell.Partner != nil && spell.Partner.RidingSkill != "" {
		skills = append(skills, spell.Partner.RidingSkill)
	}
	trained := false
	for _, e := range dto.Ruleset.ComputeSheet(ec, sheet.ToStringSet(dto.Conditionals)).Expertises {
		trained = trained || e.Trained && slices.Contains(skills, e.Name)
	}
	meta := []string{riding.Size}
	if gives := whenMountedText(p); gives != "" {
		meta = append(meta, gives)
	}
	return &ridingLine{
		Name: "Montado: " + p.Label(),
		Meta: strings.Join(meta, " · "),
		Text: ridingRules(riding.Ginete, trained, strings.Join(skills, " ou ")),
	}
}

// ridingRules são as regras de quem está montado (p261), escritas para o caso dele: com ou sem o Ginete, com ou
// sem treino na perícia de montar.
func ridingRules(ginete, trained bool, skill string) string {
	rules := []string{}
	if trained {
		rules = append(rules, "Treinado em "+skill+", você recebe o benefício da montaria sem gastar a ação nem fazer o teste.")
	} else {
		rules = append(rules, "Sem treino em "+skill+", guiar a montaria pede uma ação de movimento e "+skill+" CD 10 por turno: quem falha perde a ação, e quem falha por 5 ou mais cai e sofre 1d6 de dano.")
	}
	if ginete {
		rules = append(rules, "Com o Ginete, atacar à distância e lançar magias montado não tem penalidade, e sofrer dano não pede teste de "+skill+".")
	} else {
		rules = append(rules,
			"O −2 no ataque à distância já está nas contas, e lançar magias montado conta como condição ruim.",
			"Ao sofrer dano, "+skill+" com CD igual ao dano: quem falha cai e sofre 1d6 de dano.")
	}
	return strings.Join(rules, " ") + " Se você caiu, quem diz é o mestre: desmonte aqui (p261)."
}
