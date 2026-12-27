package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"t20engine/domain/sheet"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/serve/web/sheetui"

	"github.com/go-chi/chi/v5"
	"golang.org/x/net/html"
)

func guerreiro(t *testing.T) (sceneFixture, int64) {
	t.Helper()
	f := newSceneFixture(t)
	id := seedCharacterAtLevel(t, f.s, f.player, "Guerreiro", "Guerreiro", 3, 0, 0)
	seedMember(t, f.s, f.campaignID, id)
	return f, id
}

// saved lê o blob da coluna, que é a única fonte da verdade do painel.
func saved(t *testing.T, f sceneFixture, id int64) map[string]bool {
	t.Helper()
	row, err := f.s.fixtureWrites().GetCharacter(context.Background(), id)
	if err != nil {
		t.Fatalf("ler o personagem: %v", err)
	}
	return sheet.ToStringSet(sheet.UnmarshalStrings(row.Proficiencies))
}

// saveHand põe um estado que só um ajuste manual produziria.
func saveHand(t *testing.T, f sceneFixture, id int64, blob string) {
	t.Helper()
	err := f.s.fixtureWrites().SetProficiencies(context.Background(), sqlcgen.SetProficienciesParams{
		Proficiencies: blob, UpdatedAt: dbvalue.NowISO(), ID: id,
	})
	if err != nil {
		t.Fatalf("gravar %q: %v", blob, err)
	}
	restartStartedTimelineOf(t, f.s, id)
}

// A TABELA DO LIVRO CHEGA NA TELA, e a linha diz DE ONDE vem.
//
// O guerreiro do livro (p64) sabe usar armas marciais, armaduras pesadas e
// escudos — e não sabe usar armas exóticas, que nenhuma classe concede. A tela
// tem de dizer as duas coisas: o que a classe deu, travado e com o nome da
// classe, e o que ela não deu, com o interruptor que o alterna.
//
// A ficha só trava — e só diz a origem — da linha que ela TEM: o blob abaixo é
// o padrão do guerreiro escrito à mão, COM e SEM as exóticas. Tê-las sem origem
// nenhuma é o caso que discrimina: uma linha travada "porque está marcada"
// travaria as exóticas também.
func TestTheProficienciesPanelSaysWhatTheClassGrants(t *testing.T) {
	const ofTheClass = `"armas-simples","armas-marciais","armaduras-leves","armaduras-pesadas","escudos"`
	for name, blob := range map[string]string{
		"com as exóticas marcadas à mão": `[` + ofTheClass + `,"armas-exoticas"]`,
		"só com o que a classe dá":       `[` + ofTheClass + `]`,
	} {
		t.Run(name, func(t *testing.T) {
			f, id := guerreiro(t)
			saveHand(t, f, id, blob)

			screen := parallelSheet(t, f, id, "proficiencies")
			doc, err := html.Parse(strings.NewReader(screen))
			if err != nil {
				t.Fatalf("ler a ficha: %v", err)
			}
			panel := findNode(doc, "aria-label", "Proficiências")
			if panel == nil {
				t.Fatal("a ficha não desenhou a aba Proficiências")
			}
			for _, want := range []string{"Armas", "Armaduras & Escudos", "Restaurar padrão"} {
				if !strings.Contains(textOf(panel), want) {
					t.Errorf("a aba não mostra %q", want)
				}
			}

			// A TRAVA com o nome da classe é o que separa o que tem origem do que foi
			// marcado na mão; sem ela, a falta do interruptor pareceria defeito.
			for _, label := range []string{"Armas marciais", "Armaduras pesadas", "Escudos"} {
				row := proficiencyRow(t, screen, label)
				if !strings.Contains(row, `class="ds-locked"`) || !strings.Contains(row, "vem de Guerreiro") {
					t.Errorf("a linha %q não diz que vem do Guerreiro:\n%s", label, row)
				}
				if strings.Contains(row, `role="switch"`) {
					t.Errorf("a linha %q vem da classe e tem interruptor:\n%s", label, row)
				}
			}
			row := proficiencyRow(t, screen, "Armas exóticas")
			if strings.Contains(row, "vem de") {
				t.Errorf("as exóticas, que nenhuma classe concede, saíram com origem:\n%s", row)
			}
			if !strings.Contains(row, `role="switch"`) || !strings.Contains(row, "/proficiencias/alterna/armas-exoticas") {
				t.Errorf("as exóticas não têm o interruptor que as alterna:\n%s", row)
			}
		})
	}
}

