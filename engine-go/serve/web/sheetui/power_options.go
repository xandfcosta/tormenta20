package sheetui

import (
	"slices"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
)

// AS OPÇÕES DE CADA ESCOLHA DE PODER: o que o diálogo oferece, dado o que a
// ficha já tem. Mora à parte da montagem do diálogo porque muda por outra
// razão — cada poder novo com escolha traz a sua regra de oferta (ALE-510).

// optionsOf monta as opções do poder com a contagem do que já foi escolhido.
//
// A escolha de perícia TREINADA oferece só as treinadas da ficha: o Foco em
// Perícia pede o treino como pré-requisito (p130), e oferecer a sem treino é
// desenhar uma recusa. As que DÃO o que falta — o Treinamento em Perícia e a
// Proficiência — oferecem só o que a ficha ainda não tem, mais o que elas
// mesmas deram, para poder ser tirado. `owned` é o que a ficha já tem: as
// perícias treinadas e as proficiências (`ownedOptionsOf`).
//
// A escolha que só vale entre as de outro poder oferece só aquelas: o Mestre em Escola, as escolas do
// Especialista (p38). Por isso `allPicks` é o mapa inteiro, e não só as escolhas deste poder.
func optionsOf(p book.ClassPower, allPicks map[string][]string, owned map[string]bool) []powerOption {
	if p.Choice == nil {
		return nil
	}
	if p.Choice.PairsWith != "" {
		return pairedOptionsOf(p, allPicks)
	}
	picks := allPicks[p.ID]
	offered := p.Choice.Offered()
	out := make([]powerOption, 0, len(offered))
	for _, o := range offered {
		// O Foco em Perícia pede perícia treinada e o Foco em Magia, magia do
		// grimório: as duas escolhem do que a ficha JÁ tem.
		if (p.Choice.Kind == "trained-expertise" || p.Choice.Kind == "spell") && !owned[o.ID] {
			continue
		}
		// E o Foco em Arma só alcança a arma natural que a ficha tem.
		if o.NaturalWeapon && !owned[o.ID] {
			continue
		}
		if from := p.Choice.AmongPicksOf; from != "" && !slices.Contains(allPicks[from], o.ID) {
			continue
		}
		count := countOf(picks, o.ID)
		gives := p.Choice.Kind == "untrained-expertise" || p.Choice.Kind == "proficiency"
		if gives && owned[o.ID] && count == 0 {
			continue
		}
		out = append(out, powerOption{Value: o.ID, Label: o.Name, Count: count})
	}
	return out
}

// pairedOptionsOf são as opções da escolha em PAR (o Companheiro Animal Aprimorado, p62): um item por escolha
// do outro poder e opção desta que ela ainda não é — "Guardião → Fortão" (decisão do dono). O nome do companheiro
// sai das opções do poder que o deu.
func pairedOptionsOf(p book.ClassPower, allPicks map[string][]string) []powerOption {
	names := map[string]string{}
	if of, known := book.ClassPowers()[p.Choice.PairsWith]; known && of.Choice != nil {
		for _, o := range of.Choice.Offered() {
			names[o.ID] = o.Name
		}
	}
	out := []powerOption{}
	for _, owned := range allPicks[p.Choice.PairsWith] {
		for _, o := range p.Choice.Offered() {
			if o.ID == owned {
				continue
			}
			value := owned + ":" + o.ID
			out = append(out, powerOption{Value: value, Label: names[owned] + " → " + o.Name, Count: countOf(allPicks[p.ID], value)})
		}
	}
	return out
}

// countOf é quantas vezes a escolha foi feita.
func countOf(picks []string, value string) int {
	count := 0
	for _, pick := range picks {
		if pick == value {
			count++
		}
	}
	return count
}

// ownedOptionsOf é o que a ficha já tem entre as opções de escolha: as perícias
// treinadas, as proficiências, as magias do grimório e as armas naturais. As
// famílias não colidem — "Luta", "armas-marciais", "bola-de-fogo" e
// "minotauro-chifres" —, então um conjunto só serve a todas.
func ownedOptionsOf(dto sheet.CharacterDTO) map[string]bool {
	out := sheet.ToStringSet(sheet.UnmarshalStrings(dto.Proficiencies))
	// A magia conta como "tida" quando a ficha a LANÇA: a do grimório acima do
	// círculo alcançado fica fora do Foco em Magia (p131).
	caster := sheet.CasterOf(dto)
	for _, spell := range dto.Spells {
		if caster.Spell(spell.CatalogSpellID).ReachesTheCircle() {
			out[spell.CatalogSpellID] = true
		}
	}
	if dto.Ruleset != nil {
		if ec, err := sheet.EngineCharacterFrom(dto); err == nil {
			for _, source := range dto.Ruleset.NaturalWeaponSources(ec) {
				out[source] = true
			}
		}
	}
	for _, e := range dto.Expertises {
		if e.Trained {
			out[e.Name] = true
		}
	}
	return out
}
