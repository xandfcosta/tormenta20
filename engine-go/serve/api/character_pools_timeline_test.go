package api

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"testing"
)

// O PV E O PM DA FICHA MUDAM COM FATO, pela ficha e pela Mesa: o funil da ficha grava o dano como ficou
// (`damage-set`), e a linha do tempo refaz as tabelas. O jogador apanha pela própria ficha, o mestre fere pelo
// elenco, e o jogador se cura: três gestos, de dois donos, pelo mesmo funil.
func TestThePoolsOfTheSheetChangeWithAFactFromTheSheetAndFromTheTable(t *testing.T) {
	f := newSceneFixture(t)
	steps := []struct {
		who  int64
		path string
	}{
		{f.player, fmt.Sprintf("/personagens/%d/vitais/pv/-3", f.charID)},
		{f.gm, f.tableUrl() + "/elenco/" + strconv.FormatInt(f.charID, 10) + "/vitais/hp/ferir/2"},
		{f.player, fmt.Sprintf("/personagens/%d/vitais/pv/1", f.charID)},
	}
	for _, step := range steps {
		if rec := f.requests(t, step.who, http.MethodPost, step.path, ""); rec.Code != http.StatusOK {
			t.Fatalf("POST %s deu %d: %s", step.path, rec.Code, rec.Body.String())
		}
	}
	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	want := []string{"character-genesis", "damage-set", "damage-set", "damage-set"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem %v, e os três gestos dão %v", kinds, want)
	}
}
