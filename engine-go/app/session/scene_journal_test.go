package session

import (
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// OS GESTOS DA CENA DEIXAM FATOS DE JOGO: o Até Acertar, o Roubo de Mana, a faixa do Estandarte, começar e encerrar
// a cena. Começar com uma cena aberta encerra a aberta antes, e a linha do tempo diz as duas coisas (decisão do
// dono). O gesto que não muda nada — o segundo roubo contra a mesma criatura — não grava nada.
func TestTheSceneGesturesLeaveGameFactsThatReplayToTheStoredSession(t *testing.T) {
	store, database, _, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)

	land := landsIn(t)
	marks := func(decide func(s *live.SessionRuntimeState, attacker, target string) ([]live.SessionFact, error)) {
		t.Helper()
		land(store.record(ctx, sessionID, events.AttackSettled{SessionID: sessionID},
			func(s *live.SessionRuntimeState) ([]live.SessionFact, error) { return decide(s, "a", "b") }))
	}
	marks(live.MarkUnarmedMiss)
	marks(live.MarkUnarmedMiss)
	marks(func(s *live.SessionRuntimeState, attacker, _ string) ([]live.SessionFact, error) {
		return live.ClearUntilHit(s, attacker)
	})
	marks(live.MarkManaStolen)
	marks(live.MarkManaStolen)
	land(store.DismissBanner(ctx, sessionID, 1))
	land(opensTheSceneIn(ctx, store, sessionID, live.SceneExploration))
	land(closesTheSceneIn(ctx, store, sessionID))

	timelineReplaysToTheStoredSession(t, journal.NewGestureTx(database), sessionID, ownerID,
		"session-genesis", "unarmed-miss-marked", "unarmed-miss-marked", "until-hit-cleared", "mana-stolen-marked",
		"banner-folded", "scene-closed", "scene-opened", "scene-closed")
}
