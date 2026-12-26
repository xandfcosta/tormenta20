package api

import (
	"net/http"
	"strings"
	"testing"
)

// A RD QUE A MAGIA DÁ ENTRA NA CONTA da Defesa, com a magia como fonte: a Pele de Pedra dá 5 e a Potência Divina dá 10
// (p201). Encerrada a magia, a RD sai junto.
func TestTheDamageReductionOfASpellReachesTheDefenseTile(t *testing.T) {
	for _, tt := range []struct{ spell, name, reduction string }{
		{"pele-de-pedra", "Pele de Pedra", "RD 5"},
		{"potencia-divina", "Potência Divina", "RD 10"},
	} {
		t.Run(tt.spell, func(t *testing.T) {
			f, id := fighterFixture(t)
			if screen := combatScreen(t, f, id); strings.Contains(screen, tt.reduction) {
				t.Fatalf("o guerreiro sem a magia já anuncia %s", tt.reduction)
			}
			if rec := effect(t, f, id, "aplica/"+tt.spell); rec.Code != http.StatusOK || sceneRefusal(rec.Body) != "" {
				t.Fatalf("aplicar %s respondeu %d: %s", tt.spell, rec.Code, sceneRefusal(rec.Body))
			}
			screen := combatScreen(t, f, id)
			if !strings.Contains(screen, tt.reduction+"<") && !strings.Contains(screen, tt.reduction+" ") {
				t.Errorf("a caixa da Defesa não anuncia a %s da magia:\n%s", tt.reduction, recorte(screen))
			}
			if !strings.Contains(screen, tt.name) {
				t.Errorf("a conta da redução não diz que ela vem de %s", tt.name)
			}
		})
	}
}
