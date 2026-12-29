package sheet

import (
	"fmt"
	"slices"
)

// O TREINAMENTO, como decisões (p277). A ficha mostra a conta dos três testes, e quem diz se o treino passou é a mesa: o
// gesto daqui só anota o benefício.

// TrainingAsk é o benefício pedido. Power é a habilidade do nível ou o poder da vaga dele, e Option, a escolha do poder.
type TrainingAsk struct {
	Class   string
	Benefit string
	Power   string
	Option  string
}

// ReceiveTraining dá ao personagem um benefício do próximo nível. Cada um se recebe uma vez, e todos são da mesma classe.
// Na mesa em que o treino não acaba ao subir, o quarto sobe o nível na hora.
//
//	err := d.ReceiveTraining(sheet.TrainingAsk{Class: "Guerreiro", Benefit: sheet.TrainedHitPoints})
func (d *Decision) ReceiveTraining(ask TrainingAsk) error {
	before, err := d.Sheet()
	if err != nil {
		return err
	}
	offer, err := TrainingOfferOf(before, ask.Class)
	if err != nil {
		return err
	}
	for _, trained := range TrainedBenefitsOf(before) {
		if trained.Benefit == ask.Benefit {
			return fmt.Errorf("%s já foi treinado: cada treino dá um benefício diferente", trained.Name)
		}
	}
	if ask.Benefit == TrainedExpertises && !offer.GivesExpertises {
		return fmt.Errorf("o nível %d é ímpar, e só o nível par dá +1 em todas as perícias", offer.Level)
	}
	fact := TrainingReceived{Class: ask.Class, Benefit: ask.Benefit}
	var chosen []LevelChoiceDTO
	if ask.Benefit == TrainedAbility {
		fact.Ability = ask.Power
		if !slices.ContainsFunc(offer.Abilities, func(ability OwnedPower) bool { return ability.ID == ask.Power }) {
			if !offer.GivesPower {
				return fmt.Errorf("o %dº nível de %s não dá vaga de poder", offer.ClassLevel, ask.Class)
			}
			if chosen, err = trainedPowerRows(before, ask.Class, ask.Power, ask.Option); err != nil {
				return err
			}
			fact.Added = d.newLevelChoiceRows(chosen)
		}
	}
	if err := d.add(fact); err != nil {
		return err
	}
	if err := d.settleTraining(before, nil, chosen); err != nil || !NextBenefitRaisesTheLevel(before) {
		return err
	}
	trained, err := d.Sheet()
	if err != nil {
		return err
	}
	return raiseClass(d, trained, ask.Class, offer.ClassLevel-1, offer.ClassLevel, nil)
}

// UndoTraining desfaz o benefício treinado `benefit`: o treino marcado por engano, ou que a mesa voltou atrás.
//
//	err := d.UndoTraining(sheet.TrainedHitPoints)
func (d *Decision) UndoTraining(benefit string) error {
	before, err := d.Sheet()
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(TrainedBenefitsOf(before), func(b TrainedBenefit) bool { return b.Benefit == benefit }) {
		return fmt.Errorf("a ficha não tem o benefício %q treinado para desfazer", benefit)
	}
	var removed []LevelChoiceDTO
	if benefit == TrainedAbility {
		removed = trainedRows(before)
		if err := d.closeTrainedPath(before); err != nil {
			return err
		}
	}
	if err := d.add(TrainingUndone{Benefit: benefit, RemovedIDs: levelRowIDs(removed)}); err != nil {
		return err
	}
	return d.settleTraining(before, removed, nil)
}

// loseTraining tira o treino inteiro, quando o nível muda por outro caminho que não a classe dele. O PV fica com quem
// fecha o degrau (`SettleLevelChange`).
func (d *Decision) loseTraining(before CharacterDTO) error {
	removed := trainedRows(before)
	if err := d.closeTrainedPath(before); err != nil {
		return err
	}
	if err := d.add(TrainingLost{RemovedIDs: levelRowIDs(removed)}); err != nil {
		return err
	}
	return d.SettlePickEffects(before, removed, nil)
}

// closeTrainedPath apaga o caminho escolhido pela habilidade treinada que sai: sem ela, o nível ainda não o abre.
func (d *Decision) closeTrainedPath(before CharacterDTO) error {
	training := before.Training
	if training.Ability == "" || classPaths[training.ClassName].Ability != training.Ability {
		return nil
	}
	return d.closePath(before.ClassChoices, training.ClassName)
}

// settleTraining situa as escolhas, como todo gesto que as escreve, e leva ao treino de perícia, às proficiências e ao PV
// o que o benefício mudou.
func (d *Decision) settleTraining(before CharacterDTO, removed, added []LevelChoiceDTO) error {
	if err := d.PlaceLevelChoices(); err != nil {
		return err
	}
	if err := d.SettlePickEffects(before, removed, added); err != nil {
		return err
	}
	after, err := d.Sheet()
	if err != nil {
		return err
	}
	return d.FollowMaximumChange(before, after)
}

func levelRowIDs(rows []LevelChoiceDTO) []int64 {
	var ids []int64
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	return ids
}
