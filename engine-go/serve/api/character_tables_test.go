package api

import (
	"net/http"
	"testing"

	"t20engine/app/character"
	"t20engine/app/session"
	"t20engine/domain/live"
)

// EM QUE MESA O PERSONAGEM ESTÁ, E SE É A VEZ DELE: uma leitura só, que a vez, a rolagem e a proposta filtram.
//
// A sessão PLANEJADA entra, com a fila e a cena que o mestre monta antes de começar — é nela que a vez já se cobra.
// A rolagem e a proposta só vão à que começou, e por isso a leitura diz qual é qual.
func TestTheCharacterTablesSayQueueTurnSceneAndStart(t *testing.T) {
	f, barbaro := barbarianAtTheTable(t, 6)
	f.actionSceneWithTheGoblinFirst(t, "Furioso", barbaro, 2)

	planned := onlyTableOf(t, f, barbaro)
	if planned.Started || !planned.InQueue || planned.OnTurn == nil || !planned.CountsRounds {
		t.Errorf("na sessão planejada com a cena de ação e a vez dele, a leitura deu %+v", planned)
	}
	if planned.CampaignID != f.campaignID || planned.SessionID != f.sessionID {
		t.Errorf("a mesa é a campanha %d, sessão %d, e a leitura deu %d, %d",
			f.campaignID, f.sessionID, planned.CampaignID, planned.SessionID)
	}

	if rec := f.requests(t, f.gm, http.MethodPatch, f.tableUrl(), `{"status":"active"}`); rec.Code != http.StatusOK {
		t.Fatalf("iniciar a sessão deu %d", rec.Code)
	}
	if started := onlyTableOf(t, f, barbaro); !started.Started {
		t.Errorf("a sessão começou, e a leitura deu %+v", started)
	}
}

// FORA DA FILA E FORA DE CENA a sessão em curso ainda é mesa dele: é para ela que vai o teste rolado antes de haver
// cena.
func TestTheCharacterTablesKeepTheSessionWhereHeIsNotInTheQueue(t *testing.T) {
	f := newSceneFixture(t)
	if rec := f.requests(t, f.gm, http.MethodPatch, f.tableUrl(), `{"status":"active"}`); rec.Code != http.StatusOK {
		t.Fatalf("iniciar a sessão deu %d", rec.Code)
	}
	table := onlyTableOf(t, f, f.charID)
	if !table.Started || table.InQueue || table.OnTurn != nil || table.CountsRounds {
		t.Errorf("na sessão em curso, fora da fila e de cena, a leitura deu %+v", table)
	}
}

// onlyTableOf é a mesa do personagem, e falha quando não há exatamente uma.
func onlyTableOf(t *testing.T, f sceneFixture, characterID int64) session.CharacterTable {
	t.Helper()
	tables, err := f.s.sessions.TablesOf(t.Context(), characterID)
	if err != nil {
		t.Fatalf("ler as mesas do personagem %d: %v", characterID, err)
	}
	if len(tables) != 1 {
		t.Fatalf("o personagem %d devia estar numa mesa só, e a leitura deu %+v", characterID, tables)
	}
	return tables[0]
}

// A ROLAGEM SÓ VAI À SESSÃO QUE COMEÇOU. A planejada é mesa dele para a vez — o mestre monta a cena antes de
// começar —, mas a faixa da rolagem é da sessão em curso.
func TestTheRollFromTheSheetOnlyReachesTheStartedSession(t *testing.T) {
	f := newSceneFixture(t)
	roll := character.SpellCast{Name: "Luz"}.TableRoll("Kael", f.charID, f.player)

	showsOnTheTables(t, f, roll)
	if state := stateOfSession(t, f); state.LastSpellCast != nil {
		t.Errorf("a sessão planejada recebeu a magia %+v", *state.LastSpellCast)
	}

	if rec := f.requests(t, f.gm, http.MethodPatch, f.tableUrl(), `{"status":"active"}`); rec.Code != http.StatusOK {
		t.Fatalf("iniciar a sessão deu %d", rec.Code)
	}
	showsOnTheTables(t, f, roll)
	if state := stateOfSession(t, f); state.LastSpellCast == nil {
		t.Error("a sessão em curso não recebeu a magia")
	}
}

// showsOnTheTables põe a rolagem nas mesas do personagem da bancada, na transação de um gesto.
func showsOnTheTables(t *testing.T, f sceneFixture, roll live.InformedRoll) {
	t.Helper()
	record, err := f.s.sessions.SettleOnTheTables(t.Context(), f.charID, nil, roll)
	if err != nil {
		t.Fatalf("decidir a rolagem nas mesas: %v", err)
	}
	if err := f.s.gestureTx.Do(t.Context(), "pôr a rolagem", record); err != nil {
		t.Fatalf("pôr a rolagem nas mesas: %v", err)
	}
}

// stateOfSession é o estado da sessão da bancada.
func stateOfSession(t *testing.T, f sceneFixture) *live.SessionRuntimeState {
	t.Helper()
	state, err := f.s.sessions.State(t.Context(), f.sessionID)
	if err != nil {
		t.Fatalf("ler a sessão %d: %v", f.sessionID, err)
	}
	return state
}
