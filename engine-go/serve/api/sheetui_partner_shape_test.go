package api

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// A FORMA GUARDIÃ DO HOMÚNCULO (p69, decisão do dono): o Usar cobra 1d6 PV — rolado no app ou dito pela mesa —,
// a faixa da mesa informa o que se perdeu, e até o fim da cena o homúnculo é também guardião iniciante.

const homunculusUse = "class.inventor.homunculo"

// shapingInventor é um inventor de 7º nível com o Homúnculo, numa mesa com a sessão em curso.
func shapingInventor(t *testing.T) (sceneFixture, int64) {
	t.Helper()
	f, id := classCharacterWithMpSpent(t, "Inventor", 7, 0)
	seedPowerChoices(t, f.s, id, `["`+homunculusUse+`"]`, `{}`)
	if _, err := f.s.fixtureWrites().StartSessionFresh(context.Background(), sqlcgen.StartSessionFreshParams{
		StartedAt: sql.NullString{String: dbvalue.NowISO(), Valid: true},
		UpdatedAt: dbvalue.NowISO(), ID: f.sessionID,
	}); err != nil {
		t.Fatalf("começar a sessão: %v", err)
	}
	return f, id
}

// Os 4 PV que a mesa rolou saem da ficha, a faixa os informa, e o homúnculo é guardião até o fim da cena.
func TestTheGuardianShapeCostsTheHitPointsTheTableRolled(t *testing.T) {
	f, id := shapingInventor(t)
	before, partners := partnerCallSheet(t, f, id)
	if want := "Homúnculo: ajudante iniciante"; len(partners) != 1 || partners[0] != want {
		t.Fatalf("antes da forma o inventor tem %v; want %q", partners, want)
	}
	if refusal := powerCommand(t, f, id, "usa/"+homunculusUse, `{"power_hp_total":4}`); refusal != "" {
		t.Fatalf("a forma guardiã com 4 na mão foi recusada: %q", refusal)
	}
	after, partners := partnerCallSheet(t, f, id)
	if want := "Homúnculo: ajudante guardião iniciante"; len(partners) != 1 || partners[0] != want {
		t.Errorf("na forma guardiã o inventor tem %v; o livro dá %q (p69)", partners, want)
	}
	if lost := before.HpCurrent - after.HpCurrent; lost != 4 {
		t.Errorf("a forma guardiã tirou %d PV, e a mesa rolou 4", lost)
	}
	band := stateOf(t, f.s.sessions, f.sessionID).LastSpellCast
	if band == nil || len(band.Parts) != 1 {
		t.Fatalf("a faixa da mesa não informou o custo da forma: %+v", band)
	}
	if band.Kind != live.RollOfThePower {
		t.Errorf("a faixa do custo da forma saiu do tipo %q; ela é o PV que um poder custou", band.Kind)
	}
	if part := band.Parts[0]; part.Dice != "1d6" || part.Total != 4 || !part.ByHand || !strings.Contains(band.Head(), "Homúnculo") {
		t.Errorf("a faixa diz %q %+v; want os 4 PV de 1d6 da mesa, pelo Homúnculo", band.Head(), part)
	}
	if status, err := f.s.tableRules().EndScene(context.Background(), AuthUser{ID: f.player}, id); err != nil {
		t.Fatalf("expirar a cena: %d %v", status, err)
	}
	if _, partners := partnerCallSheet(t, f, id); len(partners) != 1 || partners[0] != "Homúnculo: ajudante iniciante" {
		t.Errorf("depois da cena o inventor tem %v; a forma dura até o fim da cena (p69)", partners)
	}
}

// Rolado no app, o 1d6 sai de 1 a 6 e aparece dado a dado na faixa; o total que um d6 não tira é recusado antes
// de cobrar.
func TestTheGuardianShapeRollsTheDieOrRefusesTheImpossibleTotal(t *testing.T) {
	f, id := shapingInventor(t)
	before, _ := partnerCallSheet(t, f, id)
	if refusal := powerCommand(t, f, id, "usa/"+homunculusUse, `{"power_hp_total":7}`); !strings.Contains(refusal, "de 1 a 6") {
		t.Errorf("os 7 na mão foram recusados com %q; um d6 vai de 1 a 6", refusal)
	}
	if again, _ := partnerCallSheet(t, f, id); again.HpCurrent != before.HpCurrent {
		t.Errorf("a recusa tirou %d PV", before.HpCurrent-again.HpCurrent)
	}
	if refusal := powerCommand(t, f, id, "usa/"+homunculusUse, `{}`); refusal != "" {
		t.Fatalf("a forma guardiã rolada no app foi recusada: %q", refusal)
	}
	after, _ := partnerCallSheet(t, f, id)
	part := stateOf(t, f.s.sessions, f.sessionID).LastSpellCast.Parts[0]
	if lost := before.HpCurrent - after.HpCurrent; lost < 1 || lost > 6 || lost != int64(part.Total) || len(part.Rolls) != 1 || part.ByHand {
		t.Errorf("o app rolou %v = %d (à mão %v) e a ficha perdeu %d PV", part.Rolls, part.Total, part.ByHand, lost)
	}
}

// A folha do Homúnculo diz o que o Usar custa — em PV, e não os 0 PM que diriam que é de graça — e oferece o
// campo do total rolado na mão; depois do Usar, ela diz que a forma está em curso.
func TestTheHomunculusSheetSaysTheShapeCostsHitPoints(t *testing.T) {
	f, id := shapingInventor(t)
	page := powerScreen(t, f, id)
	for _, want := range []string{"VARIA · 1d6 PV", "Rolar 1d6 PV", `data-bind="power_hp_total"`} {
		if !strings.Contains(page, want) {
			t.Errorf("a folha do Homúnculo não tem %q", want)
		}
	}
	if strings.Contains(page, "VARIA · 0 PM") {
		t.Error("a folha do Homúnculo diz que a forma guardiã custa 0 PM, e ela custa 1d6 PV (p69)")
	}
	if refusal := powerCommand(t, f, id, "usa/"+homunculusUse, `{"power_hp_total":2}`); refusal != "" {
		t.Fatalf("a forma guardiã foi recusada: %q", refusal)
	}
	if page := powerScreen(t, f, id); !strings.Contains(page, "Em curso: o parceiro está na forma") {
		t.Error("depois do Usar, a folha do Homúnculo não diz que a forma está em curso")
	}
}
