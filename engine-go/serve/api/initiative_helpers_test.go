package api

import (
	"context"

	"t20engine/app/session"
	"t20engine/domain/live"
	"t20engine/infra/events"
)

// O andaime da FILA nos testes deste pacote.
//
// Ele mora num `_test.go` de propósito: num arquivo comum ele entrava no binário
// de produção sem chamador nenhum lá. E ele não é compartilhado com o `live/`,
// que tem o seu: teste não exporta para o vizinho, e duplicar andaime é barato
// onde duplicar regra não seria.

func npc(label string, init int) live.InitiativeEntry {
	return live.InitiativeEntry{Label: label, Initiative: init, Type: "npc"}
}

func sheetCombatant(label string, init int, charID int64) live.InitiativeEntry {
	c := charID
	return live.InitiativeEntry{Label: label, Initiative: init, Type: "character", CharacterID: &c}
}

// leavesTheQueue tira a linha da fila sem olhar o mapa, para a bancada que não tem um: na mesa, quem tira é o
// `boards.Gestures.RemoveFromQueue`, que solta a peça junto.
func leavesTheQueue(ctx context.Context, store *session.Store, sessionID int64, entryID string) (*live.SessionRuntimeState, error) {
	return store.DecideWith(ctx, sessionID, events.CombatantLeft{SessionID: sessionID, EntryID: entryID},
		func(queue *live.SessionRuntimeState) ([]live.SessionFact, session.Beside, error) {
			facts, err := live.LeaveQueue(queue, entryID)
			return facts, func(context.Context) error { return nil }, err
		})
}
