package sheet

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"t20engine/domain/book"
)

// AS ESCOLHAS DAS HABILIDADES DE RAÇA (ALE-493): a Deformidade do lefou (p24) e
// o Vanguardista do kliren (p28).
//
// Elas espelham o `powerChoices` (decisão do dono): a habilidade declara a
// escolha no catálogo, e o que se escolheu mora no blob da raça —
// `raceAttributeChoices` da primária, a entrada da secundária em
// `secondaryRaceChoices` —, em `abilityPicks`, pelo id da habilidade. O blob
// guarda também a distribuição de atributo, e por isso toda escrita nele MESCLA
// a chave dela em vez de regravar o objeto.

const abilityPicksKey = "abilityPicks"

// tormentaSwap é o `swapFor` da Deformidade: um dos bônus vira um poder da
// Tormenta.
const tormentaSwap = "tormenta-power"

// RaceAbilityPicks são as escolhas de todas as raças que valem na ficha, pelo
// id da habilidade.
func RaceAbilityPicks(dto CharacterDTO) map[string][]string {
	out := map[string][]string{}
	for i, r := range dto.Races {
		blob, found := raceBlobOf(dto, i, r.Race)
		if !found {
			continue
		}
		for id, picks := range picksIn(blob) {
			out[id] = picks
		}
	}
	return out
}

// WithRaceAbilityPick liga ou desliga uma opção na habilidade: tocar o que já
// foi escolhido tira. Quem confere o resultado é o `WithChoicesValid`.
//
//	err := WithRaceAbilityPick(&dto, "lefou-deformidade", "Furtividade")
func WithRaceAbilityPick(dto *CharacterDTO, abilityID, option string) error {
	at, race := raceWithAbility(*dto, abilityID)
	if at < 0 {
		return fmt.Errorf("a habilidade %q não é de nenhuma raça desta ficha", abilityID)
	}
	blob, found := raceBlobOf(*dto, at, race)
	if !found {
		return fmt.Errorf("%s é raça secundária não aplicada: as habilidades dela não valem", book.RaceLabel(race))
	}
	picks := picksIn(blob)
	if i := slices.Index(picks[abilityID], option); i >= 0 {
		picks[abilityID] = slices.Delete(slices.Clone(picks[abilityID]), i, i+1)
		// Devolver a habilidade emprestada leva a escolha dela junto: escolha
		// de habilidade que a ficha não tem é recusada (ALE-504).
		delete(picks, option)
	} else {
		picks[abilityID] = append(picks[abilityID], option)
	}
	if len(picks[abilityID]) == 0 {
		delete(picks, abilityID)
	}
	raw, err := json.Marshal(picks)
	if err != nil {
		return err
	}
	blob[abilityPicksKey] = raw
	return writeRaceBlob(dto, at, race, blob)
}

// WithFloatingPicks grava a distribuição de atributo da raça primária no blob dela.
//
//	blob, err := WithFloatingPicks(dto.RaceAttributeChoices, []string{"for", "des", "con"})
func WithFloatingPicks(blob string, picks []string) (string, error) {
	raw, err := json.Marshal(picks)
	if err != nil {
		return "", err
	}
	return withRaceKey(blob, "floatingPicks", raw)
}

// WithAncestry grava a metade escolhida de uma raça de ascendência no blob da raça primária.
//
//	blob, err := WithAncestry(dto.RaceAttributeChoices, "elfo")
func WithAncestry(blob, ancestry string) (string, error) {
	raw, err := json.Marshal(ancestry)
	if err != nil {
		return "", err
	}
	return withRaceKey(blob, "ascendencia", raw)
}

// withRaceKey grava UMA chave no blob da raça primária, mantendo as outras: a
// distribuição de atributo e a ascendência moram com as escolhas das
// habilidades, e regravar o objeto as apagaria. As chaves são as que o motor lê
// no `rawRaceChoice`.
func withRaceKey(blob, key string, raw json.RawMessage) (string, error) {
	object := objectOf(blob)
	object[key] = raw
	out, err := json.Marshal(object)
	return string(out), err
}

