package api

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"t20engine/domain/live"
)

// O GESTO DO GRUPO É TUDO-OU-NADA (decisão do dono, ADR 0002): se uma ficha não passa, nenhuma muda, a sessão também
// não, e a recusa diz qual. Pela metade, o segundo clique do descanso curava de novo quem já tinha descansado.

// partyWithABrokenSheet é a mesa com o Arcanista, que passa, e o Ladino, cuja linha do tempo ficou ilegível: o
// gesto que decide sobre ele falha. O Arcanista vem antes no grupo, que é a ordem em que a metade pousaria.
func partyWithABrokenSheet(t *testing.T) (f sceneFixture, broken int64) {
	t.Helper()
	f = newSceneFixture(t)
	f.scene(t)
	seedEffect(t, f.s, f.charID, "bencao", "scene")
	broken = seedCharacterAtLevel(t, f.s, f.player, "Ladino", "Ladino", 8, 10, 5)
	seedMember(t, f.s, f.campaignID, broken)
	hurt := int64(-20)
	if _, err := f.s.sessions.DeltaCharacterVitals(t.Context(), f.sessionID, f.charID, &hurt, nil, 0); err != nil {
		t.Fatalf("ferir o Arcanista: %v", err)
	}
	if _, err := f.s.pools.Writes.Exec("UPDATE facts SET payload = 'ilegível' WHERE characterId = ?", broken); err != nil {
		t.Fatalf("estragar a linha do tempo do Ladino: %v", err)
	}
	return f, broken
}

// recordedFacts é quantos fatos a mesa inteira gravou, das fichas e da sessão.
func recordedFacts(t *testing.T, s *Server) (count int) {
	t.Helper()
	if err := s.pools.Reads.QueryRow("SELECT COUNT(*) FROM facts").Scan(&count); err != nil {
		t.Fatalf("contar os fatos: %v", err)
	}
	return count
}

func hitPointsOfSheet(t *testing.T, s *Server, charID int64) int64 {
	t.Helper()
	pools, err := sheetPortOf(s).PoolsOf(context.Background(), []int64{charID})
	if err != nil {
		t.Fatalf("ler o PV da ficha %d: %v", charID, err)
	}
	return pools[charID].HpCurrent
}

func TestAPartyGestureRecordsNothingWhenOneSheetFails(t *testing.T) {
	for _, gesture := range []struct{ name, path, body string }{
		{"descansar o dia", "/descanso/dia", `{"rest_quality":"normal"}`},
		{"expirar os efeitos de cena", "/descanso/cena", ""},
		{"encerrar a cena", "/cena/encerrar", ""},
		{"iniciar outra cena", "/cena/iniciar/exploracao", ""},
	} {
		t.Run(gesture.name, func(t *testing.T) {
			f, _ := partyWithABrokenSheet(t)
			before := recordedFacts(t, f.s)

			answer := f.requests(t, f.gm, http.MethodPost, f.tableUrl()+gesture.path, gesture.body).Body.String()

			if after := recordedFacts(t, f.s); after != before {
				t.Errorf("o gesto recusado gravou %d fatos", after-before)
			}
			if !strings.Contains(answer, "Ladino") {
				t.Errorf("a recusa não diz qual ficha falhou: %s", answer)
			}
		})
	}
}

// O caso que custa na mesa: o mestre vê a recusa, a ficha é consertada, e ele clica de novo. Cada um dorme UMA noite.
func TestTheSecondClickOfARefusedRestHealsOnce(t *testing.T) {
	f, broken := partyWithABrokenSheet(t)
	before := hitPointsOfSheet(t, f.s, f.charID)
	rest := func() {
		f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/descanso/dia", `{"rest_quality":"normal"}`)
	}

	rest()
	restartTimelineOf(t, f.s, broken)
	rest()

	// Nível 8 numa noite normal: 8 PV (p106).
	if healed := hitPointsOfSheet(t, f.s, f.charID) - before; healed != 8 {
		t.Errorf("o Arcanista recuperou %d PV numa noite só; queria 8", healed)
	}
}

// O ESPELHO QUE FALHA DESFAZ O DESCANSO: a fila é o que a mesa olha para decidir quem cura e quem apanha, e a ficha
// descansada com a linha parada no PV de antes seria a mentira chegando onde ela custa.
//
// A sabotagem é um GATILHO que recusa gravar a sessão: a leitura e a autorização continuam passando, e só o espelho
// falha.
func TestARestWhoseMirrorFailsLeavesTheSheetAsItWas(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	hurt := int64(-20)
	if _, err := f.s.sessions.DeltaCharacterVitals(t.Context(), f.sessionID, f.charID, &hurt, nil, 0); err != nil {
		t.Fatalf("ferir o Arcanista: %v", err)
	}
	before, facts := hitPointsOfSheet(t, f.s, f.charID), recordedFacts(t, f.s)
	if _, err := f.s.pools.Writes.Exec(`CREATE TRIGGER o_disco_recusa BEFORE UPDATE ON sessions
		BEGIN SELECT RAISE(ABORT, 'o disco recusou a gravação do retrato'); END;`); err != nil {
		t.Fatalf("armar o gatilho: %v", err)
	}
	rest := func() string {
		return f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/descanso/dia", `{"rest_quality":"normal"}`).Body.String()
	}

	if answer := rest(); !strings.Contains(answer, "o disco recusou") {
		t.Errorf("o mestre não soube que o descanso falhou: %s", answer)
	}
	if after := hitPointsOfSheet(t, f.s, f.charID); after != before || recordedFacts(t, f.s) != facts {
		t.Errorf("a ficha foi de %d a %d PV num descanso recusado", before, after)
	}

	// O CONTROLE: sem o gatilho, o mesmo descanso cura a ficha e a linha da fila.
	if _, err := f.s.pools.Writes.Exec("DROP TRIGGER o_disco_recusa"); err != nil {
		t.Fatalf("desarmar o gatilho: %v", err)
	}
	rest()
	for _, row := range stateOf(t, f.s.sessions, f.sessionID).Initiative {
		if row.CharacterID != nil && *row.HpCurrent != before+8 {
			t.Errorf("a linha da fila ficou em %d PV; queria %d", *row.HpCurrent, before+8)
		}
	}
}

