package sheet

import (
	"context"
	"fmt"
	"slices"

	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
)

// OS PODERES CONCEDIDOS do devoto (p127, p132-136): um fato com o conjunto, na ordem da escolha.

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
// gravado, na mesma ordem, não é fato, e não carimba a ficha. As escolhas da ficha e a regra da mesa que deixa de
// emprestar um poder passam por aqui, montando antes a ficha com a mudança e validando-a; o nascimento grava as
// linhas direto, e o fato dele (`character-born`) as leva. A transação é de quem chama.
//
//	err := sheet.SetGrantedPowers(ctx, q, characterID, []string{"dom-da-verdade"})
func SetGrantedPowers(ctx context.Context, q *sqlcgen.Queries, characterID int64, powers []string) error {
	var chosen []string
	for _, power := range powers {
		if !slices.Contains(chosen, power) {
			chosen = append(chosen, power)
		}
	}
	state, held, err := grantedPowersOf(ctx, q, characterID)
	if err != nil {
		return err
	}
	return recordGrantedPowers(ctx, q, state, held, chosen)
}

// DropGrantedPowers tira da ficha os poderes concedidos `powers` que ela tem, e os outros ficam na ordem da
// concessão: é a regra da mesa que deixou de emprestar um poder. A ficha que não tem nenhum deles não ganha fato.
//
//	err := sheet.DropGrantedPowers(ctx, q, characterID, []string{"sangue-de-ferro"})
func DropGrantedPowers(ctx context.Context, q *sqlcgen.Queries, characterID int64, powers []string) error {
	state, held, err := grantedPowersOf(ctx, q, characterID)
	if err != nil {
		return err
	}
	kept := slices.DeleteFunc(slices.Clone(held), func(power string) bool { return slices.Contains(powers, power) })
	return recordGrantedPowers(ctx, q, state, held, kept)
}

// grantedPowersOf é a ficha refeita e os poderes concedidos dela, na ordem da concessão.
func grantedPowersOf(ctx context.Context, q *sqlcgen.Queries, characterID int64) (CharacterState, []string, error) {
	state, err := loadCharacterState(ctx, q, characterID)
	if err != nil {
		return CharacterState{}, nil, err
	}
	granted, err := state.GrantedPowers()
	if err != nil {
		return CharacterState{}, nil, err
	}
	held := make([]string, len(granted))
	for i, power := range granted {
		held[i] = power.Powerid
	}
	return state, held, nil
}

// recordGrantedPowers grava os poderes `chosen` no lugar dos `held`; o conjunto igual, na mesma ordem, não é fato.
func recordGrantedPowers(ctx context.Context, q *sqlcgen.Queries, state CharacterState, held, chosen []string) error {
	if slices.Equal(held, chosen) {
		return nil
	}
	characterID := state.ID
	next, err := nextSheetID(ctx, "character_granted_powers", fmt.Sprintf("conceder %v à ficha %d", chosen, characterID))
	if err != nil {
		return err
	}
	fact := GrantedPowersSet{Powers: []GrantedPower{}}
	for i, power := range chosen {
		fact.Powers = append(fact.Powers, GrantedPower{ID: next + int64(i), PowerID: power})
	}
	return state.record(ctx, q, fact)
}
