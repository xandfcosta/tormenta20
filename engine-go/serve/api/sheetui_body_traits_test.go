package api

import (
	"fmt"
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

// A LINHA DA MAGIA EM VIGOR diz o que ela faz, os números e o texto, e a folha dela também: a da Velocidade, que não tem
// número nenhum, abria vazia.
func TestTheAppliedSpellSaysWhatItDoes(t *testing.T) {
	f, id := fighterFixture(t)
	for _, spell := range []string{"velocidade", "aura-divina", "pele-de-pedra"} {
		if rec := effect(t, f, id, "aplica/"+spell); rec.Code != http.StatusOK || sceneRefusal(rec.Body) != "" {
			t.Fatalf("aplicar %s respondeu %d: %s", spell, rec.Code, sceneRefusal(rec.Body))
		}
	}
	screen := f.requests(t, f.player, http.MethodGet, fmt.Sprintf("/personagens/%d?tab=conditionals", id), "").Body.String()
	for _, want := range []string{
		">+1 ação (padrão ou movimento) por turno · Não pode lançar magias nem ativar engenhocas<",
		">Defesa +10 · Resistências +10 · Imune a encantamento (você e aliados devotos)<",
		">Redução de dano 5<",
		`<p class="ds-card-text">Não pode lançar magias nem ativar engenhocas</p>`,
	} {
		if !strings.Contains(screen, want) {
			t.Errorf("a aba Efeitos não traz %q", want)
		}
	}
}

// O +4 DO HEROÍSMO É SÓ CONTRA O INIMIGO DE MAIOR ND (p194): a magia aplicada não mexe em ataque nem dano, e o
// interruptor da Situação soma os dois. Os 40 PV temporários e a imunidade não esperam por ele.
func TestTheHeroismBonusWaitsForTheStrongestEnemy(t *testing.T) {
	f, id := fighterFixture(t)
	before := combatNumbersOf(t, f, id)
	if rec := effect(t, f, id, "aplica/heroismo"); rec.Code != http.StatusOK || sceneRefusal(rec.Body) != "" {
		t.Fatalf("aplicar o Heroísmo respondeu %d: %s", rec.Code, sceneRefusal(rec.Body))
	}
	if got := combatNumbersOf(t, f, id); got != before {
		t.Errorf("o Heroísmo desligado mexeu no golpe: antes %+v, depois %+v", before, got)
	}
	screen := f.requests(t, f.player, http.MethodGet, fmt.Sprintf("/personagens/%d?tab=conditionals", id), "").Body.String()
	if want := ">PV temporários +40 · Ataque (todos) +4 e Dano (todos) +4 contra o inimigo de maior ND · Imune a medo<"; !strings.Contains(screen, want) {
		t.Errorf("a linha do Heroísmo não traz %q", want)
	}
	if refusal := sheetPost(t, f, id, "/efeitos/situacao", `{"conditional":"flag:heroismo"}`); refusal != "" {
		t.Fatalf("ligar o Heroísmo: %s", refusal)
	}
	if got, want := combatNumbersOf(t, f, id), (combatNumbers{attack: before.attack + 4, damage: before.damage + 4}); got != want {
		t.Errorf("o Heroísmo ligado deu %+v, want %+v", got, want)
	}
}
