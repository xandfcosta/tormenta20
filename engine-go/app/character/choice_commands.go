package character

import (
	"context"

	"t20engine/app"
	"t20engine/domain/sheet"
)

// OS GESTOS DE ESCOLHA DA ABA PODERES são comandos da ficha. A regra do livro é da decisão
// (`power_choice_decisions.go` e `race_choice_decisions.go`, no domínio); aqui mora só QUEM pede: o alcance da
// ficha.

// PickClassPower escolhe um poder de classe numa vaga. Ver `sheet.Decision.PickClassPower`.
func (cmds Commands) PickClassPower(ctx context.Context, who app.Caller, characterID int64, powerID string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "escolher o poder "+powerID,
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error { return decision.PickClassPower(powerID) })
}

// PickPowerOption faz a escolha que um poder pede. Ver `sheet.Decision.PickPowerOption`.
func (cmds Commands) PickPowerOption(
	ctx context.Context, who app.Caller, characterID int64, powerID, option string,
) error {
	return cmds.decideOnSheet(ctx, who, characterID, "escolher "+option+" em "+powerID,
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.PickPowerOption(powerID, option)
		})
}

// PickOriginBenefit liga ou desliga um benefício da origem. Ver `sheet.Decision.PickOriginBenefit`.
func (cmds Commands) PickOriginBenefit(ctx context.Context, who app.Caller, characterID int64, benefit string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "escolher o benefício "+benefit,
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.PickOriginBenefit(benefit)
		})
}

// PickOriginPower escolhe o poder que um benefício da origem deixa escolher. Ver `sheet.Decision.PickOriginPower`.
func (cmds Commands) PickOriginPower(
	ctx context.Context, who app.Caller, characterID int64, benefit, powerID string,
) error {
	return cmds.decideOnSheet(ctx, who, characterID, "escolher o poder "+powerID+" da origem",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.PickOriginPower(benefit, powerID)
		})
}

// PickClassPath escolhe o caminho de uma classe. Ver `sheet.Decision.PickClassPath`.
func (cmds Commands) PickClassPath(ctx context.Context, who app.Caller, characterID int64, class, path string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "escolher o caminho de "+class,
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.PickClassPath(class, path)
		})
}

// SwapChoice troca uma escolha por nível por outra, no mesmo nível. Ver `sheet.Decision.SwapChoice`.
func (cmds Commands) SwapChoice(
	ctx context.Context, who app.Caller, characterID, rowID int64, powerID, option string,
) error {
	return cmds.decideOnSheet(ctx, who, characterID, "trocar a escolha",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.SwapChoice(rowID, powerID, option)
		})
}

// FreeChoice libera a vaga de uma escolha por nível. Ver `sheet.Decision.FreeChoice`.
func (cmds Commands) FreeChoice(ctx context.Context, who app.Caller, characterID, rowID int64) error {
	return cmds.decideOnSheet(ctx, who, characterID, "liberar a escolha",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error { return decision.FreeChoice(rowID) })
}

// PickRaceAbility liga ou desliga a escolha de uma habilidade de raça. Ver `sheet.Decision.PickRaceAbility`.
func (cmds Commands) PickRaceAbility(
	ctx context.Context, who app.Caller, characterID int64, ability, option string,
) error {
	return cmds.decideOnSheet(ctx, who, characterID, "escolher "+option+" em "+ability,
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.PickRaceAbility(ability, option)
		})
}

// PickRaceVariant escolhe a variante de uma habilidade de raça. Ver `sheet.Decision.PickRaceVariant`.
func (cmds Commands) PickRaceVariant(ctx context.Context, who app.Caller, characterID int64, variant string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "escolher a variante "+variant,
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error { return decision.PickRaceVariant(variant) })
}

// DistributeRaceAttributes grava a distribuição de atributos da raça. Ver
// `sheet.Decision.DistributeRaceAttributes`.
func (cmds Commands) DistributeRaceAttributes(
	ctx context.Context, who app.Caller, characterID int64, picks []string,
) error {
	return cmds.decideOnSheet(ctx, who, characterID, "distribuir os atributos da raça",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.DistributeRaceAttributes(picks)
		})
}

// PickAncestry escolhe a ascendência da raça. Ver `sheet.Decision.PickAncestry`.
func (cmds Commands) PickAncestry(ctx context.Context, who app.Caller, characterID int64, ancestry string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "escolher a ascendência "+ancestry,
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error { return decision.PickAncestry(ancestry) })
}

// PickDevotion faz a ficha devota de um deus, ou de nenhum com o vazio. Ver `sheet.Decision.PickDevotion`.
func (cmds Commands) PickDevotion(ctx context.Context, who app.Caller, characterID int64, god string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "escolher a devoção",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error { return decision.PickDevotion(god) })
}

// PickGrantedPower liga ou desliga um poder concedido do deus da ficha. Ver `sheet.Decision.PickGrantedPower`.
func (cmds Commands) PickGrantedPower(ctx context.Context, who app.Caller, characterID int64, powerID string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "escolher o poder concedido "+powerID,
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error { return decision.PickGrantedPower(powerID) })
}