// proficiencyRow recorta a linha de UMA categoria do painel, do título até o
// fim da linha. Falha nomeando a categoria: um rótulo que mudou não pode virar
// "a linha não tem a trava".
func proficiencyRow(t *testing.T, screen, label string) string {
	t.Helper()
	start := strings.Index(screen, `<span class="ds-row-title">`+label+`</span>`)
	if start < 0 {
		t.Fatalf("a categoria %q não está no painel de Proficiências", label)
	}
	row, _, _ := strings.Cut(screen[start:], "</div>")
	return row
}

// ARMADURA PESADA CONCEDE A LEVE — e isso o LIVRO NÃO DIZ.
//
// A p148 define as duas categorias e a penalidade por não proficiência, e não há
// linha dizendo que uma implica a outra: é decisão de produto, e é a que NÃO
// machuca. Sem ela, "restaurar o padrão de classe" tiraria a armadura leve de um
// guerreiro e o motor aplicaria a penalidade da p148 a quem é treinado em algo
// mais pesado.
//
// Este caso existe para a decisão ser REVISTA de propósito e não redescoberta
// como defeito: quem decidir seguir o livro à risca quebra aqui.
func TestHeavyArmorGrantsTheLightOne(t *testing.T) {
	f, id := guerreiro(t)

	rec := f.requests(t, f.player, http.MethodPost,
		fmt.Sprintf("/personagens/%d/proficiencias/padrao", id), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("restaurar deu %d: %s", rec.Code, rec.Body.String())
	}

	found := saved(t, f, id)
	if !found["armaduras-leves"] {
		t.Error("o guerreiro ficou sem armadura leve: o motor vai penalizá-lo por vestir couro")
	}
	if !found["armaduras-pesadas"] {
		t.Error("o guerreiro ficou sem armadura pesada, que a p64 concede")
	}
}

// RESTAURAR DESCARTA O AJUSTE MANUAL — e é o predicado que importa.
//
// O caso prende as DUAS direções, e é isso que o faz discriminar: uma
// proficiência acrescentada na mão SAI, e uma concedida pela classe que está
// AUSENTE — de antes de a origem travar o desmarcar (ALE-510), ou de uma classe
// que chegou depois — VOLTA. Um caso só numa direção passaria por igual se o
// restaurar fizesse união em vez de substituição.
func TestRestoringTheDefaultDiscardsTheManualAdjustment(t *testing.T) {
	f, id := guerreiro(t)
	// Exóticas nenhuma classe concede; marciais o guerreiro concede e aqui está
	// AUSENTE — os dois lados do erro, num blob só.
	saveHand(t, f, id, `["armas-exoticas"]`)

	rec := f.requests(t, f.player, http.MethodPost,
		fmt.Sprintf("/personagens/%d/proficiencias/padrao", id), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("restaurar deu %d: %s", rec.Code, rec.Body.String())
	}

	found := saved(t, f, id)
	if found["armas-exoticas"] {
		t.Error("o acréscimo manual sobreviveu ao restaurar: ele fez união, não substituição")
	}
	if !found["armas-marciais"] {
		t.Error("a proficiência da classe não voltou: o restaurar não restaurou nada")
	}
}

