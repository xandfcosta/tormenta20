package api

import (
	"html"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

// O "OU ROLEI" NASCE VAZIO: o campo do dado que a mesa rolou mostra o exemplo ("d20", "1d6", "total"), e não um 0
// que parece digitado. O Datastar só deixa o campo numérico vazio quando o sinal dele é TEXTO, então o total chega
// ao servidor como texto — "14", ou "" quando ninguém digitou —, e vale como o número.

// O total digitado chega como texto, e vale como o número; o campo vazio chega como "" e quer dizer que o app rola.
func TestTheTableDieTypedInTheEmptyFieldArrivesAsText(t *testing.T) {
	f, id := shapingInventor(t)
	before, _ := partnerCallSheet(t, f, id)
	if refusal := powerCommand(t, f, id, "usa/"+homunculusUse, `{"power_hp_total":"4"}`); refusal != "" {
		t.Fatalf("a forma guardiã com \"4\" no campo foi recusada: %q", refusal)
	}
	after, _ := partnerCallSheet(t, f, id)
	if lost := before.HpCurrent - after.HpCurrent; lost != 4 || !stateOf(t, f.s.sessions, f.sessionID).LastSpellCast.Parts[0].ByHand {
		t.Errorf("o \"4\" do campo tirou %d PV, e a mesa rolou 4", lost)
	}
	if refusal := powerCommand(t, f, id, "usa/"+homunculusUse, `{"power_hp_total":""}`); refusal != "" {
		t.Fatalf("a forma guardiã com o campo vazio foi recusada: %q", refusal)
	}
	if part := stateOf(t, f.s.sessions, f.sessionID).LastSpellCast.Parts[0]; part.ByHand || len(part.Rolls) != 1 {
		t.Errorf("com o campo vazio o app não rolou o 1d6: %+v", part)
	}

	table := umaMesaAoVivo(t)
	rec := table.requests(t, table.player, http.MethodPost,
		"/personagens/"+strconv.FormatInt(table.charID, 10)+"/pericias/rolar/Iniciativa", `{"expertise_d20":"14"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("rolar a Iniciativa deu %d", rec.Code)
	}
	if test := stateOf(t, table.s.sessions, table.sessionID).LastSkillTest; test == nil || test.Roll != 14 || !test.ByHand {
		t.Errorf("o \"14\" do campo chegou à faixa como %+v", test)
	}
	if refusal, _ := castWith(t, table, "bola-de-fogo", `{"spell_hand_1":"20"}`); refusal != "" {
		t.Fatalf("a Bola de Fogo com \"20\" no campo foi recusada: %q", refusal)
	}
	if part := stateOf(t, table.s.sessions, table.sessionID).LastSpellCast.Parts[0]; part.Total != 20 || !part.ByHand {
		t.Errorf("o \"20\" do campo chegou à faixa como %+v", part)
	}
}

// O <body> da ficha declara cada sinal do "ou rolei" como texto vazio, e o campo do Usar que custa PV, o da perícia e
// o da magia ligam o seu. O do disparo do encanto (`blast_total`) só existe com o encanto na arma, e quem o confere é o
// `TestTheFlamingBlastGoesFromTheActionsToTheTable`.
func TestEveryTableDieSignalStartsEmpty(t *testing.T) {
	f, id := shapingInventor(t)
	learn(t, f, f.charID, "bola-de-fogo")
	body := html.UnescapeString(powerScreen(t, f, id))
	for _, signal := range []string{"power_hp_total", "expertise_d20", "spell_hand_1", "blast_total"} {
		if !strings.Contains(body, signal+": ''") {
			t.Errorf("o <body> da ficha não declara %s como texto vazio: o Datastar o faz nascer 0", signal)
		}
	}
	for _, c := range []struct{ screen, signal string }{
		{powerScreen(t, f, id), "power_hp_total"},
		{expertiseScreen(t, f, f.charID, ""), "expertise_d20"},
		{spellScreen(t, f, f.charID), "spell_hand_1"},
	} {
		if !strings.Contains(c.screen, `data-bind="`+c.signal+`"`) {
			t.Errorf("a ficha não tem o campo de %s", c.signal)
		}
	}
}
