package api

import (
	"fmt"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"t20engine/domain/book"
)

// catalogTitles é o endereço e o nome de cada catálogo. Os nomes estão escritos à mão de propósito: o cabeçalho é o
// que diz à pessoa onde ela está.
var catalogTitles = map[string]string{
	"classes": "Classes", "condicoes": "Condições", "deuses": "Deuses",
	"efeitos": "Efeitos", "escolas": "Escolas", "itens": "Itens",
	"magias": "Magias", "pericias": "Perícias", "perigos": "Perigos", "poderes": "Poderes", "racas": "Raças",
}

// Os catálogos vestem a moldura da Mesa do Mestre, cada um com o próprio nome no cabeçalho.
func TestEveryCatalogWearsTheMasterFrame(t *testing.T) {
	s := newTestServer(t)
	gm := seedUser(t, s, "mestre@t20.local")

	for slug, title := range catalogTitles {
		t.Run(slug, func(t *testing.T) {
			body := pedeNoMestre(t, s, gm, "GET", "/mestre/"+slug, "").Body.String()
			if !strings.Contains(body, `<h1 class="ds-header-title">`+title+`</h1>`) {
				t.Errorf("o cabeçalho não diz %q", title)
			}
			menu := sliceBetween(t, body, `class="ds-side-menu"`, "</nav>")
			current := sliceBetween(t, menu, `href="/mestre/`+slug+`"`, ">")
			if !strings.Contains(current, `aria-current="page"`) {
				t.Errorf("o menu não marca %s como a tela atual: %s", slug, current)
			}
		})
	}
}

// Sem nenhum crachá aceso o cabeçalho diz o tamanho do catálogo, e com um aceso
// ele diz quanto do catálogo sobrou.
func TestTheCatalogHeadSaysHowMuchIsLeft(t *testing.T) {
	s := newTestServer(t)
	gm := seedUser(t, s, "mestre@t20.local")

	whole := pedeNoMestre(t, s, gm, "GET", "/mestre/condicoes", "").Body.String()
	if !strings.Contains(whole, "<span>Condições</span><span>35</span>") {
		t.Error("o catálogo inteiro não diz que tem 35 verbetes")
	}
	filtered := pedeNoMestre(t, s, gm, "GET", "/mestre/condicoes?efeito=medo", "").Body.String()
	if !strings.Contains(filtered, "<span>Condições</span><span>2 de 35</span>") {
		t.Error("o catálogo filtrado não diz quanto sobrou de 35")
	}
}

// A caixa do elo desenha TODO catálogo que um elo cita: sem o cartão do catálogo a caixa abre vazia, e o elo parece
// quebrado. Os elos saem das páginas dos catálogos, para o que nascer amanhã ser medido sozinho.
func TestTheEntryBoxDrawsEveryCatalogALinkCanCite(t *testing.T) {
	s := newTestServer(t)
	gm := seedUser(t, s, "mestre@t20.local")

	citedEntry := map[string]string{}
	for slug := range catalogTitles {
		page := parsedPage(t, pedeNoMestre(t, s, gm, "GET", "/mestre/"+slug, ""))
		for _, link := range elementsWhere(page, func(n *html.Node) bool { return attr(n, "data-aba") != "" }) {
			citedEntry[attr(link, "data-aba")] = attr(link, "data-entrada")
		}
	}
	for tab, id := range citedEntry {
		markup := frameMarkup(pedeNoMestre(t, s, gm, "GET", fmt.Sprintf("/verbete?aba=%s&entrada=%s", tab, id), "").Body.String())
		doc, err := html.Parse(strings.NewReader(markup))
		if err != nil {
			t.Fatalf("o remendo de %s/%s não se lê: %v", tab, id, err)
		}
		box, title := findNode(doc, "id", "crossref-entry"), findNode(doc, "id", "entry-in-dialog-title")
		if box == nil || title == nil {
			t.Errorf("o remendo de %s/%s não traz a caixa e o título dela", tab, id)
			continue
		}
		// O nome vem do título, que é outro elemento do remendo: na caixa, quem o escreve é o cartão.
		if name := strings.TrimSpace(textOf(title)); !strings.Contains(textOf(box), name) {
			t.Errorf("a caixa de %s/%s não desenhou o cartão de %q", tab, id, name)
		}
	}
	// O DENOMINADOR: os catálogos que os cartões do livro citam hoje.
	for _, tab := range []string{"classes", "condicoes", "efeitos", "escolas", "pericias", "poderes", "racas"} {
		if citedEntry[tab] == "" {
			t.Errorf("nenhum elo cita %s: a varredura parou de achar os elos", tab)
		}
	}
}

