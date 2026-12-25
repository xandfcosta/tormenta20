package master

import (
	"regexp"
	"strings"
	"testing"

	"t20engine/domain/book"
	"t20engine/serve/web/bookui"
)

// Os guardas dos CATÁLOGOS.

// AMOSTRAGEM e não enumeração: UM guarda percorre o DADO e cobra rótulo para
// cada valor distinto que encontra, então ele cresce sozinho quando o livro ganha
// uma escola de magia nova. Um guarda por tabela deixa passar o valor que
// ninguém lembrou de exemplificar — foi assim que 27 criaturas passaram a mostrar
// o dado cru com sete guardas no ar, todos usando o MESMO valor de exemplo.
//
// Provado VERMELHO removendo a linha "catalyst" do `book.categoryLabel`.
func TestEveryBookValueHasALabel(t *testing.T) {
	a := book.Catalogs()
	if len(a.Spells) == 0 || len(a.Items) == 0 {
		t.Fatal("catálogo vazio: não há o que medir, e verde aqui não valeria nada")
	}

	cobra := func(field string, values map[string]int, label func(string) string) {
		for v, howMany := range values {
			if v == "" {
				continue
			}
			if label(v) == v {
				t.Errorf("%s %q (%d entradas) sai na tela como o dado cru", field, v, howMany)
			}
		}
	}

	executions, reaches := map[string]int{}, map[string]int{}
	for _, m := range a.Spells {
		executions[m.Execution]++
		reaches[m.Range]++
	}
	categories := map[string]int{}
	for _, i := range a.Items {
		categories[i.Category]++
	}

	cobra("execução", executions, book.CastingName)
	cobra("alcance", reaches, book.RangeName)
	cobra("categoria", categories, book.CategoryName)
}

// "luz cur" só casa com o que carrega as duas coisas. É a regra que separa esta
// busca da das outras cenas.
func TestTheSearchRequiresEveryTerm(t *testing.T) {
	fields := []string{"Curar Ferimentos", "Restaura pontos de vida ao toque."}
	cases := []struct {
		search string
		square bool
		by     string
	}{
		{"curar", true, "termo único que existe"},
		{"curar toque", true, "dois termos, um no nome e outro na descrição"},
		{"curar dragão", false, "o segundo termo não existe em campo nenhum"},
		{"", true, "não digitar não é filtrar"},
		{"   ", true, "só espaço também não é filtrar"},
		{"CURAR", true, "caixa não separa"},
		{"ferimento", true, "prefixo casa por substring"},
		// A diferença para o `search.Matches`: LÁ isto casaria por subsequência
		// (c-u-r-r nas letras de "Curar"), e uma consulta de regra que devolve
		// quase-acerto no meio da sessão parece defeito.
		{"crr", false, "subsequência NÃO casa: esta busca não é tolerante a typo"},
	}
	for _, c := range cases {
		if got := matchesAllTerms(fields, c.search); got != c.square {
			t.Errorf("casaTodosOsTermos(%q) = %v, quero %v — %s", c.search, got, c.square, c.by)
		}
	}
}

// Ninguém digita til no meio da sessão.
func TestAnAccentDoesNotSplitTheSearch(t *testing.T) {
	fields := []string{"Ilusão Lacerante", "Cria uma imagem que fere."}
	for _, search := range []string{"ilusao", "Ilusão", "ILUSAO", "imagem"} {
		if !matchesAllTerms(fields, search) {
			t.Errorf("%q não casou com %v", search, fields)
		}
	}
}

// Buscar varre os catálogos, e não só a aba aberta: filtrar só a aba ativa faz
// "bola de fogo" digitado em Condições dizer "nada encontrado" com a magia
// existindo. A aba é para NAVEGAR sem termo; com termo, o assunto é o acervo.
func TestSearchingSweepsTheFourCatalogs(t *testing.T) {
	v := loadCollection(collectionCriteria{Term: "fogo", Aba: "condicoes"}, bookui.BookAddress{})
	if !v.Searching() {
		t.Fatal("a cena não se considerou em busca")
	}
	foundSpell := false
	for _, g := range v.Groups {
		if g.Label == "Magias" && g.Count() > 0 {
			foundSpell = true
		}
		if g.Count() == 0 {
			t.Errorf("o grupo %q veio vazio — cabeçalho sobre nada é ruído", g.Label)
		}
	}
	if !foundSpell {
		t.Error("buscar 'fogo' com a aba em Condições não achou magia nenhuma (ALE-22)")
	}
}

