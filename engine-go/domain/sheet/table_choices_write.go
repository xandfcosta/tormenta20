package sheet

import (
	"context"
	"fmt"

	"slices"

	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
)

// TableChoices são as escolhas da ficha que moram em tabela própria, uma linha por item. Campo nulo é escolha
// que não muda; lista vazia é escolha que fica vazia.
type TableChoices struct {
	// GrantedPowers são os poderes concedidos, pelo id do catálogo e na ordem da escolha, que o motor e o
	// acervo da tela seguem.
	GrantedPowers *[]string
}

// SaveTableChoices grava as escolhas em tabela que mudaram, e é a porta delas depois do nascimento: as escolhas
// da ficha e a regra da mesa que deixa de emprestar um poder passam por aqui. O nascimento grava as linhas direto,
// e o fato dele (`character-born`) as leva.
//
// Quem chama monta a ficha com a mudança aplicada e a valida antes de gravar, então o que chega é o conjunto
// decidido; o conjunto igual ao gravado não é fato, e não carimba a ficha. A transação é de quem chama.
//
// As condições NÃO passam por aqui: elas têm a porta delas (`ChangeConditions`) pela regra que a Inconsciente
// dispara ao entrar, e se põem e tiram uma por vez em vez de trocar o conjunto.
//
// @example sheet.SaveTableChoices(ctx, q, id, sheet.TableChoices{GrantedPowers: &[]string{"dom-da-verdade"}})
func SaveTableChoices(ctx context.Context, q *sqlcgen.Queries, characterID int64, choices TableChoices) error {
	if choices.GrantedPowers == nil {
		return nil
	}
	return SetGrantedPowers(ctx, q, characterID, *choices.GrantedPowers)
}

// GrantedPower é um poder concedido como a linha o guarda: o id da linha dá a ordem da escolha.
type GrantedPower struct {
	ID      int64  `json:"id"`
	PowerID string `json:"powerId"`
}

// GrantedPowersSet é o conjunto dos poderes concedidos como ficou, na ordem da escolha: os de antes saem, e estes
// entram com os ids que ganharam.
type GrantedPowersSet struct {
	Powers []GrantedPower `json:"powers"`
}

func (GrantedPowersSet) FactKind() string { return "granted-powers-set" }

func (f GrantedPowersSet) rowChanges(id int64) []db.RowChange {
	changes := []db.RowChange{db.DeleteRowsWhere("character_granted_powers", map[string]any{"characterId": id})}
	for _, power := range f.Powers {
		changes = append(changes, db.PutRow("character_granted_powers", map[string]any{
			"id": power.ID, "characterId": id, "powerId": power.PowerID,
		}, "id"))
	}
	return changes
}

// SetGrantedPowers grava os poderes concedidos `powers`, na ordem dada e sem repetidos. O conjunto igual ao
// gravado, na mesma ordem, não é fato.
func SetGrantedPowers(ctx context.Context, q *sqlcgen.Queries, characterID int64, powers []string) error {
	var chosen []string
	for _, power := range powers {
		if !slices.Contains(chosen, power) {
			chosen = append(chosen, power)
		}
	}
	held, err := q.ListCharacterGrantedPowers(ctx, characterID)
	if err != nil {
		return fmt.Errorf("ler os poderes concedidos da ficha %d: %w", characterID, err)
	}
	if slices.Equal(held, chosen) {
		return nil
	}
	next, err := nextSheetID(ctx, "character_granted_powers", fmt.Sprintf("conceder %v à ficha %d", chosen, characterID))
	if err != nil {
		return err
	}
	fact := GrantedPowersSet{Powers: []GrantedPower{}}
	for i, power := range chosen {
		fact.Powers = append(fact.Powers, GrantedPower{ID: next + int64(i), PowerID: power})
	}
	return recordCharacterFacts(ctx, q, characterID, fact)
}
