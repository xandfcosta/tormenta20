package sheet

import (
	"cmp"
	"fmt"
	"slices"

	"t20engine/domain/book"
)

// AS ESCOLHAS QUE NÃO SÃO DE NÍVEL NENHUM.
//
// O poder que a origem, a raça ou o deus deu não saiu de uma vaga da classe, e a escolha dele também não: descer de
// nível não a leva, e trocá-la não abre a lista de poderes da classe. Ela fica no nível ZERO, e a vista "Por nível" a
// mostra num grupo próprio, porque para o poder que se repete o Trocar é o único jeito de mudá-la.

// outsideTheLevels são os índices das escolhas da ficha que não vêm de vaga de classe:
//
//   - a do poder que a ficha não pegou numa vaga: sem a linha do poder, ele só pode ter vindo de fora. A do poder de
//     CLASSE sem linha é a do automático, que tem nível;
//   - a parte de graça do poder que se repete, pego de fora e também numa vaga: a conta é a do `UsedPowerSlots`.
func outsideTheLevels(dto CharacterDTO) map[int]bool {
	inASlot := map[string]bool{}
	picksOf := map[string][]int{}
	for i, row := range dto.LevelChoices {
		switch row.Kind {
		case LevelKindPower:
			inASlot[row.Ref] = true
		case LevelKindPick:
			picksOf[row.Ref] = append(picksOf[row.Ref], i)
		}
	}
	outside := map[int]bool{}
	for ref, picks := range picksOf {
		if _, ofAClass := book.ClassPowers()[ref]; ofAClass {
			continue
		}
		free := len(picks)
		if inASlot[ref] {
			free = freeAmongPaid(dto, ref, len(picks))
		}
		// A que já não tem nível vem antes: trocar a de graça não pode empurrar a conta para a paga.
		slices.SortStableFunc(picks, func(a, b int) int {
			return cmp.Compare(min(dto.LevelChoices[a].Level, 1), min(dto.LevelChoices[b].Level, 1))
		})
		for _, i := range picks[:free] {
			outside[i] = true
		}
	}
	return outside
}

// freeAmongPaid são as escolhas de graça de um poder que TAMBÉM ocupa vaga: pelo menos uma delas é a paga.
func freeAmongPaid(dto CharacterDTO, ref string, picks int) int {
	power, chooses := book.PowerWithChoice(ref)
	if !chooses || !power.Choice.Repeatable || picks < 2 {
		return 0
	}
	return min(FreePicks(dto, power), picks-1)
}

// ChoicesOutsideTheLevels são as escolhas de fora dos níveis, como a vista "Por nível" as mostra.
//
//	ChoicesOutsideTheLevels(dto) // [{Name: "Poder de Combate (escolha)", Detail: "Estilo de Duas Armas"}]
func ChoicesOutsideTheLevels(dto CharacterDTO) []LevelLine {
	outside := outsideTheLevels(dto)
	lines := []LevelLine{}
	for i, row := range dto.LevelChoices {
		if !outside[i] {
			continue
		}
		if line, shown := levelLineOf(dto, row); shown {
			lines = append(lines, line)
		}
	}
	return lines
}

// isOutsideTheLevels diz se a escolha da linha `rowID` não é de nível nenhum.
func isOutsideTheLevels(dto CharacterDTO, rowID int64) bool {
	at := slices.IndexFunc(dto.LevelChoices, func(row LevelChoiceDTO) bool { return row.ID == rowID })
	return at >= 0 && outsideTheLevels(dto)[at]
}

// refuseAnotherPower recusa trocar a escolha de fora por outro poder: quem a deu deixou escolher naquele, e não numa
// vaga da classe.
func refuseAnotherPower(target LevelChoiceDTO, power string) error {
	if power == target.Ref {
		return nil
	}
	name, _ := powerShownAs(target.Ref)
	return fmt.Errorf("%s não veio de uma vaga da classe: dá para mudar a escolha dele, e não trocá-lo por outro poder", name)
}

// originPickBenefit é o benefício de origem que deixa escolher um poder, pelo id.
func originPickBenefit(id string) (book.OriginBenefit, bool) {
	for _, origin := range book.Origins() {
		for _, b := range OriginBenefitsOf(origin) {
			if b.ID == id && b.PowerPick != "" {
				return b, true
			}
		}
	}
	return book.OriginBenefit{}, false
}

// OriginPickOptions são os poderes que o benefício de origem `id` deixa escolher.
//
//	OriginPickOptions("origin-soldado-poder-poder-de-combate-escolha") // os poderes de combate, pelo nome
func OriginPickOptions(id string) []book.PowerChoiceOption {
	benefit, chooses := originPickBenefit(id)
	if !chooses {
		return nil
	}
	options := []book.PowerChoiceOption{}
	for _, power := range GeneralPowersOfKind(benefit.PowerPick) {
		options = append(options, book.PowerChoiceOption{ID: power.ID, Name: power.Name})
	}
	return options
}