// HasRaceAbilityPicks diz se algum blob de raça guarda escolha de habilidade —
// o atalho que poupa carregar a ficha nos gestos que podem invalidá-la.
func HasRaceAbilityPicks(raceAttributeChoices, secondaryRaceChoices string) bool {
	return strings.Contains(raceAttributeChoices, abilityPicksKey) ||
		strings.Contains(secondaryRaceChoices, abilityPicksKey)
}

// raceAbilityPicksFit confere as escolhas contra o catálogo e a ficha: só de
// habilidade que pede escolha, no máximo `count`, sem repetir; perícia do livro
// ou da ficha, Ofício que a ficha TEM, e no máximo um poder da Tormenta na
// troca — que não pode ser um poder que a ficha já escolheu.
func raceAbilityPicksFit(dto CharacterDTO) error {
	abilities := raceAbilitiesWithChoice(dto)
	for id, picks := range RaceAbilityPicks(dto) {
		ability, known := abilities[id]
		if !known {
			return fmt.Errorf("a habilidade %q não pede escolha, ou não é de uma raça desta ficha", id)
		}
		if err := abilityPicksFit(dto, ability, picks); err != nil {
			return err
		}
	}
	return nil
}

func abilityPicksFit(dto CharacterDTO, ability book.RaceAbility, picks []string) error {
	choice := *ability.Choice
	if len(picks) > choice.Count {
		return fmt.Errorf("%s escolhe %d, e ficariam %d: tire uma antes", ability.Name, choice.Count, len(picks))
	}
	swaps, generalPowers := 0, 0
	for i, pick := range picks {
		if slices.Contains(picks[:i], pick) {
			return fmt.Errorf("%s escolheu %s duas vezes", ability.Name, pick)
		}
		if choice.Kind == trainedOrPower {
			if _, _, ok := borrowableAbility(pick); ok {
				continue
			}
		}
		if choice.Kind == variantChoice {
			if !slices.ContainsFunc(ability.Variants, func(v book.AbilityVariant) bool { return v.ID == pick }) {
				return fmt.Errorf("%q não é variante de %s", pick, ability.Name)
			}
			continue
		}
		powerPick := (choice.SwapFor == tormentaSwap && isTormentaPower(pick)) ||
			(IsTrainedOrPower(choice) && isGeneralPower(pick))
		if powerPick {
			if choice.SwapFor == tormentaSwap {
				swaps++
			} else {
				generalPowers++
			}
			if slices.Contains(UnmarshalStrings(dto.ClassPowers), pick) {
				return fmt.Errorf("%s: %s já é poder escolhido desta ficha", ability.Name, book.GeneralPowers()[pick].Name)
			}
			continue
		}
		if err := pickIsSkill(dto, ability, choice.Kind, pick); err != nil {
			return err
		}
		// "Você se torna treinado" (p29): a escolhida FICA treinada, e
		// destreinar é recusado enquanto ela for a escolhida (decisão do dono).
		if IsTrainedOrPower(choice) && !trainedIn(dto, pick) {
			return fmt.Errorf("%s escolheu %s, e ela não seria treinada: tire-a da escolha antes", ability.Name, pick)
		}
	}
	if swaps > 1 {
		return fmt.Errorf("%s troca UM bônus por um poder da Tormenta, e há %d poderes", ability.Name, swaps)
	}
	if choice.Kind == trainedOrOnePower && generalPowers > 1 {
		return fmt.Errorf("%s troca só uma das perícias por um poder geral, e há %d poderes", ability.Name, generalPowers)
	}
	return nil
}

