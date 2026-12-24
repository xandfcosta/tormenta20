package api

import (
	"fmt"
	"net/http"
	"slices"
	"t20engine/domain/sheet"
	"testing"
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
	onSheets := func(what string, decide func(*sheet.Decision, *sheet.CharacterDTO) error) {
		t.Helper()
		inGesture(what, sheetDecided(f.s, f.charID, decide))
	}
	var hpReceipt, mpReceipt sheet.PoolReceipt
	onSheets("perder 8 PV", func(d *sheet.Decision, dto *sheet.CharacterDTO) (err error) {
		hpReceipt, err = d.LoseHitPointsKeepingReceipt(dto, 8)
		return err
	})
	onSheets("devolver os PV", func(d *sheet.Decision, dto *sheet.CharacterDTO) error {
		return d.GiveHitPointsBack(hpReceipt)
	})
	onSheets("gastar 2 PM", func(d *sheet.Decision, dto *sheet.CharacterDTO) (err error) {
		_, mpReceipt, err = d.SpendMana(dto, 2)
		return err
	})
	onSheets("devolver os PM", func(d *sheet.Decision, dto *sheet.CharacterDTO) error {
		return d.GiveManaBack(mpReceipt)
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