// Trazer o grupo com lugar para um só não traz ninguém: a fila cheia recusa o segundo, e a recusa diz quem.
func TestBringingThePartyIsRefusedWholeWhenTheQueueIsFull(t *testing.T) {
	f := newSceneFixture(t)
	seedMember(t, f.s, f.campaignID, seedCharacterAtLevel(t, f.s, f.player, "Ladino", "Ladino", 8, 10, 5))
	for i := range live.InitiativeMaxEntries - 1 {
		if _, err := f.s.sessions.AddInitiativeEntry(t.Context(), f.sessionID,
			live.InitiativeEntry{Label: fmt.Sprintf("Lobo da matilha %d", i), Type: "npc"}); err != nil {
			t.Fatalf("encher a fila: %v", err)
		}
	}

	answer := f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/iniciativa/por-no-mapa", "").Body.String()

	queue := stateOf(t, f.s.sessions, f.sessionID).Initiative
	if len(queue) != live.InitiativeMaxEntries-1 {
		t.Errorf("a fila ficou com %d, e a recusa devia deixar os %d de antes", len(queue), live.InitiativeMaxEntries-1)
	}
	if !strings.Contains(answer, "Ladino") {
		t.Errorf("a recusa não diz quem não coube: %s", answer)
	}
}

// CORRIGIR O COMBATENTE É UM GESTO SÓ: a iniciativa e o PV entram juntos. Em dois, a ficha que recusasse o PV deixava
// a iniciativa trocada, e o mestre lia a recusa olhando para uma fila que tinha mudado.
func TestCorrectingACombatantIsRefusedWhole(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	var arcanist live.InitiativeEntry
	for _, row := range stateOf(t, f.s.sessions, f.sessionID).Initiative {
		if row.CharacterID != nil {
			arcanist = row
		}
	}
	pv := hitPointsOfSheet(t, f.s, f.charID)
	if _, err := f.s.sessions.UpdateInitiativeEntry(t.Context(), f.sessionID, arcanist.ID,
		live.EntryPatch{HpCurrent: &pv, HpMax: &pv}); err != nil {
		t.Fatalf("dar a barra de PV à linha: %v", err)
	}
	for _, verb := range []string{"INSERT", "UPDATE"} {
		if _, err := f.s.pools.Writes.Exec("CREATE TRIGGER a_ficha_recusa_" + verb + " BEFORE " + verb +
			" ON character_damage BEGIN SELECT RAISE(ABORT, 'a ficha recusou a gravação'); END"); err != nil {
			t.Fatalf("armar o gatilho: %v", err)
		}
	}

	answer := f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/iniciativa/"+arcanist.ID+"/editar",
		`{"edit_initiative":25,"edit_hp":3}`).Body.String()

	if !strings.Contains(answer, "a ficha recusou") {
		t.Fatalf("o PV não chegou a ser recusado, e o caso não mede nada: %s", answer)
	}
	for _, row := range stateOf(t, f.s.sessions, f.sessionID).Initiative {
		if row.ID == arcanist.ID && row.Initiative != arcanist.Initiative {
			t.Errorf("a iniciativa foi de %v a %v numa correção recusada", arcanist.Initiative, row.Initiative)
		}
	}
}

// FORA DE CENA A FILA NÃO TEM RODADA, e o título dela é só "Iniciativa": o ponto que separa os dois ficava pendurado.
func TestTheQueueTitleOutsideASceneHasNoDanglingSeparator(t *testing.T) {
	f := newSceneFixture(t)

	outside := f.requests(t, f.gm, http.MethodGet, f.tableUrl(), "").Body.String()
	f.scene(t)
	f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/iniciativa/proxima-vez", "{}")
	during := f.requests(t, f.gm, http.MethodGet, f.tableUrl(), "").Body.String()

	if !strings.Contains(outside, "<span>Iniciativa</span>") {
		t.Error("fora de cena o título da fila devia ser só \"Iniciativa\"")
	}
	if !strings.Contains(during, "<span>Iniciativa · rodada ") {
		t.Errorf("em cena o título da fila devia dizer a rodada; veio %q",
			regexp.MustCompile(`<span>Iniciativa[^<]*</span>`).FindString(during))
	}
}
