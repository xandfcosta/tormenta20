package api

import (
	"net/http"
	"strings"
	"testing"
)

// O PERIGO COMPLEXO na mesa, de ponta a ponta (ver GLOSSARY, **perigo complexo aberto**): o mestre o abre pela
// página Perigos, já montado pela ficha; as duas sessões veem o relógio e as contagens, e o que a ficha prevê só
// chega a ele.

func TestTheMasterOpensTheCrushingRoomAndThePlayerSeesItWithoutWhatTheSheetForesees(t *testing.T) {
	f := newSceneFixture(t)
	f.actionSceneWithTheGoblinFirst(t, "Arcanista", f.charID, 1)
	page := f.tableUrl() + "/perigos"

	body := f.requests(t, f.gm, http.MethodGet, page, "").Body.String()
	for _, want := range []string{`aria-label="Abrir Sala Esmagadora"`, `aria-label="Abrir Jornada pelos Ermos · média"`, page + "/jornada-pelos-ermos/abrir/media"} {
		if !strings.Contains(body, want) {
			t.Errorf("a página Perigos do mestre não tem %s", want)
		}
	}
	room := page + "/sala-esmagadora/abrir"
	if got := f.requests(t, f.player, http.MethodPost, room, `{}`).Code; got != http.StatusForbidden {
		t.Errorf("o jogador abriu a sala com %d; want 403", got)
	}
	if refusal := tableRefusal(t, f.requests(t, f.gm, http.MethodPost, room, `{}`).Body.String()); refusal != "" {
		t.Fatalf("abrir a sala foi recusado: %q", refusal)
	}
	st := stateOf(t, f.s.sessions, f.sessionID)
	if len(st.HazardClocks) != 1 || len(st.ExtendedTests) != 3 {
		t.Fatalf("a sala abriu %+v com %+v; want o relógio e as três contagens", st.HazardClocks, st.ExtendedTests)
	}
	clock := st.HazardClocks[0].ID
	var walls string
	for _, test := range st.ExtendedTests {
		if test.Name == "Segurar Paredes" {
			walls = test.ID
		}
	}

	gm := f.requests(t, f.gm, http.MethodGet, f.tableUrl(), "").Body.String()
	band := sectionOf(gm, "hazard-"+clock)
	for _, want := range []string{"Perigo complexo · ND 9", "Derrubar Porta · Força CD 30", `class="ds-strike-verdict">3<`, "Só você vê", "10d6"} {
		if !strings.Contains(band, want) {
			t.Errorf("a faixa da sala do mestre não tem %s", want)
		}
	}
	marks := sectionOf(gm, "table-extended-marks")
	requireFloatingCard(t, marks, "Marcar")
	for _, want := range []string{`aria-label="Sucesso em Derrubar Porta"`, `aria-label="Somar uma rodada a Sala Esmagadora"`, "Encerrar o perigo"} {
		if !strings.Contains(marks, want) {
			t.Errorf("o cartão Marcar da sala não tem %s", want)
		}
	}
	player := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String()
	if !strings.Contains(sectionOf(player, "hazard-"+clock), "Derrubar Porta · Força CD 30") {
		t.Error("a mesa do jogador não mostra as contagens da sala")
	}
	if strings.Contains(player, "Só você vê") || strings.Contains(player, "10d6") || sectionOf(player, "table-extended-marks") != "" {
		t.Error("a mesa do jogador mostra o que a ficha prevê, ou o cartão Marcar do mestre")
	}

	// AS PAREDES dão uma rodada a cada dois sucessos, e o mestre soma outra à mão.
	for range 2 {
		f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/teste-estendido/"+walls+"/marcar/sucesso", `{}`)
	}
	f.requests(t, f.player, http.MethodPost, f.tableUrl()+"/perigo-complexo/"+clock+"/mais-uma-rodada", `{}`)
	f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/perigo-complexo/"+clock+"/mais-uma-rodada", `{}`)
	if st := stateOf(t, f.s.sessions, f.sessionID); st.HazardClockByID(clock).Remaining(st) != 5 {
		t.Errorf("o relógio ficou em %d; want 5: 3 da ficha, 1 das paredes e 1 do mestre, sem o toque do jogador",
			st.HazardClockByID(clock).Remaining(st))
	}
	f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/perigo-complexo/"+clock+"/encerrar", `{}`)
	if st := stateOf(t, f.s.sessions, f.sessionID); len(st.HazardClocks) != 0 || len(st.ExtendedTests) != 0 {
		t.Errorf("encerrar a sala deixou %+v e %+v", st.HazardClocks, st.ExtendedTests)
	}

	if refusal := tableRefusal(t, f.requests(t, f.gm, http.MethodPost, page+"/jornada-pelos-ermos/abrir", `{}`).Body.String()); !strings.Contains(refusal, "tamanho") {
		t.Errorf("abrir a jornada sem tamanho disse %q", refusal)
	}
	if refusal := tableRefusal(t, f.requests(t, f.gm, http.MethodPost, page+"/jornada-pelos-ermos/abrir/longa", `{}`).Body.String()); refusal != "" {
		t.Fatalf("abrir a jornada longa foi recusado: %q", refusal)
	}
	if st := stateOf(t, f.s.sessions, f.sessionID); len(st.ExtendedTests) != 1 || st.ExtendedTests[0].Required != 7 {
		t.Errorf("a jornada longa abriu %+v; want 7 sucessos exigidos", st.ExtendedTests)
	}
}
