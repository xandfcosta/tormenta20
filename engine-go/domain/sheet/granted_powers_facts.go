package sheet

import (
	"t20engine/infra/db"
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