// "31 poderes de classe" leva aos poderes daquela classe, e o número tem de ser o
// que o filtro mostra: um elo que promete 31 e entrega outra conta faz o mestre
// desconfiar dos dois.
func TestTheClassPowerCountLeadsToThatManyPowers(t *testing.T) {
	s := newTestServer(t)
	gm := seedUser(t, s, "mestre@t20.local")

	_, classes, _ := book.CharacterCatalogs()
	page := pedeNoMestre(t, s, gm, "GET", "/mestre/classes", "").Body.String()
	for _, c := range classes {
		address := "/mestre/poderes?fonte=" + c.Name
		if !strings.Contains(page, `href="`+address+`"`) {
			t.Errorf("o cartão de %s não leva a %s", c.Name, address)
			continue
		}
		filtered := pedeNoMestre(t, s, gm, "GET", address, "").Body.String()
		want := fmt.Sprintf("<span>%d de ", c.Powers)
		if !strings.Contains(filtered, want) {
			t.Errorf("%s promete %d poderes e o filtro não mostra essa conta", c.Name, c.Powers)
		}
	}
}

// A duração da magia é escrita como o livro escreve, e não como a chave que o motor
// lê. "definida" não sai: é a magia cuja duração o próprio texto diz.
func TestTheSpellDurationComesOutWrittenAndNotAsAKey(t *testing.T) {
	s := newTestServer(t)
	gm := seedUser(t, s, "mestre@t20.local")

	body := pedeNoMestre(t, s, gm, "GET", "/mestre/magias", "").Body.String()
	for _, written := range []string{"Duração: instantânea", "Duração: 1 dia", "Duração: cena"} {
		if !strings.Contains(body, written) {
			t.Errorf("nenhuma magia diz %q", written)
		}
	}
	for _, key := range []string{"Duração: instantanea", "Duração: dia", "Duração: definida"} {
		if strings.Contains(body, key) {
			t.Errorf("a tela escreveu a chave: %q", key)
		}
	}
}

// O título da caixa diz o que ela mostra: o verbete pelo nome, e os aprimoramentos
// como aprimoramentos. O título vem no mesmo remendo do miolo.
func TestTheEntryBoxTitleSaysWhatItShows(t *testing.T) {
	s := newTestServer(t)
	gm := seedUser(t, s, "mestre@t20.local")

	for address, want := range map[string]string{
		"/verbete?aba=condicoes&entrada=abalado":                        ">Abalado</h2>",
		"/verbete?aba=escolas&entrada=evocacao":                         ">Evocação</h2>",
		"/verbete?aba=magias&parte=aprimoramentos&entrada=bola-de-fogo": ">Aprimoramentos de Bola de Fogo</h2>",
		"/verbete?aba=efeitos&entrada=nao-existe":                       ">Verbete</h2>",
	} {
		body := pedeNoMestre(t, s, gm, "GET", address, "").Body.String()
		if !strings.Contains(body, `id="entry-in-dialog-title"`) {
			t.Errorf("%s: o remendo não traz o título da caixa", address)
		}
		if !strings.Contains(body, want) {
			t.Errorf("%s: o título não diz %q", address, want)
		}
	}
}