// Sem termo a cena é um catálogo por vez.
func TestWithoutASearchOnlyTheOpenTabShows(t *testing.T) {
	a := book.Catalogs()
	for _, tc := range []struct {
		aba     string
		label   string
		howMany int
	}{
		{"condicoes", "Condições", len(a.Conditions)},
		{"magias", "Magias", len(a.Spells)},
		{"poderes", "Poderes", len(a.Powers)},
		{"itens", "Itens", len(a.Items)},
	} {
		t.Run(tc.aba, func(t *testing.T) {
			v := loadCollection(collectionCriteria{Aba: tc.aba}, bookui.BookAddress{})
			if len(v.Groups) != 1 {
				t.Fatalf("%d grupos, quero 1", len(v.Groups))
			}
			if v.Groups[0].Label != tc.label {
				t.Errorf("grupo %q, quero %q", v.Groups[0].Label, tc.label)
			}
			if v.Findings != tc.howMany {
				t.Errorf("%d entradas, quero as %d do catálogo inteiro", v.Findings, tc.howMany)
			}
		})
	}
}

// O `?aba=` é endereço e alguém o digita errado — cair em tela vazia leria como
// catálogo quebrado.
func TestAnInventedTabFallsBackToTheFirst(t *testing.T) {
	v := loadCollection(collectionCriteria{Term: "", Aba: "grimorios-proibidos"}, bookui.BookAddress{})
	if v.Aba != "condicoes" {
		t.Errorf("aba %q, quero cair em condicoes", v.Aba)
	}
	if v.Findings == 0 {
		t.Error("aba inventada devolveu tela vazia")
	}
}

// Os poderes vêm dos três catálogos achatados, com a fonte preservada.
//
// O achatamento é o ponto da ferramenta — o livro espalha poder por três
// lugares e o mestre quer uma lista só —, e o que ele não pode perder é DE ONDE
// veio. Sem a fonte, "Ataque Poderoso" não diz se é poder de classe ou geral.
func TestPowersComeFromTheThreeCatalogs(t *testing.T) {
	sources := map[string]int{}
	for _, p := range book.Catalogs().Powers {
		switch {
		case strings.HasPrefix(p.ID, "general."):
			sources["geral"]++
		case strings.HasPrefix(p.Source, "Divino · "):
			sources["divino"]++
		default:
			sources["classe"]++
		}
		if p.Source == "" {
			t.Fatalf("o poder %q não diz de onde veio", p.Name)
		}
	}
	for _, expected := range []string{"classe", "geral", "divino"} {
		if sources[expected] == 0 {
			t.Errorf("nenhum poder de %q — um dos três catálogos não entrou", expected)
		}
	}
	// O número dos DIVINOS está preso porque a lacuna é INVISÍVEL: o cartão do
	// deus mostra os poderes como texto, e um poder que falte no acervo deixa de
	// virar elo sem ninguém ver. São os 72 da tabela da p127, um por poder, mesmo
	// os que vários deuses concedem.
	if sources["divino"] != 72 {
		t.Errorf("%d poderes divinos no acervo — eram 72 quando isto foi escrito", sources["divino"])
	}
}

// ── a cena pelo fio ──────────────────────────────────────────────────────────

// `?busca=` é endereço, e um link colado no chat da mesa tem de abrir já
// filtrado.
func TestTheSearchInTheUrlHoldsOnAColdLoad(t *testing.T) {
	body := pedeNaCena(t, "/mestre/condicoes?busca=fogo").Body.String()

	// A prova de que a página abriu FILTRADA é o que ela MOSTRA, e não uma
	// contagem colhida do `loadCollection` — a mesma função que a desenhou. Um
	// erro na busca sairia dos DOIS lados e o guarda ficaria verde.
	if !strings.Contains(body, "Bola de Fogo") {
		t.Error("buscar fogo na cena das condições não trouxe a magia — a busca não varreu os oito")
	}
	// O CONTROLE pelo outro lado: uma condição que NÃO casa com o termo não
	// pode estar na página. Sem ele, "achou a magia" também passaria numa cena
	// que ignorou o filtro e desenhou tudo.
	if strings.Contains(body, "Abalado") {
		t.Error("a página trouxe uma condição que não casa com o termo: ela não abriu filtrada")
	}
}

