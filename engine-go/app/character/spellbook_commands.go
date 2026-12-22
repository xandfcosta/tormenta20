package character

import (
	"context"

	"t20engine/app"
	"t20engine/domain/sheet"
)

// O GRIMÓRIO, como casos de uso (ADR 0017): aprender, esquecer e memorizar. A regra do livro — o círculo que se
// aprende, quem memoriza e quanto — é do `sheet.Decision`; o Conjurar, que cruza a vez da mesa, ainda passa pelo
// `Plays`.

// LearnSpell põe uma magia do catálogo no grimório e devolve o id da linha (ADR 0016). Ver
// `sheet.Decision.LearnSpell`.
//
//	spellID, err := commands.LearnSpell(ctx, who, 7, "bola-de-fogo")
func (cmds Commands) LearnSpell(ctx context.Context, who app.Caller, characterID int64, catalogSpellID string) (int64, error) {
	var decided *sheet.Decision
	var learned int64
	err := cmds.decideOnSheet(ctx, who, characterID, "aprender "+catalogSpellID,
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) (err error) {
			decided = decision
			learned, err = decision.LearnSpell(catalogSpellID)
			return err
		})
	if err != nil {
		return 0, err
	}
	return decided.RecordedID(learned), nil
}

// ForgetSpell tira a magia do grimório.
func (cmds Commands) ForgetSpell(ctx context.Context, who app.Caller, characterID int64, catalogSpellID string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "esquecer "+catalogSpellID,
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.ForgetSpell(catalogSpellID)
		})
}

// ToggleMemorized memoriza ou desmemoriza uma magia do mago (p37). Ver `sheet.Decision.ToggleMemorized`.
func (cmds Commands) ToggleMemorized(ctx context.Context, who app.Caller, characterID int64, catalogSpellID string) error {
	return cmds.decideOnSheet(ctx, who, characterID, "memorizar "+catalogSpellID,
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.ToggleMemorized(catalogSpellID)
		})
}