// Quem filtra ganha o botão e o diálogo, e o catálogo sem filtro (Classes) não
// ganha botão que abre o nada.
func TestTheCatalogFiltersOpenInADialog(t *testing.T) {
	s := newTestServer(t)
	gm := seedUser(t, s, "mestre@t20.local")

	spells := pedeNoMestre(t, s, gm, "GET", "/mestre/magias", "").Body.String()
	if !strings.Contains(spells, `commandfor="catalog-filters"`) || !strings.Contains(spells, `id="catalog-filters"`) {
		t.Error("Magias não oferece os filtros num diálogo")
	}
	classes := pedeNoMestre(t, s, gm, "GET", "/mestre/classes", "").Body.String()
	if strings.Contains(classes, `commandfor="catalog-filters"`) {
		t.Error("Classes não tem filtro, e ofereceu o botão mesmo assim")
	}
}

// EM TODA PARADA do menu do mestre, o botão dos filtros abre um diálogo QUE ESTÁ NA PÁGINA, e os filtros
// em linha existem para o desktop. O guarda de ids da `convention` lê o fonte e não sabe em que página cada
// id cai; aqui a pergunta é por página. Quem diz que o botão aparece só abaixo do desktop é o CSS, e isso o
// `gm-lists.spec.ts` mede parada a parada.
func TestEveryMasterStopWithFiltersHasTheirDialog(t *testing.T) {
	s := newTestServer(t)
	gm := seedUser(t, s, "mestre@t20.local")
	menu, err := html.Parse(strings.NewReader(pedeNoMestre(t, s, gm, "GET", "/mestre/bestiario", "").Body.String()))
	if err != nil {
		t.Fatal(err)
	}
	nav := findNode(menu, "aria-label", "Ferramentas do mestre")
	if nav == nil {
		t.Fatal("a página não tem o menu do mestre")
	}
	stops := elementsWhere(nav, func(n *html.Node) bool { return n.Data == "a" && attr(n, "href") != "" })
	if len(stops) < 10 {
		t.Fatalf("o menu do mestre tem %d paradas, e são mais de dez: o seletor parou de casar", len(stops))
	}
	withFilters := 0
	for _, stop := range stops {
		address := attr(stop, "href")
		body := pedeNoMestre(t, s, gm, "GET", address, "").Body.String()
		if !strings.Contains(body, `commandfor="catalog-filters"`) {
			continue
		}
		withFilters++
		if !strings.Contains(body, `id="catalog-filters"`) {
			t.Errorf("%s oferece o botão dos filtros e não tem o diálogo: o botão abre o nada", address)
		}
		if !strings.Contains(body, "ds-catalog-filters-inline") {
			t.Errorf("%s tem o diálogo e não tem os filtros em linha: o desktop fica sem filtro", address)
		}
	}
	// O DENOMINADOR: medido, sete paradas filtram.
	if withFilters < 7 {
		t.Errorf("%d paradas oferecem filtros, e são pelo menos sete: o `commandfor` parou de casar", withFilters)
	}
}

// O botão "Filtros" diz quantos estão ligados: no celular, com o diálogo fechado, é o
// único sinal de relance de que a lista está filtrada. No Bestiário a faixa de ND
// conta como um filtro só, por mais que os dois campos tenham mudado.
func TestTheFiltersButtonSaysHowManyAreOn(t *testing.T) {
	s := newTestServer(t)
	gm := seedUser(t, s, "mestre@t20.local")

	for address, want := range map[string]string{
		"/mestre/condicoes":                                  ">Filtros</button>",
		"/mestre/condicoes?efeito=medo":                      ">Filtros · 1</button>",
		"/mestre/magias?circulo=1&circulo=2&escola=evocacao": ">Filtros · 3</button>",
		"/mestre/bestiario":                                  ">Filtros</button>",
		"/mestre/bestiario?tipos=animal,planar":              ">Filtros · 2</button>",
		"/mestre/bestiario?nd-min=5&nd-max=10":               ">Filtros · 1</button>",
		"/mestre/bestiario?tipos=animal&nd-min=5":            ">Filtros · 2</button>",
	} {
		body := pedeNoMestre(t, s, gm, "GET", address, "").Body.String()
		if !strings.Contains(body, want) {
			t.Errorf("%s: o botão não diz %q", address, want)
		}
	}
}
