package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// O DESLOCAMENTO QUE A MAGIA DÁ se lê em metros na linha dela, andando ou voando: o motor conta quadrados de 1,5m, e a linha
// dizia "+6" onde o Primor Atlético dá 9m.
func TestTheAppliedSpellSaysItsMovementInMetres(t *testing.T) {
	f, id := fighterFixture(t)
	for spell, want := range map[string]string{"primor-atletico": "Deslocamento +9m", "voo": "Voo +12m"} {
		if rec := effect(t, f, id, "aplica/"+spell); rec.Code != http.StatusOK || sceneRefusal(rec.Body) != "" {
			t.Fatalf("aplicar %s respondeu %d: %s", spell, rec.Code, sceneRefusal(rec.Body))
		}
		screen := f.requests(t, f.player, http.MethodGet, fmt.Sprintf("/personagens/%d?tab=conditionals", id), "").Body.String()
		if !strings.Contains(screen, want) {
			t.Errorf("com %s em vigor, a linha não diz %q", spell, want)
		}
	}
}
