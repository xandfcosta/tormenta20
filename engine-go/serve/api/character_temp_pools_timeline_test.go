package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"t20engine/domain/engine"
	"t20engine/infra/journal"
)

// AS POÇAS TEMPORÁRIAS MUDAM COM FATO, e a que esvaziou volta como era. O PV temporário paga a perda primeiro
// (p106) e, esvaziado, sai da ficha; devolver a perda o recria com o id que tinha. O PM temporário paga um gasto
// menor que ele, e a devolução soma de volta à poça que ficou. A linha do tempo refaz as tabelas da ficha.
func TestTheTempPoolsChangeWithAFactAndTheEmptiedOneComesBackAsItWas(t *testing.T) {
	f := newSceneFixture(t)
	for _, which := range []string{"pv", "pm"} {
		path := fmt.Sprintf("/personagens/%d/vitais/%s/temporarios/5", f.charID, which)
		if rec := f.requests(t, f.player, http.MethodPost, path, ""); rec.Code != http.StatusOK {
			t.Fatalf("POST %s deu %d: %s", path, rec.Code, rec.Body.String())
		}
	}
	effects, err := f.s.queries.ListActiveEffectsByCharacter(t.Context(), f.charID)
	if err != nil || len(effects) != 2 {
		t.Fatalf("as duas poças da montagem: %v, %v", effects, err)
	}
	vitals := sheetVitals{gestureTx: f.s.gestureTx, catalogs: func() *engine.Catalogs { return f.s.catalogs }}
	inGesture := func(what string, work func(context.Context) error) {
		t.Helper()
		if err := f.s.gestureTx.Do(journal.WithActor(t.Context(), f.player), what, work); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	var hpReceipt, mpReceipt json.RawMessage
	inGesture("perder 8 PV", func(ctx context.Context) (err error) {
		_, _, hpReceipt, err = vitals.LoseHitPointsKeepingReceipt(ctx, f.charID, 8)
		return err
	})
	inGesture("devolver os PV", func(ctx context.Context) error {
		_, _, err := vitals.GiveHitPointsBack(ctx, f.charID, hpReceipt)
		return err
	})
	inGesture("gastar 2 PM", func(ctx context.Context) (err error) {
		_, _, mpReceipt, err = vitals.SpendManaKeepingReceipt(ctx, f.charID, 2)
		return err
	})
	inGesture("devolver os PM", func(ctx context.Context) error {
		_, _, err := vitals.GiveManaBack(ctx, f.charID, mpReceipt)
		return err
	})

	back, err := f.s.queries.ListActiveEffectsByCharacter(t.Context(), f.charID)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(back, effects) {
		t.Errorf("as poças devolvidas não voltaram como eram:\nantes:  %+v\ndepois: %+v", effects, back)
	}

	// O RECIBO DE ANTES DO ID: o golpe pendente na hora do deploy guarda a poça sem o id dela, e ela volta no id
	// seguinte ao maior.
	inGesture("perder 8 PV de novo", func(ctx context.Context) (err error) {
		_, _, hpReceipt, err = vitals.LoseHitPointsKeepingReceipt(ctx, f.charID, 8)
		return err
	})
	var old map[string]any
	if err := json.Unmarshal(hpReceipt, &old); err != nil {
		t.Fatal(err)
	}
	for _, pool := range old["temp"].([]any) {
		delete(pool.(map[string]any), "effectId")
		delete(pool.(map[string]any), "createdAt")
	}
	oldReceipt, _ := json.Marshal(old)
	inGesture("devolver os PV pelo recibo antigo", func(ctx context.Context) error {
		_, _, err := vitals.GiveHitPointsBack(ctx, f.charID, oldReceipt)
		return err
	})
	again, err := f.s.queries.ListActiveEffectsByCharacter(t.Context(), f.charID)
	if err != nil {
		t.Fatal(err)
	}
	if ids := []int64{again[0].ID, again[1].ID}; !slices.Equal(ids, []int64{2, 3}) {
		t.Errorf("a poça do recibo antigo voltou nos ids %v; o PM fica no 2, e o PV volta no 3, o seguinte ao maior", ids)
	}

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	want := []string{"character-genesis", "damage-set", "temp-pools-drained", "temp-pool-restored", "damage-set",
		"temp-pools-drained", "temp-pool-restored", "damage-set", "temp-pools-drained", "temp-pool-restored",
		"damage-set"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem\n%v\nwant\n%v", kinds, want)
	}
}
