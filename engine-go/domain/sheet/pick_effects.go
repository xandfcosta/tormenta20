package sheet

import (
	"context"
	"slices"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/infra/db/sqlcgen"
)

// SettlePickEffects acerta o treino e as proficiências das escolhas que entraram e saíram, dentro da transação de
// quem chama. Ver `Decision.SettlePickEffects`.
func SettlePickEffects(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, before CharacterDTO, removed, added []LevelChoiceDTO,
) error {
	decision, _, err := DecideOnSheet(ctx, q, cat, before.ID)
	if err != nil {
		return err
	}
	if err := decision.SettlePickEffects(before, removed, added); err != nil {
		return err
	}
	return RecordDecision(ctx, q, decision)
}

// SettlePickEffects leva ao treino e às proficiências o que entrou e saiu das escolhas, comparando com a ficha
// `before`, a de antes do gesto. A proficiência marcada à mão fica: só sai a que o poder dava e que nada mais
// concede.
func (d *Decision) SettlePickEffects(before CharacterDTO, removed, added []LevelChoiceDTO) error {
	wants := map[string]bool{}
	for _, pick := range removed {
		wants[pickTraining(pick)] = false
	}
	for _, pick := range added {
		wants[pickTraining(pick)] = true
	}
	delete(wants, "")
	for _, expertise := range before.Expertises {
		if want, moved := wants[expertise.Name]; moved && want != expertise.Trained {
			if err := d.ToggleExpertiseTraining(expertise.Name); err != nil {
				return err
			}
		}
	}
	after, err := d.Sheet()
	if err != nil {
		return err
	}
	lost, gained := PowerProficiencies(before.PowerChoices), PowerProficiencies(after.PowerChoices)
	if slices.Equal(lost, gained) {
		return nil
	}
	kept := []string{}
	for _, key := range UnmarshalStrings(after.Proficiencies) {
		if !slices.Contains(lost, key) || len(ProficiencyGranters(after, key)) > 0 {
			kept = append(kept, key)
		}
	}
	for _, key := range gained {
		if !slices.Contains(kept, key) {
			kept = append(kept, key)
		}
	}
	return d.SetProficiencies(kept)
}

// pickTraining é a perícia que esta escolha treina, quando treina (p131).
func pickTraining(pick LevelChoiceDTO) string {
	power, chooses := book.PowerWithChoice(pick.Ref)
	if pick.Kind != LevelKindPick || !chooses || power.Choice.Kind != "untrained-expertise" {
		return ""
	}
	return pick.Pick
}

// SettleLevelChange fecha o degrau de nível que a decisão acabou de dar — a classe que sobe, desce, sai ou entra —
// sobre a ficha `before`, a de antes do gesto: as escolhas se re-situam sobre o nível novo, as que saíram com
// `removed` levam o treino e as proficiências que davam, e o PV segue o máximo novo (p236).
//
// O máximo novo é o da ficha que a decisão já tem, e não o de uma ficha projetada à mão: a projeção que só mudasse
// a classe deixaria de fora o que o nível novo traz junto, como as escolhas automáticas dele.
//
//	if err := decision.SetClassLevel(class, from, to, total); err != nil { return err }
//	return decision.SettleLevelChange(dto, nil)
func (d *Decision) SettleLevelChange(before CharacterDTO, removed []LevelChoiceDTO) error {
	if err := d.PlaceLevelChoices(); err != nil {
		return err
	}
	if len(removed) > 0 {
		if err := d.SettlePickEffects(before, removed, nil); err != nil {
			return err
		}
	}
	after, err := d.Sheet()
	if err != nil {
		return err
	}
	return d.FollowMaximumChange(before, after)
}