// ALTERNAR INVERTE O QUE ESTÁ GUARDADO, nos dois sentidos.
//
// O comando manda a CATEGORIA e não o estado desejado, e é o servidor que decide
// o novo valor: mandar "ligada" perderia para o clique repetido e para a mesma
// ficha aberta em dois aparelhos. A categoria é uma que nenhuma origem concede
// ao guerreiro: a que tem origem não se desmarca na mão (ALE-510).
func TestTogglingTurnsTheProficiencyOnAndOff(t *testing.T) {
	f, id := guerreiro(t)
	saveHand(t, f, id, `["armas-exoticas"]`)
	route := fmt.Sprintf("/personagens/%d/proficiencias/alterna/armas-exoticas", id)

	if rec := f.requests(t, f.player, http.MethodPost, route, ""); rec.Code != http.StatusOK {
		t.Fatalf("alternar deu %d: %s", rec.Code, rec.Body.String())
	}
	if saved(t, f, id)["armas-exoticas"] {
		t.Fatal("o primeiro toque não DESLIGOU a proficiência")
	}

	if rec := f.requests(t, f.player, http.MethodPost, route, ""); rec.Code != http.StatusOK {
		t.Fatalf("alternar de volta deu %d: %s", rec.Code, rec.Body.String())
	}
	if !saved(t, f, id)["armas-exoticas"] {
		t.Error("o segundo toque não LIGOU de volta: o comando não alterna, ele fixa")
	}
}

// CATEGORIA INVENTADA É RECUSADA, e o banco não se mexe.
//
// A rota tem a categoria no CAMINHO, então qualquer coisa chega até o handler.
// Recusar sem gravar é o que impede um endereço digitado de pôr lixo na coluna —
// e o lixo seria silencioso, porque o leitor do blob ignora o que não conhece.
func TestAProficiencyOutsideTheCatalogIsNotSaved(t *testing.T) {
	f, id := guerreiro(t)
	saveHand(t, f, id, `["armas-marciais"]`)

	rec := f.requests(t, f.player, http.MethodPost,
		fmt.Sprintf("/personagens/%d/proficiencias/alterna/armas-de-laser", id), "")

	// A MENSAGEM CARREGA O VALOR OFENSOR E O FORMATO ESPERADO: "proficiência
	// inválida" não ajudaria ninguém a descobrir o que digitar.
	refusal := sceneRefusal(rec.Body.String())
	if refusal == "" {
		t.Fatal("uma categoria inventada foi aceita sem uma palavra na tela")
	}
	if !strings.Contains(refusal, "armas-de-laser") || !strings.Contains(refusal, "armas-simples") {
		t.Errorf("a recusa não diz o valor recusado e as opções: %q", refusal)
	}
	if !saved(t, f, id)["armas-marciais"] {
		t.Error("a recusa mexeu no que já estava guardado")
	}
}

