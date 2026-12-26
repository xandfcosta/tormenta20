package engine

import (
	"fmt"
	"slices"
)

// Regras puras, sem catálogo: montagem dos modificadores de raça e de origem,
// resolução de atributo, proficiência de item, a conta de Carisma da Tormenta e
// a posse de poder de classe. Todas operam sobre os valores recebidos — sem
// global.

// raceModifiers monta os bônus de atributo como mods `attribute`, e depois os
// modificadores de cada habilidade mais os da variante escolhida.
func raceModifiers(race *RaceDefinition, variantChoices map[string]bool, ancestry string) []Modifier {
	out := []Modifier{}
	for _, attr := range AttributeKeys {
		amount, ok := race.AttributeBonuses[attr]
		if !ok || amount == 0 {
			continue
		}
		out = append(out, Modifier{
			Target:    ModifierTarget{K: "attribute", Name: attr},
			Amount:    amount,
			BonusType: "untyped",
			Note:      race.Name,
		})
	}
	for _, ability := range race.Abilities {
		// A habilidade com escolha só soma pelo que foi escolhido
		// (`abilityChoiceModifiers`): o molde dela não tem alvo.
		if ability.Choice != nil {
			continue
		}
		// A habilidade da OUTRA ascendência não vale (p31, ALE-505).
		if ability.Ancestry != "" && ability.Ancestry != ancestry {
			continue
		}
		out = append(out, ability.Modifiers...)
		if len(ability.Variants) == 0 {
			continue
		}
		for _, v := range ability.Variants {
			if variantChoices[v.ID] {
				out = append(out, v.Modifiers...)
				break
			}
		}
	}
	return out
}

// chosenBenefits são os benefícios que a ficha escolheu da origem, na ordem do livro, com o poder único no fim.
func (o *OriginDefinition) chosenBenefits(chosen map[string]bool) []OriginBenefit {
	return slices.DeleteFunc(append(slices.Clone(o.Benefits), o.UniquePower), func(b OriginBenefit) bool { return !chosen[b.ID] })
}

// originModifiers soma os modificadores dos benefícios escolhidos (benefícios e
// depois poderUnico), e a ORDEM importa: o oráculo compara byte a byte.
// O poder que a ficha também tem por outra via soma por ela, e não de novo aqui.
func originModifiers(
	origin *OriginDefinition, choiceSet, countedElsewhere map[string]bool,
	powerByUid func(string) *GeneralPower,
) []Modifier {
	out := []Modifier{}
	for _, benefit := range origin.chosenBenefits(choiceSet) {
		// O benefício que APONTA não tem modificador próprio: a regra é a do
		// poder geral, uma vez só (ALE-401).
		if benefit.PowerUid != "" {
			if p := powerByUid(benefit.PowerUid); p != nil && !countedElsewhere[p.ID] {
				out = append(out, p.Modifiers...)
			}
			continue
		}
		if benefit.Expertise != "" {
			out = append(out, Modifier{
				Target: ModifierTarget{K: "trained", Name: benefit.Expertise}, Amount: 1, BonusType: "untyped",
			})
		}
		out = append(out, benefit.Modifiers...)
	}
	return out
}

// resolveAttributeDeltas resolve o `atributoMod` de uma raça numa lista ORDENADA
// de deltas — a ordem em que o oráculo os compara byte a byte. Escolha inválida
// volta como erro, e quem chama o engole em "nenhum mod": coluna ruim degrada a
// ficha, nunca a quebra.
func resolveAttributeDeltas(race *RaceAttributeEntry, floatingPicks []string, ancestry string) ([]attrDelta, error) {
	mod := race.AttributeMod
	switch mod.Kind {
	case "fixed":
		return mod.Mods.pairs, nil
	case "floating":
		return resolveFloating(race, mod, floatingPicks)
	default: // subraca-gated
		variant, ok := mod.Variants[ancestry]
		if ancestry == "" || !ok {
			return nil, fmt.Errorf(
				"resolveAtributoMod: %s requires a valid ascendência, got %q", race.Name, ancestry)
		}
		return variant.pairs, nil
	}
}

func resolveFloating(race *RaceAttributeEntry, mod AttributeMod, picks []string) ([]attrDelta, error) {
	if len(picks) != mod.Count {
		return nil, fmt.Errorf(
			"resolveAtributoMod: %s requires exactly %d floating picks, got %d",
			race.Name, mod.Count, len(picks))
	}
	if hasDuplicates(picks) {
		return nil, fmt.Errorf("resolveAtributoMod: %s floating picks must be distinct", race.Name)
	}
	if mod.Exclude != "" && contains(picks, mod.Exclude) {
		return nil, fmt.Errorf(
			"resolveAtributoMod: %s cannot place +%d in %s", race.Name, mod.Value, mod.Exclude)
	}
	result := make([]attrDelta, 0, len(picks)+1)
	for _, a := range picks {
		result = append(result, attrDelta{attr: a, amount: mod.Value})
	}
	if mod.Penalty != nil {
		result = append(result, attrDelta{attr: mod.Penalty.Attribute, amount: mod.Penalty.Value})
	}
	return result, nil
}

