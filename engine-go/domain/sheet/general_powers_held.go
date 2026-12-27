package sheet

import (
	"slices"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// OS PODERES GERAIS E OS DA TORMENTA DA FICHA. Quem diz quais são, e por onde vieram, é o motor (`PowersHeld`), a mesma lista
// que soma os modificadores; aqui se põe o nome, o texto e a página. Montada de novo aqui, a lista não sabia que o benefício
// "Sortudo" do Artista era o Sortudo.
type heldGeneralPowers struct {
	held []engine.HeldPower
	dto  CharacterDTO
}

// generalPowersHeldBy pergunta ao motor. A ficha sem as regras da mesa, ou com um blob torto, fica sem eles: ela não pode
// deixar de abrir por isso.
func generalPowersHeldBy(dto CharacterDTO) heldGeneralPowers {
	general := heldGeneralPowers{dto: dto}
	if dto.Ruleset == nil {
		return general
	}
	if ch, err := EngineCharacterFrom(dto); err == nil {
		general.held = dto.Ruleset.PowersHeld(ch)
	}
	return general
}

// firstFrom são as linhas dos poderes cuja primeira via é uma destas.
func (g heldGeneralPowers) firstFrom(provenances ...engine.PowerProvenance) []OwnedPower {
	outside := []OwnedPower{}
	for _, held := range g.held {
		power, found := book.GeneralPowers()[held.ID]
		if !found || !slices.Contains(provenances, held.Grants[0].From) {
			continue
		}
		source, owner := g.sourceOf(power, held.Grants[0])
		row := OwnedPower{
			ID: power.ID, Name: power.Name, Detail: power.Description,
			Source: source, Owner: owner, Page: power.BookPage, WordedEffects: power.WordedEffects,
		}
		for _, grant := range held.Grants[1:] {
			if also, _ := g.sourceOf(power, grant); also != row.Source && !slices.Contains(row.AlsoFrom, also) {
				row.AlsoFrom = append(row.AlsoFrom, also)
			}
		}
		outside = append(outside, row)
	}
	return outside
}

// sourceOf é a procedência como a ficha a diz, e quem deu. O poder que a origem dá é DELA, e não "poder geral"; o que a
// habilidade de raça deixou escolher continua geral, e a dona é a habilidade.
func (g heldGeneralPowers) sourceOf(power book.GeneralPower, grant engine.PowerGrant) (PowerSource, string) {
	switch grant.From {
	case engine.HeldByOriginPick, engine.HeldByOriginName:
		return PowerFromOrigin, book.Origins()[g.dto.Origin].Name
	case engine.HeldByRace:
		return sourceOfGeneral(power), raceAbilitiesWithChoice(g.dto)[grant.By].Name
	}
	return sourceOfGeneral(power), ""
}

// namedBy diz se o benefício da origem dá um destes poderes pelo nome.
func (g heldGeneralPowers) namedBy(benefitID string) bool {
	named := engine.PowerGrant{From: engine.HeldByOriginName, By: benefitID}
	return slices.ContainsFunc(g.held, func(held engine.HeldPower) bool { return slices.Contains(held.Grants, named) })
}

// grantsOutsideTheClass é quantas vias, fora a vaga da classe, dão o poder.
func (g heldGeneralPowers) grantsOutsideTheClass(id string) int {
	count := 0
	for _, held := range g.held {
		if held.ID != id {
			continue
		}
		for _, grant := range held.Grants {
			if grant.From != engine.HeldByClass {
				count++
			}
		}
	}
	return count
}
