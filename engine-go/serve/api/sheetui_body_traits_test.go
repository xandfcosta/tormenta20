package api

import (
	"net/http"
	"strings"
	"testing"
)

// OS SENTIDOS E AS IMUNIDADES têm bloco próprio na aba Combate, com quem os dá, e quem não tem nenhum não vê o bloco.
func TestTheCombatTabListsSensesAndImmunities(t *testing.T) {
	const block = "Sentidos e imunidades"
	f, id := fighterFixture(t)
	if screen := combatScreen(t, f, id); strings.Contains(screen, block) {
		t.Errorf("quem não tem sentido nem imunidade lê o bloco vazio")
	}
	seedRaca(t, f.s, id, "osteon")
	if rec := effect(t, f, id, "aplica/heroismo"); rec.Code != http.StatusOK || sceneRefusal(rec.Body) != "" {
		t.Fatalf("aplicar o Heroísmo respondeu %d: %s", rec.Code, sceneRefusal(rec.Body))
	}
	_, after, found := strings.Cut(combatScreen(t, f, id), block)
	if !found {
		t.Fatalf("o osteon não lê o bloco %q", block)
	}
	for _, want := range []string{
		">Visão no escuro<", ">Osteon<", ">Imune a cansaço, metabólicos, trevas e veneno<",
		">Imune a medo<", ">Heroísmo · até o fim da cena<",
	} {
		if !strings.Contains(after, want) {
			t.Errorf("o bloco não traz %q", want)
		}
	}
}
