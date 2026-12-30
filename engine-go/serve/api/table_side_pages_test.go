package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"t20engine/serve/web/table"
)

// AS PÁGINAS À PARTE DO MESTRE (ALE-608): a mesa enxuta fica com a fila, o
// tabuleiro e a linha do turno, e o que era a coluna das Consultas abre cada um
// numa aba do navegador — Notas, Grupo, Elenco e Bestiário —, ao lado da TELA
// DA MESA, que é o tabuleiro para o display grande.

// sidePages são as páginas que o cabeçalho abre, com o rótulo do botão e o
// pedaço do endereço depois da sessão.
var sidePages = []struct{ Label, Path string }{
	{"Notas", "notas"},
	{"Grupo", "grupo"},
	{"Elenco", "elenco"},
	{"Bestiário", "bestiario"},
	{"Tela da mesa", "tela"},
}

func gmTableDoc(t *testing.T, f sceneFixture) *html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(gmRequest(t, f, f.tableUrl()).Body.String()))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// Cada página à parte é um módulo na mesa do desktop e uma superfície no celular — menos a Tela da mesa, que é de outro
// aparelho e segue sendo elo nos dois. O ALVO tem nome: clicar de novo traz a aba que já está aberta em vez de abrir outra.
func TestEverySidePageIsReachedFromTheGmTable(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	doc := gmTableDoc(t, f)
	bar, more := findNode(doc, "aria-label", "Superfícies do mestre"), findNode(doc, "id", "gm-more")
	if bar == nil || more == nil {
		t.Fatal("a mesa do mestre não tem a barra das superfícies ou o Mais")
	}
	for _, p := range sidePages {
		address := f.tableUrl() + "/" + p.Path
		window := fmt.Sprintf("t20-%s-%d", p.Path, f.sessionID)
		if p.Path == "tela" {
			links := findAll(doc, "href", address)
			if len(links) != 2 || findNode(more, "href", address) == nil {
				t.Errorf("a Tela da mesa tem %d elos; quero um no cabeçalho do desktop e um no Mais", len(links))
			}
			for _, link := range links {
				if attr(link, "target") != window {
					t.Errorf("a Tela da mesa abre em %q: sem um nome por sessão, cada clique abre outra aba", attr(link, "target"))
				}
			}
		} else {
			module := findNode(doc, "data-module-page", address)
			if module == nil || attr(module, "data-module-window") != window {
				t.Errorf("%s não é um módulo da mesa que abre em %q", p.Label, window)
			}
			if !strings.Contains(textOf(bar), p.Label) && !strings.Contains(textOf(more), p.Label) {
				t.Errorf("no celular não há caminho até %s", p.Label)
			}
		}
		if rec := gmRequest(t, f, address); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "scene-ds") {
			t.Errorf("a página de %s respondeu %d sem a cena", p.Label, rec.Code)
		}
	}
}

// As páginas são do MESTRE, e a trava é do servidor: o Grupo diz o PV de todo
// mundo, o Elenco e o Bestiário dizem os números de quem a mesa vai enfrentar.
func TestEverySidePageIsTheGmsAlone(t *testing.T) {
	f := newSceneFixture(t)
	for _, p := range sidePages {
		if rec := f.requests(t, f.player, http.MethodGet, f.tableUrl()+"/"+p.Path, ""); rec.Code != http.StatusForbidden {
			t.Errorf("o jogador abriu a página de %s (%d)", p.Label, rec.Code)
		}
	}
}

func TestTheGroupPageDrawsThePartyAndKeepsItLive(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	page := gmRequest(t, f, f.tableUrl()+"/grupo").Body.String()
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	group := findNode(doc, "id", "table-group")
	if group == nil {
		t.Fatal("a página do Grupo não tem a região do grupo")
	}
	sheetLink := findNode(group, "aria-label", "Abrir a ficha completa de Arcanista")
	if sheetLink == nil {
		t.Errorf("o Grupo não leva à ficha completa do Arcanista: %q", textOf(group))
	} else if href, want := attr(sheetLink, "href"), fmt.Sprintf("/personagens/%d", f.charID); href != want {
		t.Errorf("o \"Ficha\" do Arcanista leva a %q, e a ficha dele é %q", href, want)
	}
	if findNode(group, "aria-label", "Tirar 1 PV de Arcanista") == nil {
		t.Error("o Grupo não oferece o − do PV do Arcanista")
	}
	if findNode(doc, "id", "table-tracker") != nil {
		t.Error("a página do Grupo desenhou a fila")
	}
	if !strings.Contains(page, `data-text="$command_error"`) {
		t.Error("a página do Grupo não tem onde dizer a recusa: o − recusado não diria nada")
	}
	if !strings.Contains(page, f.tableUrl()+"/fluxo?pagina=grupo") {
		t.Error("a página do Grupo não abre o fluxo com a marca dela: ela não se atualizaria sozinha")
	}
}

