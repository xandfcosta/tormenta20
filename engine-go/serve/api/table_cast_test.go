package api

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"t20engine/serve/web/table"
)

// O ELENCO (ALE-269, superfície 6a) — os guardas.
//
// O que se prende aqui é a TRAVA e o que ela impede, não o desenho: o id do
// personagem viaja no CAMINHO, e caminho é digitável.

// TestTheGmDoesNotTrackWhoIsNotInTheCampaign é a trava, e ela existe
// porque o id vem da URL.
//
// Sem a conferência contra o roster, o mestre de uma mesa poria na fila dele o
// personagem de OUTRA campanha — e o personagem é o SNAPSHOT daquela campanha
// (ALE-33), então a linha nasceria ligada a uma ficha que aquela mesa não deve
// nem enxergar.
//
// O guarda vale mais que "o botão não aparece": o botão é cortesia; isto é o
// que responde a um `curl`.
func TestTheGmDoesNotTrackWhoIsNotInTheCampaign(t *testing.T) {
	f := newSceneFixture(t)
	// Um personagem que existe, mas de OUTRO dono e fora do roster desta mesa.
	outsider := seedCharacterAtLevel(t, f.s, f.player, "Forasteiro", "Guerreiro", 3, 0, 2)

	body := f.posts(t, f.gm,
		f.tableUrl()+"/elenco/"+strconv.FormatInt(outsider, 10)+"/na-fila", "{}")

	if !strings.Contains(body, "não é jogador desta campanha") {
		t.Errorf("a recusa não veio; a resposta foi:\n%s", firstRows(body, 6))
	}
	// O CONTROLE do erro: uma recusa que já tivesse ESCRITO seria pior que
	// nenhuma, e o status sozinho não diria.
	for _, l := range stateOf(t, f.s.tableHost().Sessions(), f.sessionID).Initiative {
		if l.CharacterID != nil && *l.CharacterID == outsider {
			t.Fatal("o forasteiro entrou na fila apesar da recusa")
		}
	}
}

// O "Adicionar grupo" traz o grupo INTEIRO, e a cena em que só um desce na
// cripta não tinha gesto nenhum.
//
// A linha tem de nascer LIGADA À FICHA (`characterId`), que é a diferença entre
// este caminho e o mestre digitar o nome à mão: sem o id ela fica fora do
// descanso, sem PV de verdade e sem o fio de volta até a pessoa.
func TestTheCastPutsAPlayerInTheTrackerLinkedToTheSheet(t *testing.T) {
	f := newSceneFixture(t)

	f.posts(t, f.gm,
		f.tableUrl()+"/elenco/"+strconv.FormatInt(f.charID, 10)+"/na-fila", "{}")

	queue := stateOf(t, f.s.tableHost().Sessions(), f.sessionID).Initiative
	if len(queue) != 1 {
		t.Fatalf("a fila tem %d linhas, queria 1", len(queue))
	}
	if queue[0].CharacterID == nil || *queue[0].CharacterID != f.charID {
		t.Error("a linha nasceu SEM `characterId`: ela fica fora do descanso e sem fio até a ficha")
	}
}

// O elenco esconde o botão de quem já está na fila, mas isso é UX: dois cliques
// rápidos, duas abas, ou um remendo atrasado chegam ao servidor do mesmo jeito.
// Quem garante é o `populateParty`, e este guarda é o que afirma que o caminho
// novo passa por ele em vez de escrever direto.
func TestAddingItTwiceDoesNotDuplicateTheEntry(t *testing.T) {
	f := newSceneFixture(t)
	route := f.tableUrl() + "/elenco/" + strconv.FormatInt(f.charID, 10) + "/na-fila"

	f.posts(t, f.gm, route, "{}")
	f.posts(t, f.gm, route, "{}")

	if n := len(stateOf(t, f.s.tableHost().Sessions(), f.sessionID).Initiative); n != 1 {
		t.Errorf("dois cliques deram %d linhas", n)
	}
}

// O papel, no servidor.
func TestThePlayerPutsNobodyInTheTracker(t *testing.T) {
	f := newSceneFixture(t)

	rec := f.requests(t, f.player, "POST",
		f.tableUrl()+"/elenco/"+strconv.FormatInt(f.charID, 10)+"/na-fila", "{}")

	if rec.Code != 403 {
		t.Errorf("o jogador montou a fila do mestre: %d", rec.Code)
	}
}

// Prende a marca que decide o que a tela OFERECE.
//
// Oferecer "pôr na iniciativa" a quem já está lá é desenhar um gesto que só
// pode não fazer nada — a mesma regra que trava os verbos do ciclo da sessão.
func TestTheCastSaysWhoIsAlreadyInTheTracker(t *testing.T) {
	f := newSceneFixture(t)
	route := f.tableUrl() + "/elenco/" + strconv.FormatInt(f.charID, 10) + "/na-fila"

	before := f.castMember(t, f.charID)
	if before.InQueue {
		t.Fatal("o personagem já nasceu marcado como na fila — o teste mediria nada")
	}
	f.posts(t, f.gm, route, "{}")

	if after := f.castMember(t, f.charID); !after.InQueue {
		t.Error("pôs na fila e o elenco não soube: o botão continuaria oferecendo o gesto")
	}
}

