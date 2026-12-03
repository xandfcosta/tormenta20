package sheetui

import (
	"strings"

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
	trained := false
	for _, e := range dto.Ruleset.ComputeSheet(ec, nil).Expertises {
		if e.Name == "Cavalgar" {
			trained = e.Trained
		}
	}
	p := riding.Partner
	meta := []string{riding.Size}
	if gives := whenMountedText(p); gives != "" {
		meta = append(meta, strings.TrimPrefix(gives, "montado: "))
	}
	return &ridingLine{
		Name: "Montado: " + strings.ToLower(p.Name()) + " " + p.Tier,
		Meta: strings.Join(meta, " · "),
		Text: ridingRules(riding.Ginete, trained),
	}
}

// ridingRules são as regras de quem está montado (p261), escritas para o caso dele: com ou sem o Ginete, com ou
// sem treino em Cavalgar.
func ridingRules(ginete, trained bool) string {
	rules := []string{}
	if trained {
		rules = append(rules, "Treinado em Cavalgar, você recebe o benefício da montaria sem gastar a ação nem fazer o teste.")
	} else {
		rules = append(rules, "Sem treino em Cavalgar, guiar a montaria pede uma ação de movimento e Cavalgar CD 10 por turno: quem falha perde a ação, e quem falha por 5 ou mais cai e sofre 1d6 de dano.")
	}
	if ginete {
		rules = append(rules, "Com o Ginete, atacar à distância e lançar magias montado não tem penalidade, e sofrer dano não pede teste de Cavalgar.")
	} else {
		rules = append(rules,
			"O −2 no ataque à distância já está nas contas, e lançar magias montado conta como condição ruim.",
			"Ao sofrer dano, Cavalgar com CD igual ao dano: quem falha cai e sofre 1d6 de dano.")
	}
	return strings.Join(rules, " ") + " Se você caiu, quem diz é o mestre: desmonte aqui (p261)."
}
