package sheet

import (
	"encoding/json"
	"fmt"
	"slices"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// OS GESTOS DE ESCOLHA DA ABA PODERES: o poder de classe, a escolha que um poder pede, o benefício da origem, o
// caminho da classe e a troca de uma escolha por nível. Cada um muda a ficha pelo funil (`changeChoices`), que
// confere a ficha inteira antes de escrever.

// PickClassPower escolhe o poder de classe `id` numa vaga. Só se troca, e não se remove (decisão do dono): a vaga
// nunca fica vazia, e o já escolhido muda pelo Trocar.
//
//	err := decision.PickClassPower("class.guerreiro.ataque-extra")
func (d *Decision) PickClassPower(id string) error {
	_, err := d.changeChoices(func(dto *CharacterDTO) error {
		if slices.Contains(UnmarshalStrings(dto.ClassPowers), id) {
			return fmt.Errorf("este poder já foi escolhido: para mudar, use Trocar, em Por nível")
		}
		dto.ClassPowers = idToggled(dto.ClassPowers, id)
		return nil
	})
	return err
}

// PickPowerOption faz a escolha `option` que o poder `id` pede — a perícia do Treinamento em Perícia, a
// proficiência do Proficiência. O poder que ainda não estava escolhido entra junto numa vaga, quando a escolha
// passa das que ele dá de graça.
//
//	err := decision.PickPowerOption("treinamento-em-pericia", "Cavalgar")
func (d *Decision) PickPowerOption(id, option string) error {
	power, chooses := book.PowerWithChoice(id)
	if !chooses {
		return fmt.Errorf("o poder %q não pede escolha", id)
	}
	// O Treinamento em Perícia TREINA a escolhida (p131): a conferência vê a ficha já treinada, e o treino entra
	// depois da escolha, como na Memória Póstuma. A perícia que já é treinada não tem o que ganhar.
	toTrain := ""
	chosen, err := d.changeChoices(func(dto *CharacterDTO) error {
		// O poder Proficiência (p129) dá o que a ficha ainda não tem.
		if power.Choice.Kind == "proficiency" && slices.Contains(UnmarshalStrings(dto.Proficiencies), option) {
			return fmt.Errorf("esta ficha já sabe usar %s; o %s dá uma proficiência que ela ainda não tem",
				book.ProficiencyLabel(option), power.Name)
		}
		if power.Choice.Kind == "untrained-expertise" {
			if slices.ContainsFunc(dto.Expertises, func(e ExpertiseDTO) bool { return e.Name == option && e.Trained }) {
				return fmt.Errorf("%s já é treinada; o %s treina uma perícia que ainda não é", option, power.Name)
			}
			toTrain = option
			dto.Expertises = trainedCopy(dto.Expertises, toTrain)
		}
		dto.PowerChoices = WithPowerPick(dto.PowerChoices, id, option, *power.Choice)
		// O poder CONCEDIDO pelo nível não entra na lista: ele não é escolha e não ocupa vaga — o Especialista. Nem
		// o que veio de FORA da lista enquanto as escolhas couberem nele: o Foco em Perícia do Membro de Guilda
		// escolhe a perícia sem gastar vaga.
		picked := len(PowerPicks(dto.PowerChoices)[id])
		if power.GrantedAtLevel == nil && picked > FreePicks(*dto, power) &&
			!slices.Contains(UnmarshalStrings(dto.ClassPowers), id) {
			dto.ClassPowers = idToggled(dto.ClassPowers, id)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if power.Choice.Kind == "proficiency" {
		return d.SetProficiencies(append(UnmarshalStrings(chosen.Proficiencies), PowerProficiencies(chosen.PowerChoices)...))
	}
	if toTrain == "" {
		return nil
	}
	return d.ToggleExpertiseTraining(toTrain)
}

// PickOriginBenefit liga ou desliga o benefício `id` da origem. DESMARCADO, ele leva a escolha de poder dele junto:
// órfã, ela seria recusada.
func (d *Decision) PickOriginBenefit(id string) error {
	_, err := d.changeChoices(func(dto *CharacterDTO) error {
		dto.OriginChoices = idToggled(dto.OriginChoices, id)
		if !slices.Contains(UnmarshalStrings(dto.OriginChoices), id) {
			dto.PowerChoices = WithoutOriginPowerPick(dto.PowerChoices, id)
		}
		return nil
	})
	return err
}

// PickOriginPower escolhe o poder `power` que o benefício `benefit` da origem deixa escolher.
func (d *Decision) PickOriginPower(benefit, power string) error {
	_, err := d.changeChoices(func(dto *CharacterDTO) error {
		dto.PowerChoices = WithOriginPowerPick(dto.PowerChoices, benefit, power)
		return nil
	})
	return err
}

// PickClassPath escolhe o caminho `path` da classe `class`.
//
//	err := decision.PickClassPath("Arcanista", "mago")
func (d *Decision) PickClassPath(class, path string) error {
	_, err := d.changeChoices(func(dto *CharacterDTO) error {
		dto.ClassChoices = withClassPath(dto.ClassChoices, class, path)
		return nil
	})
	return err
}

// SwapChoice troca a escolha da linha `rowID` pelo poder `power` (e a escolha `option` dele, quando pede), no mesmo
// nível, e leva ao treino e às proficiências o que entrou e saiu. Recusa o que deixaria a ficha fora do livro
// (`SwapLevelChoice`).
func (d *Decision) SwapChoice(rowID int64, power, option string) error {
	before, err := d.Sheet()
	if err != nil {
		return err
	}
	swap, err := SwapLevelChoice(before, rowID, power, option)
	if err != nil {
		return err
	}
	if err := d.applyLevelSwap(swap); err != nil {
		return err
	}
	return d.SettlePickEffects(before, swap.Removed, swap.Added)
}

// FreeChoice libera a escolha da linha `rowID`, a que impede o atributo de baixar (`FreeLevelChoice`). A perícia
// continua treinada, e por isso o treino não acompanha, ao contrário da troca: o Especialista escolhe entre as
// treinadas, e não as treina (p73).
func (d *Decision) FreeChoice(rowID int64) error {
	before, err := d.Sheet()
	if err != nil {
		return err
	}
	freed, err := FreeLevelChoice(before, rowID)
	if err != nil {
		return err
	}
	return d.applyLevelSwap(freed)
}

// applyLevelSwap escreve a troca planejada e situa as escolhas sobre ela.
func (d *Decision) applyLevelSwap(swap LevelSwap) error {
	if err := d.add(LevelChoiceSwapped{RemovedIDs: swap.RemoveIDs, Added: d.newLevelChoiceRows(swap.Add)}); err != nil {
		return err
	}
	return d.PlaceLevelChoices()
}

// idToggled liga ou desliga um id numa lista guardada como blob.
func idToggled(blob, id string) string {
	after := []string{}
	had := false
	for _, now := range UnmarshalStrings(blob) {
		if now == id {
			had = true
			continue
		}
		after = append(after, now)
	}
	if !had {
		after = append(after, id)
	}
	return MarshalStrings(&after)
}

// trainedCopy é a lista de perícias com `skill` treinada, numa cópia.
func trainedCopy(expertises []ExpertiseDTO, skill string) []ExpertiseDTO {
	out := slices.Clone(expertises)
	for i := range out {
		if out[i].Name == skill {
			out[i].Trained = true
		}
	}
	return out
}

// withClassPath escreve o caminho no blob de escolhas de classe. O blob ilegível recomeça vazio, e o que não se
// escreve fica como estava.
func withClassPath(blob, class, path string) string {
	choices := map[string]engine.ClassChoiceSelections{}
	_ = json.Unmarshal([]byte(blob), &choices)
	ofClass := choices[class]
	ofClass.Path = path
	choices[class] = ofClass
	after, err := json.Marshal(choices)
	if err != nil {
		return blob
	}
	return string(after)
}
