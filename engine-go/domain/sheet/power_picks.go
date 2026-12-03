package sheet

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"t20engine/domain/book"
)

// AS ESCOLHAS DE UM PODER (ALE-491).
//
// O poder que pede uma escolha — o atributo do Aumento de Atributo (p38), o
// animal do Totem Espiritual (p42) — guarda o que foi escolhido em
// `powerChoices`, pelo id do poder. O motor lê dali o alvo do número
// (`engine.expandChoiceModifiers`).
//
// O REPETÍVEL ("você pode escolher este poder várias vezes") entra UMA vez em
// `classPowers` e uma vez por escolha aqui, e cada escolha ocupa uma vaga. A
// alternativa — o id repetido em `classPowers` — quebraria o conjunto que todo
// leitor dele supõe, e a escolha teria de se casar com a repetição por ordem.

// PowerPicks é o `powerChoices` da ficha, pelo id do poder. Coluna ruim degrada
// para "nenhuma escolha", como os irmãos.
func PowerPicks(blob string) map[string][]string {
	picks := map[string][]string{}
	if json.Unmarshal([]byte(blob), &picks) != nil {
		return map[string][]string{}
	}
	return picks
}

func marshalPowerPicks(picks map[string][]string) string {
	b, err := json.Marshal(picks)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// UsedPowerSlots são as vagas de poder que a ficha ocupa: uma por poder
// escolhido, uma por ESCOLHA no poder repetível, e uma por poder concedido além
// dos que a devoção dá (`ExtraGrantedPowers`).
//
//	// Aumento de Atributo em Força e em Sabedoria, e o Golpe Poderoso
//	UsedPowerSlots(dto) // 3
func UsedPowerSlots(dto CharacterDTO) int {
	picks := PowerPicks(dto.PowerChoices)
	used := ExtraGrantedPowers(dto)
	for _, id := range UnmarshalStrings(dto.ClassPowers) {
		power, chooses := book.PowerWithChoice(id)
		if chooses && power.Choice.Repeatable && len(picks[id]) > 1 {
			used += max(1, len(picks[id])-FreePicks(dto, power))
			continue
		}
		used++
	}
	return used
}

// FreePowerSlots são as vagas de poder que as classes abriram e nada ocupa.
func FreePowerSlots(dto CharacterDTO) int {
	slots := 0
	for _, c := range dto.Classes {
		slots += PowerSlots(c.Level)
	}
	return slots - UsedPowerSlots(dto)
}

// FreePicks são as escolhas do poder que NÃO custam vaga, porque o poder veio
// de fora da lista de escolhidos: o Foco em Perícia do Membro de Guilda (p92),
// o poder geral da Memória Póstuma e do Versátil (ALE-510). Uma por fonte.
func FreePicks(dto CharacterDTO, power book.ClassPower) int {
	free := 0
	for _, owned := range OwnedPowers(dto) {
		if owned.Source != PowerFromClass && owned.Source != PowerFromGeneral &&
			(owned.ID == power.ID || owned.Name == power.Name) {
			free++
		}
	}
	return free
}

// WithPowerPick acrescenta uma escolha ao poder. No poder que NÃO se repete, a
// escolha nova substitui a antiga: o Totem Espiritual tem um animal só. A
// escolha contada por atributo acumula opções DISTINTAS — as perícias do
// Especialista —, e quem a limita é o `ChosenExpertisesFit`; a de quantidade
// fixa também (as escolas, p44), e quem a limita é o `powerPicksFit`.
func WithPowerPick(blob, power, option string, choice book.PowerChoice) string {
	picks := PowerPicks(blob)
	switch {
	case choice.Repeatable || len(choice.CountLevels) > 0:
		picks[power] = append(picks[power], option)
	case choice.CountAttribute != "" || choice.Count > 0:
		if !slices.Contains(picks[power], option) {
			picks[power] = append(picks[power], option)
		}
	default:
		picks[power] = []string{option}
	}
	return marshalPowerPicks(picks)
}

// spellPicksFit confere as escolhas do Foco em Magia (p131): "uma magia que
// possa lançar" — uma do grimório — e "magias diferentes".
func spellPicksFit(dto CharacterDTO, power book.ClassPower, picks []string) error {
	caster := CasterOf(dto)
	for i, pick := range picks {
		if slices.Contains(picks[:i], pick) {
			return fmt.Errorf("%s já escolheu %s; cada vez é uma magia diferente", power.Name, book.SpellName(pick))
		}
		if !slices.ContainsFunc(dto.Spells, func(s SpellDTO) bool { return s.CatalogSpellID == pick }) {
			return fmt.Errorf("%s escolhe uma magia que a ficha possa lançar, e %s não está no grimório", power.Name, book.SpellName(pick))
		}
		if !caster.Spell(pick).ReachesTheCircle() {
			return fmt.Errorf("%s escolhe uma magia que a ficha possa lançar, e %s é de um círculo que ela ainda não alcança",
				power.Name, book.SpellName(pick))
		}
	}
	return nil
}

// powerPicksFit confere as escolhas: só de poder que a ficha tem — escolhido ou
// concedido pelo nível —, só opção que o livro oferece, e mais de uma só no
// poder repetível. A escolha que depende do treino ou do atributo da ficha tem
// conferência própria (`ChosenExpertisesFit`).
func powerPicksFit(dto CharacterDTO) error {
	// A POSSE é pelo id ou pelo NOME: o Foco em Perícia que a origem dá tem o
	// id do benefício, e a escolha mora no id do poder (ALE-510).
	owned := map[string]bool{}
	for _, p := range OwnedPowers(dto) {
		owned[p.ID], owned["name:"+p.Name] = true, true
	}
	for id, picks := range PowerPicks(dto.PowerChoices) {
		// A escolha do poder da ORIGEM é outra conta (`originPicksFit`).
		if isOriginPickKey(id) {
			continue
		}
		power, chooses := book.PowerWithChoice(id)
		if !chooses {
			return fmt.Errorf("o poder %q não pede escolha", id)
		}
		if !owned[id] && !owned["name:"+power.Name] {
			return fmt.Errorf("há escolha de %q, e a ficha não tem o poder", power.Name)
		}
		if power.Choice.CountAttribute != "" {
			continue
		}
		if count := power.Choice.Count; count > 0 && len(picks) > count {
			return fmt.Errorf("%s escolhe %d %ss, e ficariam %d: para mudar uma, use Trocar, em Por nível",
				power.Name, count, countedNoun(power.Choice.Kind), len(picks))
		}
		if len(picks) > 1 && !power.Choice.Repeatable && len(power.Choice.CountLevels) == 0 && power.Choice.Count == 0 {
			return fmt.Errorf("%q se escolhe uma vez só, e há %d escolhas", power.Name, len(picks))
		}
		if power.Choice.PairsWith != "" {
			if err := pairedPicksFit(dto, power, picks); err != nil {
				return err
			}
		} else if err := picksAreOptions(power, picks); err != nil {
			return err
		}
		if power.Choice.Kind == "proficiency" {
			if err := proficiencyPicksFit(dto, power, picks); err != nil {
				return err
			}
		}
		if power.Choice.RequiresProficiency {
			if err := weaponPicksFit(dto, power, picks); err != nil {
				return err
			}
		}
		if power.Choice.Kind == "spell" {
			if err := spellPicksFit(dto, power, picks); err != nil {
				return err
			}
		}
		if power.Choice.Kind == "companion" {
			if err := companionPicksFit(power, picks); err != nil {
				return err
			}
		}
		if err := amongPicksOfFit(dto, power, picks); err != nil {
			return err
		}
	}
	return nil
}

// companionPicksFit confere o Companheiro Animal repetido: "companheiros diferentes" (p61), e para a ficha o tipo é
// a única identidade do companheiro.
func companionPicksFit(power book.ClassPower, picks []string) error {
	for i, pick := range picks {
		if slices.Contains(picks[:i], pick) {
			return fmt.Errorf("%s já tem um companheiro %s; cada vez é um companheiro diferente (p61)", power.Name, optionName(power, pick))
		}
	}
	return nil
}

// pairedPicksFit confere a escolha em PAR, "companheiro:tipo novo" (o Companheiro Animal Aprimorado, p62): a
// primeira metade é uma escolha que o outro poder fez, e a segunda, uma opção desta que ela ainda não é.
func pairedPicksFit(dto CharacterDTO, power book.ClassPower, picks []string) error {
	of := PowerPicks(dto.PowerChoices)[power.Choice.PairsWith]
	for _, pick := range picks {
		owned, option, paired := book.PairedPick(pick)
		if !paired {
			return fmt.Errorf("%s escolhe o par \"companheiro:tipo\", e %q não é um par", power.Name, pick)
		}
		if !slices.Contains(of, owned) {
			return fmt.Errorf("%s aprimora um companheiro %s, que a ficha não tem", power.Name, optionName(power, owned))
		}
		if option == owned {
			return fmt.Errorf("%s dá a %s um segundo tipo, e %s é o tipo que ele já é", power.Name, optionName(power, owned), optionName(power, option))
		}
		if err := picksAreOptions(power, []string{option}); err != nil {
			return err
		}
	}
	return nil
}

// amongPicksOfFit confere a escolha que só vale entre as de outro poder: o Mestre em Escola pede
// "Especialista em Escola com a escola escolhida" (p38).
func amongPicksOfFit(dto CharacterDTO, power book.ClassPower, picks []string) error {
	from := power.Choice.AmongPicksOf
	if from == "" {
		return nil
	}
	allowed := PowerPicks(dto.PowerChoices)[from]
	for _, pick := range picks {
		if !slices.Contains(allowed, pick) {
			return fmt.Errorf("%s escolhe entre as escolhas de %s, e %s não é uma delas",
				power.Name, book.ClassPowers()[from].Name, optionName(power, pick))
		}
	}
	return nil
}

// optionName é o nome da opção na tela, ou o id quando a escolha não a conhece.
func optionName(power book.ClassPower, pick string) string {
	for _, o := range power.Choice.Offered() {
		if o.ID == pick {
			return o.Name
		}
	}
	return pick
}

// picksAreOptions recusa a escolha que o livro não oferece, dizendo quais são.
// A lista é a do `Offered`: a do verbete, ou as armas do catálogo.
func picksAreOptions(power book.ClassPower, picks []string) error {
	offered := power.Choice.Offered()
	if len(offered) == 0 {
		return fmt.Errorf("%s pede escolha e não oferece opção nenhuma", power.Name)
	}
	names := make([]string, 0, len(offered))
	for _, o := range offered {
		names = append(names, o.Name)
	}
	for _, pick := range picks {
		if !slices.ContainsFunc(offered, func(o book.PowerChoiceOption) bool { return o.ID == pick }) {
			return fmt.Errorf("%q não é opção de %s: as opções são %s",
				pick, power.Name, strings.Join(names, ", "))
		}
	}
	return nil
}