// VARREDURA: nenhuma escrita da ficha aceita quem não é dono.
//
// A trava mora no `sheetGesture` e já é presa uma vez. O que ESTE guarda prende
// é outra coisa: uma rota nova registrada FORA do gateway — ela funcionaria,
// passaria nos testes do painel dela, e deixaria a ficha de qualquer pessoa
// aberta para qualquer conta.
//
// Ele varre as rotas de verdade, do roteador de verdade, e **falha se encontrar
// um parâmetro que não sabe preencher** — é isso que força a varredura: a fatia
// que acrescentar `{item}` ou `{magia}` tem de vir aqui dizer com que valor se
// preenche, e nesse mesmo instante a rota nova passa a ser conferida.
func TestNoSheetWriteAcceptsAStranger(t *testing.T) {
	f, id := guerreiro(t)
	// Valores plausíveis por parâmetro. O 403 tem de vir ANTES de qualquer
	// validação de conteúdo, então o valor só precisa existir — mas um valor
	// impossível esconderia uma rota que valida primeiro e barra depois.
	values := map[string]string{
		"id":        fmt.Sprintf("%d", id),
		"qual":      "pv",
		"passo":     "1",
		"classe":    "Guerreiro",
		"categoria": "armas-marciais",
		// A PERÍCIA vai ESCAPADA, como o comando a escreve: "Atuação" no caminho
		// é `Atua%C3%A7%C3%A3o`, e um valor cru aqui mediria uma rota que o
		// cliente nunca chama.
		"nome":     url.PathEscape("Atuação"),
		"atributo": "charisma",
		// Os quatro da aba Efeitos.
		"cond":    "caido",
		"magia":   "armadura-arcana",
		"efeito":  "1",
		"posicao": "1",
		"quem":    "aliado",
		// Os de passar um parceiro.
		"aliado": "1", "emprestimo": "1",
		"flag": "estilo-de-duas-armas",
		// Os da Mochila.
		"item":     "1",
		"slot":     "vested",
		"catalogo": "adaga",
		"escola":   "evocacao",
		"melhoria": "melhoria-harmonizado-esoterico",
		// Os dos Poderes — a `flag` já entrou com os Efeitos.
		"poder":       "class.barbaro.brado-assustador",
		"parceiro":    "class.cavaleiro.caminho-montaria:cavalo",
		"chamada":     "deus.tenebra.zumbificar",
		"opcao":       "strength",
		"beneficio":   "origin-batedor-pericia-furtividade",
		"variante":    "suraggel-aggelus",
		"escolha":     "caminho",
		"deus":        "khalmyr",
		"tipo":        "cao-de-caca",
		"valor":       "bruxo",
		"ascendencia": "aggelus",
		"habilidade":  "lefou-deformidade",
		// Os da superfície Ações.
		"arma":    "0",
		"manobra": "derrubar",
	}

	// O ESTRANHO é alguém de fora da mesa: o mestre dela alcança a cópia do jogador (ALE-614).
	stranger := seedUser(t, f.s, "estranho@t.com")
	var visited int
	walk := func(method string, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if method != http.MethodPost || !strings.HasPrefix(route, "/personagens/{id}/") {
			return nil
		}
		path := route
		for _, chunk := range strings.Split(route, "/") {
			if !strings.HasPrefix(chunk, "{") {
				continue
			}
			name := strings.Trim(chunk, "{}")
			value, knows := values[name]
			if !knows {
				t.Errorf("a rota %s tem o parâmetro {%s} e este guarda não sabe preenchê-lo — "+
					"acrescente um valor plausível ao mapa `values`", route, name)
				return nil
			}
			path = strings.Replace(path, chunk, value, 1)
		}
		visited++
		rec := f.requests(t, stranger, http.MethodPost, path, "")
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s aceitou quem não é da mesa: %d — a rota não passa pelo `sheetUseCase`",
				route, rec.Code)
		}
		return nil
	}
	router, ok := f.s.WebRouter().(chi.Routes)
	if !ok {
		t.Fatal("o roteador do app deixou de ser um chi.Mux: esta varredura não alcança mais as rotas")
	}
	if err := chi.Walk(router, walk); err != nil {
		t.Fatalf("varrer as rotas: %v", err)
	}
	// CONTROLE: sem ele, um filtro que não casa com rota nenhuma passaria verde
	// afirmando que zero rotas estão seguras. O piso fica perto do que a ficha
	// registra, para acusar também o filtro que perdeu parte delas.
	const fewestRoutes = 80
	if visited < fewestRoutes {
		t.Fatalf("a varredura achou %d rotas de escrita da ficha, e existem pelo menos %d: "+
			"o filtro parou de casar com o roteador, ou as rotas saíram e o piso desce junto", visited, fewestRoutes)
	}
}

// sectionLabel é o NOME ACESSÍVEL que cada aba dá à sua seção, e ele nem
// sempre é o rótulo da aba — por isso é escrito à mão aqui, e não lido do
// `Tabs()`.
var sectionLabel = map[string]string{
	"proficiencies": "Proficiências",
	"combat":        "Combate",
	"expertises":    "Perícias",
	"conditionals":  "Efeitos",
	"spells":        "Magias",
	"bag":           "Mochila",
	"abilities":     "Poderes",
}

