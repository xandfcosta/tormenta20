package character

import (
	"context"

	"t20engine/app"
	"t20engine/domain/sheet"
)

// AS PERÍCIAS E AS PROFICIÊNCIAS DA FICHA, como casos de uso (ADR 0017). Quem decide é a regra do `domain/sheet`;
// aqui se diz qual, e o que se confere antes.

// ToggleTraining liga ou desliga o treino de UMA perícia, e recusa o destreino que tiraria a ficha de uma escolha
// que nomeia a perícia (`sheet.KeepsChosenExpertises`).
//
//	err := commands.ToggleTraining(ctx, who, 7, "Iniciativa")
func (cmds Commands) ToggleTraining(ctx context.Context, who app.Caller, characterID int64, name string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "treinar a perícia",
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			if err := sheet.KeepsChosenExpertises(*dto, sheet.WithTrainingToggled(name)); err != nil {
				return err
			}
			return decision.ToggleExpertiseTraining(name)
		})
}

// SwapAttribute repõe a perícia em outro atributo.
func (cmds Commands) SwapAttribute(ctx context.Context, who app.Caller, characterID int64, name, attribute string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "trocar o atributo da perícia",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.SetExpertiseAttribute(name, attribute)
		})
}

// AddCraft acrescenta uma perícia que o livro não tem — o saber de um ferreiro, a arte de um marinheiro —, e
// devolve o id da linha (ADR 0016).
func (cmds Commands) AddCraft(
	ctx context.Context, who app.Caller, characterID int64, name, attribute string,
) (int64, error) {
	var decided *sheet.Decision
	var added int64
	err := cmds.decideOnSheet(ctx, who, characterID, "inventar a perícia",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) (err error) {
			decided = decision
			added, err = decision.AddCustomExpertise(name, attribute)
			return err
		})
	if err != nil {
		return 0, err
	}
	return decided.RecordedID(added), nil
}

// RemoveCraft apaga uma perícia INVENTADA pelo jogador, e recusa a que uma escolha nomeia.
func (cmds Commands) RemoveCraft(ctx context.Context, who app.Caller, characterID int64, name string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "apagar a perícia",
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			if err := sheet.KeepsChosenExpertises(*dto, sheet.WithoutCraft(name)); err != nil {
				return err
			}
			return decision.RemoveCustomExpertise(name)
		})
}

// ToggleProficiency liga ou desliga UMA categoria de proficiência. Manda a CATEGORIA e não o estado desejado, pela
// mesma razão do treino; qual entra e qual sai, e o que não se desmarca na mão, é do `sheet.ToggledProficiency`.
func (cmds Commands) ToggleProficiency(ctx context.Context, who app.Caller, characterID int64, category string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "marcar a proficiência",
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			after, err := sheet.ToggledProficiency(*dto, category)
			if err != nil {
				return err
			}
			return decision.SetProficiencies(after)
		})
}

// RestoreDefaultProficiencies joga fora os ajustes manuais: fica o que as origens dão
// (`sheet.ClassDefaultProficiencies`).
func (cmds Commands) RestoreDefaultProficiencies(ctx context.Context, who app.Caller, characterID int64) error {
	return cmds.decideOnSheet(ctx, who, characterID, "restaurar as proficiências",
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			return decision.SetProficiencies(sheet.ClassDefaultProficiencies(*dto))
		})
}
