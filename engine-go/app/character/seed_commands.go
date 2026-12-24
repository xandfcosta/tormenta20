package character

import (
	"context"

	"t20engine/app"
	"t20engine/domain/sheet"
)

// SeedCommands são os gestos que só o GERADOR do elenco da semente faz, e nenhuma pessoa. Eles passam pelo mesmo
// caminho dos comandos (`Commands.decideOnSheet`), em nome do dono da ficha, com a mesma regra do livro.
//
// São um tipo à parte para a tela não os alcançar: ela recebe o `Commands`. Não dê a eles outro chamador.
type SeedCommands struct{ commands Commands }

// NewSeedCommands são os gestos do gerador sobre os comandos da ficha.
func NewSeedCommands(commands Commands) SeedCommands { return SeedCommands{commands: commands} }

// SetHpTo crava o PV atual num valor exato: o elenco precisa de ficha machucada para a tela ter o que mostrar.
//
// É o único gesto que declara um TOTAL em vez de um passo, e por isso não drena PV temporários: drenar é regra de
// pancada, e isto aqui não é uma pancada.
//
//	err := seed.SetHpTo(ctx, dono, 7, 12)
func (seed SeedCommands) SetHpTo(ctx context.Context, owner app.Caller, characterID, current int64) error {
	return seed.commands.decideOnSheet(ctx, owner, characterID, "cravar o PV",
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			_, err := decision.ApplyToPools(dto, func(pools sheet.Pools) (sheet.Pools, error) {
				pools.HpCurrent = current
				return pools, nil
			})
			return err
		})
}

// EnchantItem encanta um item do elenco sem mestre: as fichas encantadas do elenco são soltas, sem campanha, e pelo
// `Commands.EnchantItem`, que confere o mestre (p333), ninguém as encantaria. A recusa do livro vale igual
// (`sheet.Decision.EnchantItem`).
//
//	err := seed.EnchantItem(ctx, dono, ficha, espada, []string{"encanto-formidavel"}, nil)
func (seed SeedCommands) EnchantItem(
	ctx context.Context, owner app.Caller, characterID, itemID int64, enchants []string, choices map[string]string,
) error {
	return seed.commands.decideOnSheet(ctx, owner, characterID, "encantar o item do elenco",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			return decision.EnchantItem(itemID, enchants, choices)
		})
}
