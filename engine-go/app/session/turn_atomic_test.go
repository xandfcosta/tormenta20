package session

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/events"
)

// turnEffectsDouble é a ficha vista pelo giro da vez, a porta e as fichas do gesto num valor só: ela pode RECUSAR a
// gravação, que é o caso que se prende aqui. O que o teste não esperava é pânico, pela interface embutida.
type turnEffectsDouble struct {
	live.GestureSheets
	refuseRecord error
	expired      []int64
	ownExpired   []int64
}

func (d *turnEffectsDouble) SustainedOf(context.Context, int64) ([]live.SustainedEffect, error) {
	return nil, nil
}

func (d *turnEffectsDouble) EndSustained(context.Context, int64, string) error { return nil }

func (d *turnEffectsDouble) ExpireTurnEffects(_ context.Context, charID int64) error {
	d.expired = append(d.expired, charID)
	return nil
}

func (d *turnEffectsDouble) GainsFirstTurnMovement(context.Context, int64) (bool, error) {
	return false, nil
}

func (d *turnEffectsDouble) ExpireOwnTurnEffects(_ context.Context, charID int64) error {
	d.ownExpired = append(d.ownExpired, charID)
	return nil
}

func (d *turnEffectsDouble) ConditionsOf(context.Context, int64) ([]string, error) {
	return nil, nil
}

func (d *turnEffectsDouble) ConstitutionOf(context.Context, int64) (int, error) { return 0, nil }

func (d *turnEffectsDouble) OpenSheets() live.GestureSheets { return d }

func (d *turnEffectsDouble) PoolOf(context.Context, int64) (live.VitalPool, error) {
	return live.VitalPool{}, nil
}

func (d *turnEffectsDouble) PoolsOf(context.Context, []int64) (map[int64]live.VitalPool, error) {
	return nil, nil
}

func (d *turnEffectsDouble) SpendMana(context.Context, int64, int) (json.RawMessage, error) {
	return nil, nil
}

func (d *turnEffectsDouble) Touch(int64) {}

func (d *turnEffectsDouble) IsGone(context.Context, int64) (bool, error) { return false, nil }

func (d *turnEffectsDouble) FireTriggers(context.Context, int64, []string, ...string) error {
	return nil
}

func (d *turnEffectsDouble) Record(context.Context) error { return d.refuseRecord }

func (d *turnEffectsDouble) ShiftVitals(context.Context, int64, *int64, *int64, int64) error {
	return nil
}

func (d *turnEffectsDouble) SetVitals(context.Context, int64, *int64, *int64) error { return nil }

func (d *turnEffectsDouble) StabilizeBleeding(context.Context, int64) error { return nil }

// storeWithEffects é o store sobre o retrato e a ficha de mentira, com o gesto aberto de verdade num banco de
// bancada.
func storeWithEffects(t *testing.T, snapshots *snapshotsDouble, effects *turnEffectsDouble) *Store {
	t.Helper()
	return NewStore(snapshots, benchGestureTx(t), func() string { return "id" }, effects, &events.Bus{})
}

// A VEZ NÃO PASSA QUANDO A FICHA NÃO PODE SER GRAVADA (ALE-373).
//
// Aqui o giro engolia o erro: expirava o que pudesse, passava a vez e gravava a
// fila. Quando a escrita da ficha falhava, a mesa avançava com o efeito ainda
// ligado na ficha de alguém — e ninguém ficava sabendo, porque o erro ia para o
// chão (ALE-372).
func TestTheTurnDoesNotPassWhenTheSheetWriteIsRefused(t *testing.T) {
	stored := live.EmptyRuntimeState()
	stored.Initiative = []live.InitiativeEntry{
		{ID: "a", Label: "Arcanista", Type: "character", CharacterID: live.PtrInt64(14)},
		{ID: "b", Label: "Goblin", Type: "npc"},
	}
	sceneOpenedIn(stored, live.SceneAction)
	double := struct {
		snapshots *snapshotsDouble
		effects   *turnEffectsDouble
	}{&snapshotsDouble{stored: stored}, &turnEffectsDouble{}}
	store := storeWithEffects(t, double.snapshots, double.effects)

	// O CONTROLE: com a ficha aceitando, a vez passa e o efeito expira.
	if _, err := store.NextTurn(context.Background(), 7); err != nil {
		t.Fatalf("o controle falhou: %v", err)
	}
	if got := double.snapshots.stored.TurnIndex; got != 0 {
		t.Fatalf("o controle falhou: a vez tinha de ser a primeira, e veio %d", got)
	}
	if len(double.effects.expired) == 0 {
		t.Fatal("o controle falhou: nenhum efeito foi expirado")
	}

	double.effects.refuseRecord = errors.New("o disco encheu")
	_, err := store.NextTurn(context.Background(), 7)
	if err == nil {
		t.Fatal("a ficha recusou a escrita e a vez passou mesmo assim")
	}
	if got := double.snapshots.stored.TurnIndex; got != 0 {
		t.Errorf("a vez avançou para %d sobre uma gravação que falhou", got)
	}
	if double.snapshots.stored.Round != 1 {
		t.Errorf("a rodada virou %d, e nada podia ter acontecido", double.snapshots.stored.Round)
	}
}
