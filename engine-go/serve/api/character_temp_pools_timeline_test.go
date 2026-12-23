package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"t20engine/domain/engine"
	"t20engine/domain/live"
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
	effects, err := f.s.fixtureWrites().ListActiveEffectsByCharacter(t.Context(), f.charID)
	if err != nil || len(effects) != 2 {
		t.Fatalf("as duas poças da montagem: %v, %v", effects, err)
	}
	inGesture := playerGestureOf(t, f)
	onSheets := func(what string, decide func(context.Context, live.GestureSheets) error) {
		t.Helper()
		sheets := sheetPortOf(f.s).OpenSheets()
		if err := decide(t.Context(), sheets); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		inGesture(what, sheets.Record)
	}
	var hpReceipt, mpReceipt json.RawMessage
	onSheets("perder 8 PV", func(ctx context.Context, sheets live.GestureSheets) (err error) {
		hpReceipt, err = sheets.LoseHitPoints(ctx, f.charID, 8)
		return err
	})
	onSheets("devolver os PV", func(ctx context.Context, sheets live.GestureSheets) error {
		return sheets.GiveHitPointsBack(ctx, f.charID, hpReceipt)
	})
	onSheets("gastar 2 PM", func(ctx context.Context, sheets live.GestureSheets) (err error) {
		mpReceipt, err = sheets.SpendMana(ctx, f.charID, 2)
		return err
	})
	onSheets("devolver os PM", func(ctx context.Context, sheets live.GestureSheets) error {
		return sheets.GiveManaBack(ctx, f.charID, mpReceipt)
	})

	back, err := f.s.fixtureWrites().ListActiveEffectsByCharacter(t.Context(), f.charID)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(back, effects) {
		t.Errorf("as poças devolvidas não voltaram como eram:\nantes:  %+v\ndepois: %+v", effects, back)
	}

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	want := []string{"character-genesis", "effect-applied", "effect-applied", "temp-pools-drained", "damage-set",
		"temp-pool-restored", "damage-set", "temp-pools-drained", "temp-pool-restored"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem\n%v\nwant\n%v", kinds, want)
	}
}

// sheetPortOf é a porta da ficha que a mesa usa, sem o aviso às telas.
func sheetPortOf(s *Server) sheetVitals {
	return sheetVitals{gestureTx: s.gestureTx, catalogs: func() *engine.Catalogs { return s.catalogs }}
}