func TestEverySheetTabDrawsSomething(t *testing.T) {
	f, id := guerreiro(t)

	var visited int
	for _, aba := range sheetui.Tabs() {
		title, knows := sectionLabel[aba.Value]
		if !knows {
			t.Errorf("a aba %q não tem seção esperada neste guarda — acrescente a "+
				"linha ao mapa `sectionLabel`", aba.Value)
			continue
		}
		visited++
		screen := f.requests(t, f.player, http.MethodGet,
			fmt.Sprintf("/personagens/%d?tab=%s", id, aba.Value), "").Body.String()
		doc, err := html.Parse(strings.NewReader(screen))
		if err != nil {
			t.Fatalf("ler a aba %q: %v", aba.Value, err)
		}
		if panel := findNode(doc, "aria-label", title); panel == nil || panel.Data != "section" {
			t.Errorf("a aba %q não desenhou a seção %q", aba.Value, title)
		}
		// E ELA SE ANUNCIA: ler `aria-current` é ler HTML, e HTML o servidor
		// escreve — a camada mais barata que segura isto é esta, e aqui ela varre
		// as sete abas em vez de uma.
		//
		// A ficha tem DUAS navegações — as abas do desktop e a barra de baixo do
		// celular —, e cada uma acende a sua marca. O par CONTA + LUGAR vale
		// DENTRO das abas do desktop, que têm as sete: uma aba ativa a mais não
		// estoura nada na tela, ela só põe duas seções acesas ao mesmo tempo.
		tabs := navOf(t, screen, `<nav class="ds-tabs"`)
		if n := strings.Count(tabs, `aria-current="page"`); n != 1 {
			t.Errorf("a aba %q desenhou %d marcas de aba ativa nas abas, e a ficha tem UMA", aba.Value, n)
			continue
		}
		afterMark := tabs[strings.Index(tabs, `aria-current="page"`):]
		labeled, _, _ := strings.Cut(afterMark, "</a>")
		if !strings.Contains(labeled, aba.Label) {
			t.Errorf("com ?tab=%s a marca de aba ativa não caiu no link %q", aba.Value, aba.Label)
		}
		// A barra de baixo tem cinco lugares e o Mais: a marca cai no lugar da
		// aba ou no Mais, mas é UMA só.
		if n := strings.Count(navOf(t, screen, `<nav class="ds-bottom-nav"`), `aria-current="page"`); n != 1 {
			t.Errorf("com ?tab=%s a barra de baixo desenhou %d marcas de aba ativa, e tem UMA", aba.Value, n)
		}
	}
	// CONTROLE: sem ele, um `Tabs` que virasse vazio faria o laço não
	// rodar nenhuma vez e o guarda passar afirmando nada.
	if visited != 7 {
		t.Fatalf("%d abas visitadas, e a ficha tem sete: o guarda mediu outra coisa", visited)
	}
}

// navOf recorta uma navegação da ficha, da abertura até o `</nav>`.
func navOf(t *testing.T, screen, opening string) string {
	t.Helper()
	start := strings.Index(screen, opening)
	if start < 0 {
		t.Fatalf("a ficha não desenhou a navegação %s", opening)
	}
	nav, _, _ := strings.Cut(screen[start:], "</nav>")
	return nav
}