// pickIsSkill confere a perícia escolhida: `craft` é um Ofício que a ficha
// tem; `expertise` é perícia do livro ou da ficha.
func pickIsSkill(dto CharacterDTO, ability book.RaceAbility, kind, pick string) error {
	onSheet := slices.ContainsFunc(dto.Expertises, func(e ExpertiseDTO) bool { return e.Name == pick })
	if kind == "craft" {
		if !onSheet || !strings.HasPrefix(pick, "Ofício") {
			return fmt.Errorf("%s escolhe um Ofício que a ficha tem, e %q não seria um — crie-o na aba Perícias, ou tire-o da escolha antes",
				ability.Name, pick)
		}
		return nil
	}
	inBook := slices.ContainsFunc(book.Expertises(), func(e book.Expertise) bool { return e.Name == pick })
	if !inBook && !onSheet {
		return fmt.Errorf("%q não é perícia do livro nem desta ficha (%s)", pick, ability.Name)
	}
	return nil
}

// trainedOrPower é a escolha da Memória Póstuma (p29): uma perícia, que fica
// treinada, ou um poder geral — Combate, Destino, Magia ou Tormenta (decisão
// do dono; os Concedidos pedem devoção e moram em outro catálogo).
const trainedOrPower = "trained-or-power"

// trainedOrOnePower é a escolha do Versátil (p19): duas perícias, ou uma perícia e um poder
// geral. Ela é outro tipo porque a Memória Póstuma também toma habilidade de outra raça, e
// o Versátil não.
const trainedOrOnePower = "trained-or-one-power"

// IsTrainedOrPower diz se a escolha treina a perícia ou dá um poder geral: a da Memória
// Póstuma e a do Versátil.
func IsTrainedOrPower(choice book.PowerChoice) bool {
	return choice.Kind == trainedOrPower || choice.Kind == trainedOrOnePower
}

// BorrowsAbilities diz se a escolha também toma habilidade de outra raça (p29).
func BorrowsAbilities(choice book.PowerChoice) bool { return choice.Kind == trainedOrPower }

func isGeneralPower(id string) bool {
	_, found := book.GeneralPowers()[id]
	return found
}

func isTormentaPower(id string) bool {
	power, found := book.GeneralPowers()[id]
	return found && power.Kind == "tormenta"
}

// raceAbilitiesWithChoice são as habilidades com escolha das raças da ficha.
func raceAbilitiesWithChoice(dto CharacterDTO) map[string]book.RaceAbility {
	out := map[string]book.RaceAbility{}
	for _, r := range dto.Races {
		traits, found := book.RaceTraitsByKey()[r.Race]
		if !found {
			continue
		}
		for _, ability := range traits.Abilities {
			if ability.Choice != nil {
				out[ability.ID] = ability
			}
		}
	}
	// A emprestada que pede escolha a guarda como se fosse da raça (ALE-504).
	for id, b := range borrowedAbilities(dto) {
		if b.ability.Choice != nil {
			out[id] = b.ability
		}
	}
	return out
}

// raceWithAbility acha a raça da ficha que tem a habilidade, e a posição dela.
func raceWithAbility(dto CharacterDTO, abilityID string) (int, string) {
	for i, r := range dto.Races {
		traits, found := book.RaceTraitsByKey()[r.Race]
		if !found {
			continue
		}
		if slices.ContainsFunc(traits.Abilities, func(a book.RaceAbility) bool { return a.ID == abilityID }) {
			return i, r.Race
		}
	}
	if b, ok := borrowedAbilities(dto)[abilityID]; ok {
		return slices.IndexFunc(dto.Races, func(r RaceDTO) bool { return r.Race == b.by }), b.by
	}
	return -1, ""
}

// raceBlobOf é o blob da raça na posição `at`: o `raceAttributeChoices` da
// primária, ou a entrada da secundária — que só existe quando ela foi aplicada.
func raceBlobOf(dto CharacterDTO, at int, race string) (map[string]json.RawMessage, bool) {
	if at == 0 {
		return objectOf(dto.RaceAttributeChoices), true
	}
	for _, entry := range secondaryEntries(dto.SecondaryRaceChoices) {
		if raceOfEntry(entry) == race {
			return entry, true
		}
	}
	return nil, false
}

func writeRaceBlob(dto *CharacterDTO, at int, race string, blob map[string]json.RawMessage) error {
	if at == 0 {
		raw, err := json.Marshal(blob)
		dto.RaceAttributeChoices = string(raw)
		return err
	}
	entries := secondaryEntries(dto.SecondaryRaceChoices)
	for i, entry := range entries {
		if raceOfEntry(entry) == race {
			entries[i] = blob
		}
	}
	raw, err := json.Marshal(entries)
	dto.SecondaryRaceChoices = string(raw)
	return err
}