func TestTheCastPageDrawsTheCastWithItsVerbs(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	f.posts(t, f.gm, f.tableUrl()+"/elenco/npc/do-verbete", `{"creature":"ogro","npc_name":"Capitão Varek"}`)
	page := gmRequest(t, f, f.tableUrl()+"/elenco").Body.String()
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	cast := findNode(doc, "id", "table-npcs")
	if cast == nil || !strings.Contains(textOf(cast), "Capitão Varek") {
		t.Fatal("a página do Elenco não mostra o NPC guardado")
	}
	edit := findNode(cast, "aria-label", "Editar o bloco de Capitão Varek")
	if edit == nil || !strings.Contains(textOf(cast), "Pôr na fila") {
		t.Errorf("a linha do NPC não tem o lápis e o Pôr na fila: %q", textOf(cast))
	}
	if findNode(doc, "aria-label", "Novo no elenco") == nil {
		t.Error("o Elenco não tem o Novo")
	}
	if findNode(doc, "aria-label", "Bloco do NPC") == nil {
		t.Error("a página do Elenco não tem o editor do bloco")
	}
	if findNode(cast, "href", f.tableUrl()+"/bestiario") == nil {
		t.Error("o Do bestiário não leva à página do Bestiário")
	}
	if !strings.Contains(page, f.tableUrl()+"/fluxo?pagina=elenco") {
		t.Error("a página do Elenco não abre o fluxo com a marca dela")
	}
	if !strings.Contains(page, `data-text="$command_error"`) || !strings.Contains(page, `data-text="$entry_sent"`) {
		t.Error("a página do Elenco não tem onde dizer a recusa e o Pôr na fila")
	}
	var varek int64
	for _, npc := range f.dbCast(t) {
		if npc.Name == "Capitão Varek" {
			varek = npc.ID
		}
	}
	sent := f.posts(t, f.gm, fmt.Sprintf("%s/elenco/npc/%d/na-fila", f.tableUrl(), varek), "")
	if !strings.Contains(sent, "Capitão Varek entrou na fila.") {
		t.Errorf("o Pôr na fila do Elenco não diz que funcionou: %s", signalsLine(sent))
	}
}

// O BESTIÁRIO é a mesma rota que o painel já remendava: o navegador que a
// abre recebe a PÁGINA, e o Datastar continua recebendo o remendo.
func TestTheBestiaryPageListsTheCreaturesAndSendsToTheQueue(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	page := gmRequest(t, f, f.tableUrl()+"/bestiario?criatura=ogro&abrir=1").Body.String()
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	bestiary := findNode(doc, "id", "table-bestiary")
	if bestiary == nil || !strings.Contains(textOf(bestiary), "Ogro") {
		t.Fatal("a página do Bestiário não lista as criaturas")
	}
	// A criatura aberta pelo ENDEREÇO nasce com o ajuste do livro: sem a
	// semente, o PV do ajuste seria 0 e o Pôr na fila seria recusado.
	if root := findNode(doc, "class", "ds-gm-consult"); root == nil || !strings.Contains(attr(root, "data-signals"), `"entry_hp":130`) {
		t.Error("a criatura aberta pelo endereço não semeou o PV do livro no ajuste")
	}
	if !strings.Contains(page, f.tableUrl()+"/bestiario/enviar&#39;") {
		t.Error("o Pôr na fila não posta para o envio do Bestiário")
	}
	if !strings.Contains(page, f.tableUrl()+"/elenco/npc/do-verbete&#39;") {
		t.Error("o Guardar no elenco não posta para o elenco da campanha")
	}
	// A recusa APAGA a frase do acerto anterior: "entrou na fila" ao lado do
	// erro seria a confirmação certa sobre o gesto errado.
	refused := f.posts(t, f.gm, f.tableUrl()+"/bestiario/enviar",
		`{"creature":"grifo-de-neon","entry_hp":10,"entry_initiative":10,"entry_copies":1}`)
	if !strings.Contains(refused, `"entry_sent":""`) {
		t.Errorf("a recusa deixou a frase do acerto acesa: %s", signalsLine(refused))
	}
	sent := f.posts(t, f.gm, f.tableUrl()+"/bestiario/enviar",
		`{"creature":"ogro","entry_hp":30,"entry_initiative":7,"entry_copies":2}`)
	if strings.Contains(sent, `id="table-tracker"`) {
		t.Error("o Pôr na fila remendou a fila numa página que não a tem")
	}
	if !strings.Contains(sent, "entry_sent") {
		t.Error("o Bestiário não diz que a criatura entrou na fila: com a fila noutra aba, o clique não teria resposta")
	}
	ogres := 0
	for _, e := range stateOf(t, f.s.sessions, f.sessionID).Initiative {
		if strings.HasPrefix(e.Label, "Ogro") && e.Label != "Ogro cansado" {
			ogres++
		}
	}
	if ogres != 2 {
		t.Errorf("o Pôr 2 na fila pôs %d ogros", ogres)
	}
}

// O FLUXO DE CADA PÁGINA manda só as regiões que ela tem, cada uma uma vez
// na página: as duas pontas são escritas em lugares diferentes, e discordar não
// dá erro em lugar nenhum — o remendo simplesmente não pousa.
func TestEachSidePageStreamSendsOnlyTheRegionsItHas(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	for _, page := range []string{"grupo", "elenco"} {
		doc := gmRequest(t, f, f.tableUrl()+"/"+page).Body.String()
		view, _, err := f.s.tableScene.LoadView(t.Context(), f.gm, f.campaignID, f.sessionID)
		if err != nil {
			t.Fatalf("montar a view: %v", err)
		}
		view.Page = table.SidePageFor(page)
		regions := table.TableRegions(view)
		// O CONTROLE: sem região nenhuma, o laço abaixo é verde sobre nada.
		if len(regions) == 0 {
			t.Fatalf("o fluxo da página %s não manda região nenhuma", page)
		}
		for _, r := range regions {
			if n := strings.Count(doc, `id="`+r.ID+`"`); n != 1 {
				t.Errorf("o fluxo da página %s manda %q, e a página a tem %d vezes", page, r.ID, n)
			}
		}
	}
}