// RaceAttributeChoiceIsComplete diz se a raça JÁ recebeu a escolha de atributo
// que ela pede — o `+1 ×3` do humano, a ascendência do suraggel.
//
// Exportada porque a ficha precisa mostrar essa pendência, e a forja promete por
// escrito "dá para criar assim e terminar na ficha". Ela PERGUNTA em vez de
// repetir a condição: quantas escolhas cada raça pede, que elas sejam distintas
// e qual atributo é proibido já está no `resolveFloating`, e uma segunda cópia
// divergiria no dia em que uma raça nova tivesse uma quarta condição.
//
// Raça desconhecida conta como completa: não dá para cobrar escolha de uma raça
// que o catálogo não tem.
func (c *Catalogs) RaceAttributeChoiceIsComplete(raceID, choicesJSON string) bool {
	race := c.raceEntryByID(raceID)
	if race == nil {
		return true
	}
	choice := parseRaceAttributeChoices(choicesJSON)
	_, err := resolveAttributeDeltas(race, choice.floatingPicks, choice.ancestry)
	return err == nil
}

// RequiredProficiency é a proficiência que um item exige para ser usado sem
// penalidade, ou "" quando ele não exige nenhuma.
//
// Exportada porque a Mochila marca o item equipado SEM proficiência, e essa
// marca tem de sair da MESMA tabela que decide a penalidade do motor. Uma
// segunda cópia daria uma tela que avisa sobre um item e um motor que penaliza
// outro.
func RequiredProficiency(item *CatalogItem) string { return requiredProficiency(item) }

// requiredProficiency é a tabela: a proficiência que um item exige para ser
// usado sem penalidade, ou "" para nenhuma.
func requiredProficiency(item *CatalogItem) string { return ProficiencyForCategory(item.Category) }

// ProficiencyForCategory é a proficiência que a categoria do item pede (p142, p148), vazia quando não pede.
//
//	engine.ProficiencyForCategory("weapon-martial") // "armas-marciais"
func ProficiencyForCategory(category string) string {
	switch category {
	case "weapon-simple":
		return "armas-simples"
	case "weapon-martial":
		return "armas-marciais"
	case "weapon-exotic":
		return "armas-exoticas"
	case "weapon-firearm":
		return "armas-de-fogo"
	case "armor-light":
		return "armaduras-leves"
	case "armor-heavy":
		return "armaduras-pesadas"
	case "shield":
		return "escudos"
	}
	return ""
}

// carismaLossFromPowers mora no tormenta.go — a camada de coleta a reusa.

// OwnsClassPower é a REGRA de posse de um poder de classe: automático pelo
// nível, escolhido pelo id, ou concedido por uma escolha da classe (o caminho
// do arcanista, o deus do clérigo).
//
// Exportada porque a aba Poderes lista o que o personagem TEM, e essa lista
// precisa ser a mesma que a derivação soma. Uma segunda leitura daria uma tela
// mostrando um poder que a ficha não conta — ou o contrário, que é pior, porque
// o número aparece sem explicação.
func OwnsClassPower(
	power *ClassPower,
	classLevel int,
	chosen map[string]bool,
	choice ClassChoiceSelections,
) bool {
	return ownsClassPower(power, classLevel, chosen, choice)
}

// ownsClassPower: automático pelo nível, eletivo pelo id escolhido (desde que a
// classe tenha o nível mínimo do poder), ou concedido
// por um valor casado em `classChoices`.
func ownsClassPower(
	power *ClassPower,
	classLevel int,
	chosen map[string]bool,
	choice ClassChoiceSelections,
) bool {
	if power.GrantedAtLevel != nil && *power.GrantedAtLevel <= classLevel {
		return true
	}
	if chosen[power.ID] {
		return classLevel >= power.MinLevel
	}
	if power.GrantedByChoice == nil {
		return false
	}
	return choice.value(power.GrantedByChoice.Field) == power.GrantedByChoice.Value
}

// ClassChoiceSelections são as escolhas de UMA classe. A devoção não é uma delas: é o deus da ficha.
type ClassChoiceSelections struct {
	Path string `json:"caminho"`
}

func (s ClassChoiceSelections) value(field string) string {
	if field == "caminho" {
		return s.Path
	}
	return ""
}