// VARREDURA: nenhum comando da ficha perde a aba aberta.
//
// Todo `@post` da ficha responde redesenhando a CENA INTEIRA, e o handler
// descobre em que seção redesenhar lendo `?tab=` da própria requisição. Um
// comando escrito sem o `?tab=` faz o `AskedTab` cair na primeira aba: o
// jogador mexe no PV com a Mochila aberta e a ficha pula para Perícias — parece
// que ela se fechou sozinha.
//
// Ele varre as SETE abas e falha nomeando o comando que saiu sem o `?tab=`.
// Cada painel novo ganha a cobertura de graça, porque o que ele lê é o HTML.
func TestNoSheetCommandLosesTheTab(t *testing.T) {
	f, id := guerreiro(t)
	// Multiclasse: é o que faz o diálogo do degrau existir, e os comandos DELE
	// são os mais fáceis de esquecer — moram noutro templ.
	seedClasse(t, f.s, id, "Arcanista", 2)

	// O APÓSTROFO SAI ESCAPADO: valor de atributo DINÂMICO passa pelo escape de
	// HTML do templ (`&#39;`), enquanto uma constante sai literal — a armadilha
	// está no `engine-go/docs/screens.md`. Procurar só a aspa crua acha ZERO comandos,
	// e quem denuncia isso é o CONTROLE lá embaixo.
	posted := regexp.MustCompile(`@post\((?:&#39;|')([^'&]+)(?:&#39;|')\)`)
	var seen int
	for _, aba := range sheetui.Tabs() {
		screen := f.requests(t, f.player, http.MethodGet,
			fmt.Sprintf("/personagens/%d?tab=%s", id, aba.Value), "").Body.String()
		for _, found := range posted.FindAllStringSubmatch(screen, -1) {
			seen++
			if !strings.HasSuffix(found[1], "?tab="+aba.Value) {
				t.Errorf("na aba %q o comando %q não carrega a aba: o clique joga o jogador para %q",
					aba.Value, found[1], sheetui.Tabs()[0].Value)
			}
		}
	}
	// CONTROLE: sem ele, um `@post` que deixasse de ser escrito assim — ou uma
	// expressão regular que parasse de casar — daria verde afirmando que zero
	// comandos estão certos. São 12 por aba no mínimo (8 passos de vital, 2 do
	// degrau, 2 do diálogo do multiclasse).
	if seen < 12*len(sheetui.Tabs()) {
		t.Fatalf("a varredura achou %d comandos nas sete abas, e são pelo menos %d: "+
			"a expressão parou de casar com o HTML", seen, 12*len(sheetui.Tabs()))
	}
}

// A RAÇA TAMBÉM CONCEDE (p28 Vanguardista: armas de fogo; ALE-493). Restaurar
// o padrão a traz de volta, e a linha diz que vem da raça.
//
// O blob começa SEM as armas de fogo: a linha que a ficha não tem é um
// interruptor, e só a que ela tem diz a origem — o controle é a linha antes do
// restaurar.
func TestTheRaceGrantedProficiencyIsPartOfTheDefault(t *testing.T) {
	f := newSceneFixture(t)
	id := seedCharacterAtLevel(t, f.s, f.player, "Kliren", "Inventor", 3, 0, 0)
	seedRaca(t, f.s, id, "kliren")
	saveHand(t, f, id, `["armas-simples"]`)
	route := fmt.Sprintf("/personagens/%d?tab=proficiencies", id)

	before := f.requests(t, f.player, http.MethodGet, route, "").Body.String()
	if row := proficiencyRow(t, before, "Armas de fogo"); !strings.Contains(row, `role="switch"`) {
		t.Fatalf("antes de restaurar as armas de fogo já estão travadas — o caso mediria o repouso:\n%s", row)
	}
	rec := f.requests(t, f.player, http.MethodPost,
		fmt.Sprintf("/personagens/%d/proficiencias/padrao", id), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("restaurar deu %d: %s", rec.Code, rec.Body.String())
	}
	if !saved(t, f, id)["armas-de-fogo"] {
		t.Error("restaurar o padrão deixou o kliren sem armas de fogo")
	}
	after := f.requests(t, f.player, http.MethodGet, route, "").Body.String()
	if row := proficiencyRow(t, after, "Armas de fogo"); !strings.Contains(row, "vem de Kliren") {
		t.Errorf("a linha de armas de fogo não diz que vem da raça kliren:\n%s", row)
	}
}
