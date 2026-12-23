package api

import (
	"context"
	"testing"

	"t20engine/app/session"
	"t20engine/infra/journal"
)

// restartSessionTimelineOf recomeça a linha do tempo da sessão pela gênese dela como está gravada agora. É para o
// arranjo que não passa por comando — a linha criada crua, o estado escrito direto na coluna —: o comando decide
// pela sessão refeita, e não pela coluna. As abas do tabuleiro têm linha própria, e ficam.
func restartSessionTimelineOf(t *testing.T, s *Server, sessionID int64) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.pools.Writes.Exec(`DELETE FROM facts WHERE timeline = 'session/' || ?`, sessionID); err != nil {
		t.Fatalf("tirar do diário a montagem da sessão %d: %v", sessionID, err)
	}
	if err := session.NewBoot(s.gestureTx).RecordMissingGeneses(ctx); err != nil {
		t.Fatalf("gravar a gênese da sessão %d: %v", sessionID, err)
	}
	started, err := journal.FactsIn(ctx, s.fixtureWrites(), journal.SessionTimeline(sessionID))
	if err != nil || started != 1 {
		t.Fatalf("a sessão %d devia recomeçar por um fato, e tem %d (%v)", sessionID, started, err)
	}
}
