package character

import (
	"context"

	"t20engine/domain/sheet"
)

// EnchantForTheCast encanta um item do elenco da semente, e é a porta do GERADOR, não de uma pessoa: as fichas
// encantadas do elenco são fichas soltas, sem campanha, e ficha solta não tem mestre — pelo comando
// (`Commands.EnchantItem`), ninguém as encantaria. A regra do livro é a mesma do comando
// (`sheet.Decision.EnchantItem`); o que fica de fora é só a conferência de quem pede, que o gerador não tem.
//
// Não ganhe outro chamador: um gesto de quem usa o app passa pelo comando, que confere o mestre (p333).
//
//	plays.EnchantForTheCast(ctx, ficha, espada, []string{"encanto-formidavel"}, nil)
func (p Plays) EnchantForTheCast(
	ctx context.Context, characterID, itemID int64, enchants []string, choices map[string]string,
) error {
	return p.decideInTx(ctx, "encantar o item do elenco", characterID, func(decision *sheet.Decision) error {
		return decision.EnchantItem(itemID, enchants, choices)
	})
}
