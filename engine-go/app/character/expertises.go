package character

import (
	"context"

	"t20engine/domain/sheet"
)

// OS GESTOS DE PERÍCIA E DE PROFICIÊNCIA QUE A ABA PODERES AINDA FAZ DENTRO DA TRANSAÇÃO DA ROTA. Os da aba
// Perícias são casos de uso inteiros (`Commands`, em `expertise_commands.go`).

// ToggleTraining liga ou desliga o treino de UMA perícia; quem lê o estado e
// inverte é o decisor (`sheet.ToggleExpertiseTraining`).
func (p Plays) ToggleTraining(ctx context.Context, characterID int64, name string) error {
	return sheet.ToggleExpertiseTraining(ctx, p.gestureTx.Queries(ctx), characterID, name)
}

// SaveProficiencies grava as categorias de proficiência, sem repetidas, dentro da transação da rota. Ver
// `sheet.Decision.SetProficiencies`.
func (p Plays) SaveProficiencies(ctx context.Context, characterID int64, categories []string) error {
	return sheet.SetProficiencies(ctx, p.gestureTx.Queries(ctx), characterID, categories)
}

// SettlePickEffects leva ao treino e às proficiências o que a troca de escolhas pôs e tirou, dentro da transação da
// rota. Ver `sheet.Decision.SettlePickEffects`.
func (p Plays) SettlePickEffects(
	ctx context.Context, before sheet.CharacterDTO, removed, added []sheet.LevelChoiceDTO,
) error {
	return sheet.SettlePickEffects(ctx, p.gestureTx.Queries(ctx), p.catalogs, before, removed, added)
}