func picksIn(blob map[string]json.RawMessage) map[string][]string {
	picks := map[string][]string{}
	if raw, found := blob[abilityPicksKey]; found && json.Unmarshal(raw, &picks) != nil {
		return map[string][]string{}
	}
	return picks
}

// objectOf lê um blob de objeto; torto ou vazio vira objeto vazio, como os
// irmãos.
func objectOf(blob string) map[string]json.RawMessage {
	object := map[string]json.RawMessage{}
	if json.Unmarshal([]byte(blob), &object) != nil || object == nil {
		return map[string]json.RawMessage{}
	}
	return object
}

func secondaryEntries(blob string) []map[string]json.RawMessage {
	entries := []map[string]json.RawMessage{}
	if json.Unmarshal([]byte(blob), &entries) != nil {
		return []map[string]json.RawMessage{}
	}
	return entries
}

func raceOfEntry(entry map[string]json.RawMessage) string {
	var race string
	_ = json.Unmarshal(entry["race"], &race)
	return race
}

// RaceAbilityChoice é uma habilidade com escolha de uma raça da ficha, com o
// que já foi escolhido — o que o diálogo e a pendência leem.
type RaceAbilityChoice struct {
	Race    string
	Ability book.RaceAbility
	Picks   []string
}

// RaceAbilityChoices são as habilidades com escolha das raças que VALEM na
// ficha, na ordem das raças e do catálogo.
func RaceAbilityChoices(dto CharacterDTO) []RaceAbilityChoice {
	picks := RaceAbilityPicks(dto)
	out := []RaceAbilityChoice{}
	for i, r := range dto.Races {
		traits, found := book.RaceTraitsByKey()[r.Race]
		if _, applied := raceBlobOf(dto, i, r.Race); !found || !applied {
			continue
		}
		for _, ability := range traits.Abilities {
			if ability.Choice != nil {
				out = append(out, RaceAbilityChoice{Race: r.Race, Ability: ability, Picks: picks[ability.ID]})
			}
		}
		// A emprestada que pede escolha vem logo depois, no cartão da raça
		// que a tomou (ALE-504).
		borrowed := borrowedAbilities(dto)
		ids := make([]string, 0, len(borrowed))
		for id, b := range borrowed {
			if b.by == r.Race && b.ability.Choice != nil {
				ids = append(ids, id)
			}
		}
		slices.Sort(ids)
		for _, id := range ids {
			out = append(out, RaceAbilityChoice{Race: r.Race, Ability: borrowed[id].ability, Picks: picks[id]})
		}
	}
	return out
}

// TrainsOnPick diz se escolher `option` na habilidade TREINA a perícia — a
// Memória Póstuma (p29) e o Versátil (p19): "você se torna treinado". Devolve o nome da perícia a
// treinar, ou "" quando não há o que treinar (poder, perícia já treinada, ou a
// escolha que sai).
func TrainsOnPick(dto CharacterDTO, abilityID, option string) string {
	ability, known := raceAbilitiesWithChoice(dto)[abilityID]
	if !known || !IsTrainedOrPower(*ability.Choice) || isGeneralPower(option) || trainedIn(dto, option) {
		return ""
	}
	if _, _, borrowable := borrowableAbility(option); borrowable {
		return ""
	}
	if slices.Contains(RaceAbilityPicks(dto)[abilityID], option) {
		return ""
	}
	return option
}

// raceAncestry é a ascendência escolhida para a raça na posição `at` — a do
// suraggel, guardada com a distribuição de atributo (ALE-505).
func raceAncestry(dto CharacterDTO, at int, race string) string {
	blob, found := raceBlobOf(dto, at, race)
	if !found {
		return ""
	}
	var ancestry string
	_ = json.Unmarshal(blob["ascendencia"], &ancestry)
	return ancestry
}
