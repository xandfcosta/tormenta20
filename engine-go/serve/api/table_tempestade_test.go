package api

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// A SESSÃO DO JOGADOR tem a barra das quatro superfícies e a Ficha embutida, que não repete o cabeçalho da sessão e
// troca de seção sem sair dela.
func TestThePlayerSessionHasTheFourSurfacesAndTheSheet(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	page := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String()

	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	surfaces := findNode(doc, "aria-label", "Superfícies da sessão")
	if surfaces == nil {
		t.Fatal("a sessão do jogador não tem a barra da sessão")
	}
	for _, s := range []string{"Ações", "Ficha", "Mesa", "Tabuleiro"} {
		if !strings.Contains(textOf(surfaces), s) {
			t.Errorf("a barra da sessão não tem %s", s)
		}
	}
	sheet := findNode(doc, "id", "sheet-scene")
	if sheet == nil {
		t.Fatal("a sessão do jogador não traz a Ficha embutida")
	}
	sheetHTML := renderNode(t, sheet)
	if strings.Contains(sheetHTML, "ds-sheet-head") {
		t.Error("a Ficha embutida repete o cabeçalho da ficha solta, e a sessão já tem o dela")
	}
	sections := findNode(sheet, "aria-label", "Seções da ficha")
	if sections == nil || !strings.Contains(renderNode(t, sections), "embutida=1") {
		t.Error("as seções da Ficha embutida não trocam de aba dentro da sessão")
	}
}

// O FLUXO REMANDA O CABEÇALHO do jogador quando a vez anda: ele diz de quem é a vez, e sem o quadro novo diria a
// anterior até recarregar.
func TestTheStreamSendsThePlayerHeaderAgainWhenTheTurnMoves(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	srv := httptest.NewServer(f.s.WebRouter())
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+f.tableUrl()+"/fluxo", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+f.token(t, f.player))
	req.Header.Set("Datastar-Request", "true")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("abrir o fluxo: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	reader := bufio.NewReader(resp.Body)

	nextHeader := func(when string) {
		for range 30 {
			if frame := readsFrame(t, reader); strings.Contains(frame, `id="table-header"`) {
				return
			}
		}
		t.Fatalf("o fluxo não mandou o cabeçalho %s", when)
	}
	nextHeader("no primeiro quadro")

	f.posts(t, f.gm, f.tableUrl()+"/iniciativa/proxima-vez", "{}")
	nextHeader("depois da vez")
}

// AS AÇÕES DA SESSÃO DO JOGADOR (ALE-473), pelo mockup aprovado: a barra de alvo
// fixa no topo, que carrega de quem é a vez (`my_turn`), e as ações desenhadas
// no kit. O que gasta a vez lê o alvo E a vez; a reação, não.
func TestTheTargetBarOfTheActionsCarriesWhoseTurnItIs(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	page := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String()
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	target := findNode(doc, "id", "table-turn-target")
	if target == nil || !strings.Contains(attr(target, "data-signals"), "my_turn") {
		t.Fatal("a barra de alvo não carrega de quem é a vez")
	}
	if findNode(target, "data-bind", "turn_target") == nil {
		t.Error("a barra de alvo não escolhe o alvo")
	}
	actions := findNode(doc, "id", "actions-scene")
	if actions == nil || findNode(actions, "class", "ds-list") == nil {
		t.Fatal("as Ações não estão desenhadas no kit")
	}
	if !regexp.MustCompile(`data-attr:disabled="[^"]*\$turn_target === (&#39;|')(&#39;|')[^"]*!\$my_turn|data-attr:disabled="[^"]*!\$my_turn[^"]*\$turn_target`).MatchString(renderNode(t, actions)) {
		t.Error("o ataque não espera o alvo E a vez")
	}
}

// A MESA DA SESSÃO DO JOGADOR (ALE-473), pelo mockup aprovado `mesa.html`: em
// combate, a fila com quem joga agora e o PV dos outros oculto; o registro
// encolhido para quem já está na fila; e o grupo.
func TestTheParallelSessionDrawsTheTable(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	page := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String()
	if strings.Contains(page, "Mesa ainda está na sessão de hoje") {
		t.Fatal("a Mesa da sessão do jogador ainda leva à sessão de hoje")
	}
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	for id, wants := range map[string][]string{
		"table-tracker":  {"Iniciativa", "Ogro cansado", "PV ocultos pelo mestre", "Arcanista", "você"},
		"table-register": {"Você está na fila com 12"},
		"table-party":    {"Grupo", "Arcanista"},
	} {
		region := findNode(doc, "id", id)
		if region == nil {
			t.Errorf("a Mesa não tem a região %s", id)
			continue
		}
		if findNode(region, "class", "ds-list") == nil && id != "table-register" {
			t.Errorf("a região %s não está desenhada no kit", id)
		}
		text := textOf(region)
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("a região %s não mostra %q", id, want)
			}
		}
	}
}

// O TABULEIRO DA SESSÃO DO JOGADOR (ALE-473), pelo mockup aprovado
// `tabuleiro.html`: o mapa é o de hoje, e o que flutua em volta veste o kit —
// o nome do lugar, o enquadramento e a barra das ferramentas do jogador com o
// nome escrito. As ferramentas do mestre não chegam ao HTML do jogador.
func TestTheParallelSessionDrawsTheBoard(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	closed := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String()
	if !strings.Contains(closed, "O mestre ainda não abriu um tabuleiro") {
		t.Error("sem tabuleiro, a sessão do jogador não diz que o mestre ainda não abriu")
	}
	if rec := f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/tabuleiro/abrir",
		`{"new_place":"Taverna do Javali","new_ground":"tavern"}`); rec.Code != http.StatusOK {
		t.Fatalf("abrir o tabuleiro deu %d", rec.Code)
	}
	page := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String()
	if strings.Contains(page, "Tabuleiro ainda está na sessão de hoje") {
		t.Fatal("o Tabuleiro da sessão do jogador ainda leva à sessão de hoje")
	}
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	region := findNode(doc, "id", "table-board")
	if region == nil {
		t.Fatal("a sessão do jogador não tem a região table-board")
	}
	if findNode(region, "id", "board-scene") == nil {
		t.Error("o Tabuleiro paralelo não desenha o mapa de hoje")
	}
	if strings.Contains(renderNode(t, region), "board-rail") {
		t.Error("o Tabuleiro paralelo ainda desenha o trilho de hoje")
	}
	tools := findNode(region, "aria-label", "Ferramentas do mapa")
	if tools == nil {
		t.Fatal("o Tabuleiro paralelo não tem a barra das ferramentas")
	}
	text := textOf(tools)
	for _, want := range []string{"Mover", "Vista", "Régua", "Gabarito"} {
		if !strings.Contains(text, want) {
			t.Errorf("a barra das ferramentas não escreve %q: %q", want, text)
		}
	}
	for _, gmOnly := range []string{"Marcar", "Borracha"} {
		if strings.Contains(renderNode(t, tools), gmOnly) {
			t.Errorf("a barra do jogador oferece %q, que é do mestre", gmOnly)
		}
	}
	if !strings.Contains(textOf(region), "Taverna do Javali") {
		t.Error("o Tabuleiro paralelo não diz o nome do lugar")
	}
}
