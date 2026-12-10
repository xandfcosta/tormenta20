package sheet

import (
	"context"
	"fmt"

	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// TableChoices são as escolhas da ficha que moram em tabela própria, uma linha por item. Campo nulo é escolha
// que não muda; lista vazia é escolha que fica vazia.
type TableChoices struct {
	// GrantedPowers são os poderes concedidos, pelo id do catálogo e na ordem da escolha, que o motor e o
	// acervo da tela seguem.
	GrantedPowers *[]string
}

// SaveTableChoices grava as escolhas em tabela que mudaram, e é a ÚNICA porta delas: nascer, as escolhas da
// ficha e a regra da mesa que deixa de emprestar um poder passam por aqui.
//
// Cada escolha tem o conjunto REESCRITO, e não comparado com o gravado: quem chama monta a ficha com a mudança
// aplicada e a valida antes de gravar, então o que chega é o conjunto decidido. O carimbo vem UMA vez, depois
// de todas, porque o updatedAt é a versão da ficha que a ficha embutida e a Mesa leem; um pedido sem nada não
// carimba, para não dizer que a ficha mudou. A transação é de quem chama.
//
// As condições NÃO passam por aqui: elas têm a porta delas (`ChangeConditions`) pela regra que a Inconsciente
// dispara ao entrar, e se põem e tiram uma por vez em vez de trocar o conjunto.
//
// @example sheet.SaveTableChoices(ctx, q, id, sheet.TableChoices{GrantedPowers: &[]string{"dom-da-verdade"}})
func SaveTableChoices(ctx context.Context, q *sqlcgen.Queries, characterID int64, choices TableChoices) error {
	if choices == (TableChoices{}) {
		return nil
	}
	if choices.GrantedPowers != nil {
		if err := q.ClearCharacterGrantedPowers(ctx, characterID); err != nil {
			return fmt.Errorf("apagar os poderes concedidos da ficha %d: %w", characterID, err)
		}
		for _, power := range *choices.GrantedPowers {
			if err := q.AddCharacterGrantedPower(ctx, sqlcgen.AddCharacterGrantedPowerParams{
				Characterid: characterID, Powerid: power,
			}); err != nil {
				return fmt.Errorf("gravar o poder concedido %q da ficha %d: %w", power, characterID, err)
			}
		}
	}
	if err := q.TouchCharacter(ctx, sqlcgen.TouchCharacterParams{UpdatedAt: dbvalue.NowISO(), ID: characterID}); err != nil {
		return fmt.Errorf("carimbar a ficha %d depois das escolhas em tabela: %w", characterID, err)
	}
	return nil
}
