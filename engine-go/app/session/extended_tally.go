package session

import (
	"context"

	"t20engine/domain/live"
	"t20engine/infra/events"
)

// OS GESTOS DO TESTE ESTENDIDO (ver GLOSSARY, **teste estendido**): o mestre abre um teste avulso, marca cada
// resultado no teste certo, desfaz a última marca de todos e encerra. A regra — o que soma, quando chega ao fim, o
// que se recusa — é do `live`.

// OpenExtendedTest abre um teste estendido avulso; `each` dá uma contagem a cada linha da fila.
func (st *Store) OpenExtendedTest(ctx context.Context, sessionID int64, name string, required int, each bool) (*live.SessionRuntimeState, error) {
	id := st.newID()
	return st.record(ctx, sessionID, events.SessionChanged{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return decided(live.OpenExtendedTest(s, id, name, required, each))
		})
}

// MarkExtendedTest põe a marca do mestre no teste `testID`, na contagem da linha ou na do grupo com o id vazio.
func (st *Store) MarkExtendedTest(ctx context.Context, sessionID int64, testID, entryID, kind string) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.SessionChanged{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return decided(live.MarkExtendedTest(s, testID, entryID, kind))
		})
}

// UndoExtendedMark tira a última marca de todos os testes abertos.
func (st *Store) UndoExtendedMark(ctx context.Context, sessionID int64) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.SessionChanged{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return decided(live.UndoExtendedMark(s))
		})
}

// CloseExtendedTest encerra o teste estendido `testID`.
func (st *Store) CloseExtendedTest(ctx context.Context, sessionID int64, testID string) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.SessionChanged{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return decided(live.CloseExtendedTest(s, testID))
		})
}