// A ABA vem do CAMINHO, e `?aba=` não a move.
//
// Isto não é preferência de endereço: é a armadilha que deixou um caso de e2e
// pedindo `/mestre/condicoes?aba=poderes` e medindo o catálogo mais magro do
// livro (ALE-332). A consulta não tem leitor desde que cada catálogo virou uma
// cena, e o silêncio é o defeito — quem escreve o endereço recebe 200 e a
// página errada.
//
// Preso AQUI e não num navegador: é regra de handler, e a camada mais barata que
// a segura é esta.
func TestTheTabComesFromThePathAndTheQueryDoesNotMoveIt(t *testing.T) {
	body := pedeNaCena(t, "/mestre/condicoes?aba=poderes").Body.String()
	if got := currentMasterTab(body); got != "condicoes" {
		t.Errorf("`?aba=poderes` levou a cena das condições para a aba %q: a consulta voltou a ter leitor", got)
	}

	// O CONTROLE, senão "não virou Poderes" também seria verdade numa cena que
	// não sabe desenhar Poderes em endereço nenhum.
	requested := pedeNaCena(t, "/mestre/poderes").Body.String()
	if got := currentMasterTab(requested); got != "poderes" {
		t.Errorf("/mestre/poderes abriu na aba %q — o caminho é o único canal da aba", got)
	}
}

// currentMasterTab é a parada que o menu da moldura marca como a da página. A aba
// se lê por ela, e não pelo nome da tela: o nome mora na barra, que é da casca, e
// o dublê não desenha a casca.
func currentMasterTab(body string) string {
	match := currentMasterTabMark.FindStringSubmatch(body)
	if match == nil {
		return ""
	}
	return match[1]
}

var currentMasterTabMark = regexp.MustCompile(`<a href="/mestre/([a-z]+)" class="ds-side-menu-link"[^>]*aria-current="page"`)

// AMOSTRAGEM e não enumeração: o teste percorre `collectionCatalogs`, então a aba que
// entrar amanhã já nasce medida.
//
// O CONTROLE é a segunda metade: sem livro configurado, a mesma cena não pode
// trazer link nenhum. Sem ele, "achei `#page=`" seria verdade sobre um endereço
// que a cena escreve de qualquer jeito.
func TestEveryCollectionTabOffersTheBook(t *testing.T) {
	for _, catalog := range collectionCatalogs {
		aba := catalog.Stop
		body := pedeNaCenaComLivro(t, "/mestre/"+aba.Slug).Body.String()
		if !strings.Contains(body, "/livro/ler?p=") {
			t.Errorf("a aba %q não oferece o livro em nenhuma entrada", aba.Label)
		}
		if !strings.Contains(body, "Abrir o livro na página") {
			t.Errorf("a aba %q tem o endereço mas não o título que diz o que ele faz", aba.Label)
		}
	}

	// E o CONTROLE pelo outro lado da porta: sem `LIVRO_PDF` não há link.
	without := pedeNaCena(t, "/mestre/condicoes").Body.String()
	if strings.Contains(without, "/livro/ler") {
		t.Error("sem LIVRO_PDF a cena linkou um livro que não é servido")
	}
	// E a página continua ESCRITA: o mestre com o livro de papel usa o número.
	if !strings.Contains(without, "p394") {
		t.Error("sem livro a página impressa sumiu do cartão — ela não depende do PDF")
	}
}

// O cartão mostra o que o catálogo sabe: o que se testa para resistir (Relâmpago, p203) e o
// pré-requisito do poder (Acuidade com Arma, p124).
func TestTheCatalogCardsSayWhatTheBookSays(t *testing.T) {
	spells := pedeNaCenaComLivro(t, "/mestre/magias").Body.String()
	if !strings.Contains(spells, "Resistência: Reflexos reduz à metade") {
		t.Error("o cartão da magia não diz o que se testa para resistir")
	}
	if !strings.Contains(spells, "Área: linha de 30m") {
		t.Error("o cartão da magia não diz a área")
	}
	powers := pedeNaCenaComLivro(t, "/mestre/poderes").Body.String()
	_, card, found := strings.Cut(powers, ">Acuidade com Arma<")
	if !found {
		t.Fatal("o cartão da Acuidade com Arma não apareceu")
	}
	card, _, _ = strings.Cut(card, "</article>")
	if !strings.Contains(card, "Pré-requisito: Des 1") {
		t.Errorf("o cartão do poder não diz o pré-requisito: %s", card)
	}
}
