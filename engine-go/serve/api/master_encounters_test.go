package api

import (
	"net/http"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// Os guardas do CONSTRUTOR DE ENCONTROS (ALE-259).
//
// A conta em si é do `engine` e tem os testes dela lá, contra o livro. O que se
// prende aqui é a ÁLGEBRA DO RASCUNHO e a tradução do gesto — que é onde um
// erro apaga o encontro do mestre sem avisar.

// TestTheAddGestureReturnsAPatch, e não uma página: recarregar no meio
// da montagem perderia o rascunho, que só vive nos sinais.
func TestTheAddGestureReturnsAPatch(t *testing.T) {
	s := newTestServer(t)
	eu := seedUser(t, s, "mestre@t20.local")

	rec := pedeNoMestre(t, s, eu, "POST", "/mestre/encontros/adicionar/ogro", `{"encounter_rows":[]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("Content-Type %q — o gesto navegou em vez de remendar", ct)
	}
	// O botão de REMOVER só existe na linha do encontro montado: o nome sozinho está sempre na lista de escolher.
	if !strings.Contains(rec.Body.String(), `aria-label="Remover Ogro do encontro"`) {
		t.Error("o ogro acrescentado não está no encontro do remendo")
	}
}

// O construtor veste a moldura da Mesa do Mestre, com o nome no cabeçalho, a lista de
// criaturas à vista sem precisar de busca e o diálogo de acrescentar do celular.
func TestTheEncounterBuilderWearsTheMasterFrame(t *testing.T) {
	s := newTestServer(t)
	eu := seedUser(t, s, "mestre@t20.local")
	body := pedeNoMestre(t, s, eu, "GET", "/mestre/encontros?nivel=3&grupo=4&c=ogro:2", "").Body.String()

	if !strings.Contains(body, `<h1 class="ds-header-title">Encontros</h1>`) {
		t.Error("o cabeçalho não diz Encontros")
	}
	menu := sliceBetween(t, body, `class="ds-side-menu"`, "</nav>")
	if current := sliceBetween(t, menu, `href="/mestre/encontros"`, ">"); !strings.Contains(current, `aria-current="page"`) {
		t.Errorf("o menu não marca Encontros: %s", current)
	}
	if !strings.Contains(body, `aria-label="Acrescentar Bandido ao encontro"`) {
		t.Error("sem termo digitado, a lista não traz as criaturas")
	}
	if !strings.Contains(body, `commandfor="encounter-add"`) || !strings.Contains(body, `id="encounter-add"`) {
		t.Error("o celular não tem o diálogo de acrescentar")
	}
	if !strings.Contains(body, ">2×</span>") {
		t.Error("a lista não diz que já há 2 ogros no encontro")
	}
	// O link fica na cena, que é o que o remendo atualiza: o botão mora no cabeçalho,
	// que o remendo não alcança, e carregaria o endereço de quando a página abriu.
	scene := sliceBetween(t, body, `id="encounters"`, ">")
	if !strings.Contains(scene, "nivel=3") || !strings.Contains(scene, "c=ogro%3A2") {
		t.Errorf("a cena não carrega o endereço do encontro: %s", scene)
	}
}

// A dificuldade sai num selo, com o tom de cada faixa. Dois ogros valem ND 6 pelo
// livro (4 + 2·log2(2), p282), e a faixa é a diferença para o nível do grupo (p281).
func TestTheDifficultySealHasTheToneOfItsBand(t *testing.T) {
	s := newTestServer(t)
	eu := seedUser(t, s, "mestre@t20.local")

	for level, want := range map[string]string{
		"3": `<span class="ds-seal" data-tone="danger">Mortal</span>`,
		"5": `<span class="ds-seal" data-tone="warn">Difícil</span>`,
		"6": `<span class="ds-seal" data-tone="neutral">Médio</span>`,
		"8": `<span class="ds-seal" data-tone="good">Fácil</span>`,
		"9": `<span class="ds-seal" data-tone="good">Trivial</span>`,
	} {
		body := pedeNoMestre(t, s, eu, "GET", "/mestre/encontros?grupo=4&c=ogro:2&nivel="+level, "").Body.String()
		if !strings.Contains(body, want) {
			t.Errorf("nível %s: a página não traz %s", level, want)
		}
	}
}

// Sem criatura não há o que julgar: o encontro vazio não ganha selo de dificuldade,
// embora a conta dê "Fácil" para ND 0 contra um grupo de nível 1.
func TestAnEmptyEncounterHasNoDifficultySeal(t *testing.T) {
	s := newTestServer(t)
	eu := seedUser(t, s, "mestre@t20.local")

	body := pedeNoMestre(t, s, eu, "GET", "/mestre/encontros", "").Body.String()
	if strings.Contains(body, `class="ds-seal"`) {
		t.Error("o encontro vazio saiu com selo de dificuldade")
	}
	// O CONTROLE: com criatura o selo sai, senão a ausência não diria nada.
	full := pedeNoMestre(t, s, eu, "GET", "/mestre/encontros?c=ogro:1", "").Body.String()
	if !strings.Contains(full, `class="ds-seal"`) {
		t.Error("o encontro com criatura perdeu o selo")
	}
}

// O LINK DE COPIAR REABRE O MESMO ENCONTRO, pelo fio inteiro: a cena leva o
// endereço no `data-url`, e abri-lo devolve o mesmo veredito. Nível e grupo saem
// dos padrões de propósito — um link que os perdesse reabriria a composição
// certa com a conta errada, e as criaturas sozinhas não acusariam.
func TestTheCopyLinkOfTheSceneReopensTheSameEncounter(t *testing.T) {
	s := newTestServer(t)
	gm := seedUser(t, s, "mestre@t20.local")
	encounter := func(path string) (*html.Node, string) {
		t.Helper()
		doc, err := html.Parse(strings.NewReader(pedeNoMestre(t, s, gm, "GET", path, "").Body.String()))
		if err != nil {
			t.Fatal(err)
		}
		scene := findNode(doc, "id", "encounters")
		if scene == nil {
			t.Fatalf("%s não desenhou a cena dos encontros", path)
		}
		return scene, textOf(scene)
	}

	scene, before := encounter("/mestre/encontros?nivel=3&grupo=4&c=ogro:2")
	// O CONTROLE: o encontro chegou montado. Sem ele, dois vereditos vazios
	// seriam iguais e o caso passaria sem medir nada. Lido no encontro montado, porque
	// a lista de escolher criatura escreve Ogro de todo jeito.
	if built := listNamed(scene, "No encontro"); built == nil || !strings.Contains(textOf(built), "Ogro") {
		t.Fatalf("o encontro não tem o ogro que o endereço pediu: %q", before)
	}
	link := attr(scene, "data-url")
	if !strings.Contains(link, "nivel=3") || !strings.Contains(link, "grupo=4") {
		t.Errorf("o data-url perdeu o nível ou o grupo: %q", link)
	}
	if _, after := encounter(link); after != before {
		t.Errorf("o encontro voltou diferente pelo link %q:\nantes  %q\ndepois %q", link, before, after)
	}
}