// castMember monta a view pelo caminho de sempre e devolve um cartão do
// Grupo. Perguntar à view e não ao banco é deliberado: é a view que a tela
// desenha, e é nela que a marca precisa chegar.
func (f sceneFixture) castMember(t *testing.T, characterID int64) table.Member {
	t.Helper()
	view, _, err := f.s.tableScene.LoadView(t.Context(), f.gm, f.campaignID, f.sessionID)
	if err != nil {
		t.Fatalf("montar a view: %v", err)
	}
	for _, m := range view.Group {
		if m.CharacterID == characterID {
			return m
		}
	}
	t.Fatalf("o personagem %d não está no elenco da view", characterID)
	return table.Member{}
}

// O ELENCO FERE E CURA QUEM NÃO ESTÁ NA FILA.
//
// As rotas de vital da fila são por `entryId`, e o elenco existe justamente para
// quem NÃO tem linha na iniciativa — o mestre curando a Arwen entre duas brigas
// é o caso comum, não a exceção.
//
// A asserção é sobre a FICHA, e não sobre a fila: escrever só na entrada
// compilaria, deixaria o painel com um número plausível, e a ficha do jogador
// continuaria com o PV de antes.
func TestTheCastHealsSomeoneWhoIsNotInTheTracker(t *testing.T) {
	f := newSceneFixture(t)

	// O CONTROLE: o herói NÃO está na fila. Sem ele o caso mediria o caminho da
	// fila com outra URL, que é o que ele existe para não fazer.
	if queue := stateOf(t, f.s.tableHost().Sessions(), f.sessionID).Initiative; len(queue) != 0 {
		t.Fatalf("a bancada já pôs %d na fila — o caso mediria o outro caminho", len(queue))
	}
	before := poolsOf(t, f.s, f.charID)

	// O STATUS NÃO BASTA, e descobri isso sabotando: numa cena servida a recusa
	// é CONTEÚDO e volta 200, com a frase no `command_error` do rodapé. Um
	// caso que olhasse só o código e a ficha passaria verde sobre um gesto que
	// escreveu a ficha e reprovou depois — que é exatamente a forma que a
	// sabotagem produziu.
	base := f.tableUrl() + "/elenco/" + strconv.FormatInt(f.charID, 10) + "/vitais/"
	for _, path := range []string{"hp/ferir/5", "mp/ferir/1"} {
		rec := f.requests(t, f.gm, "POST", base+path, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("%s deu %d: %s", path, rec.Code, rec.Body.String())
		}
		if body := rec.Body.String(); strings.Contains(body, "command_error") &&
			!strings.Contains(body, `"command_error":""`) {
			t.Fatalf("%s foi recusado apesar do 200: %s", path, firstRows(body, 6))
		}
	}

	after := poolsOf(t, f.s, f.charID)
	if after.HpCurrent != before.HpCurrent-5 {
		t.Errorf("a ficha ficou com %d PV; %d-5 = %d", after.HpCurrent, before.HpCurrent, before.HpCurrent-5)
	}
	if after.MpCurrent != before.MpCurrent-1 {
		t.Errorf("a ficha ficou com %d PM; %d-1 = %d", after.MpCurrent, before.MpCurrent, before.MpCurrent-1)
	}
}

// A MESMA TRAVA do "pôr na fila" vale para ferir, e é por isso que ela virou
// função.
//
// O id vem do CAMINHO, e o caminho é digitável: sem a conferência contra o
// roster, o mestre de uma mesa feriria o personagem de OUTRA campanha — que é
// pior que pô-lo na fila, porque escreve na ficha de um estranho.
func TestTheCastVitalsRefuseSomeoneOutsideTheRoster(t *testing.T) {
	f := newSceneFixture(t)
	outsider := seedCharacterAtLevel(t, f.s, f.player, "Forasteiro", "Guerreiro", 3, 0, 2)
	before := poolsOf(t, f.s, outsider)

	body := f.posts(t, f.gm,
		f.tableUrl()+"/elenco/"+strconv.FormatInt(outsider, 10)+"/vitais/hp/ferir/5", "")

	if !strings.Contains(body, "não é jogador desta campanha") {
		t.Errorf("a recusa não veio; a resposta foi:\n%s", firstRows(body, 6))
	}
	// O CONTROLE do erro: uma recusa que já tivesse ESCRITO seria pior que
	// nenhuma, e a frase sozinha não diria.
	if after := poolsOf(t, f.s, outsider); after.HpCurrent != before.HpCurrent {
		t.Errorf("a recusa feriu mesmo assim: %d virou %d", before.HpCurrent, after.HpCurrent)
	}
}

// COM linha na fila, ela ESPELHA o que o elenco fez — senão as duas telas
// mostram números diferentes do mesmo herói.
func TestTheCastVitalsMirrorIntoTheTrackerWhenThereIsALine(t *testing.T) {
	f := newSceneFixture(t)
	entryID := f.tracker(t)

	base := f.tableUrl() + "/elenco/" + strconv.FormatInt(f.charID, 10) + "/vitais/"
	if rec := f.requests(t, f.gm, "POST", base+"hp/ferir/5", ""); rec.Code != http.StatusOK {
		t.Fatalf("ferir pelo elenco deu %d", rec.Code)
	}

	sheet := poolsOf(t, f.s, f.charID)
	for _, e := range stateOf(t, f.s.tableHost().Sessions(), f.sessionID).Initiative {
		if e.ID != entryID {
			continue
		}
		if e.HpCurrent == nil || *e.HpCurrent != sheet.HpCurrent {
			t.Errorf("a fila ficou com %v e a ficha com %d — as duas telas divergiram",
				e.HpCurrent, sheet.HpCurrent)
		}
	}
}
