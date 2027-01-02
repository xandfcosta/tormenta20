package api

import (
	"net/http"
	"strings"
	"testing"
)

// Os guardas do IMPROVISO (ALE-261).
//
// O dado em si é do `engine` e tem teste lá. O que se prende aqui é a tradução
// da linha do livro para a tela — que é onde um campo trocado passa por dado
// plausível.

// Rolar remenda a cena e EMPILHA: o histórico é o que separa a tabela de um botão que só mostra o último.
func TestRollingReturnsAPatchAndStacks(t *testing.T) {
	s := newTestServer(t)
	eu := seedUser(t, s, "mestre@t20.local")

	rec := pedeNoMestre(t, s, eu, "POST", "/mestre/improviso/ruina",
		`{"table_rolls":{"ruin":[{"r":2,"t":"Vazia"}]}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("Content-Type %q — a rolagem navegou em vez de remendar", ct)
	}
	// A anterior DESCE para a lista das antigas, e a nova toma o lugar dela no resultado grande. Procurá-la na cena
	// inteira não bastaria: sem rolagem nova, ela continuaria escrita, no lugar da última.
	older := sliceBetween(t, rec.Body.String(), `class="ds-improv-older"`, "</ul>")
	if strings.Count(older, "<li>") != 1 || !strings.Contains(older, "Vazia") {
		t.Errorf("a rolagem anterior não desceu para o histórico: %s", older)
	}
}

// TestAnInventedTableIsRefused: a rota é montada a partir da própria lista,
// então nome errado só chega por URL digitada à mão — e devolver a cena intacta
// faria parecer que o botão não funciona.
func TestAnInventedTableIsRefused(t *testing.T) {
	s := newTestServer(t)
	eu := seedUser(t, s, "mestre@t20.local")

	rec := pedeNoMestre(t, s, eu, "POST", "/mestre/improviso/tarot", `{}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d, quero 400", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "tarot") {
		t.Error("a recusa não diz qual tabela foi recusada")
	}
}

func TestClearingResetsOnlyThatTable(t *testing.T) {
	s := newTestServer(t)
	eu := seedUser(t, s, "mestre@t20.local")

	signals := `{"table_rolls":{"ruin":[{"r":4,"t":"Vazia"}],"chase":[{"r":9,"t":"Obstáculo"}],"ideas":[{"r":7,"t":"Cripta"}]},` +
		`"reward_rolls":[{"r":2,"t":"Favor"}],"search_successes":2}`
	rec := pedeNoMestre(t, s, eu, "POST", "/mestre/improviso/ruina/limpar", signals)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, "Vazia") {
		t.Error("a ruína não foi limpa")
	}
	for _, survivor := range []string{"Obstáculo", "Favor", "Cripta"} {
		if !strings.Contains(body, survivor) {
			t.Errorf("limpar a ruína levou junto %q — as tabelas são independentes", survivor)
		}
	}
}

// TestClearingAnInventedTableIsRefused, como a rolagem.
func TestClearingAnInventedTableIsRefused(t *testing.T) {
	s := newTestServer(t)
	eu := seedUser(t, s, "mestre@t20.local")
	rec := pedeNoMestre(t, s, eu, "POST", "/mestre/improviso/tarot/limpar", `{}`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status %d, quero 400", rec.Code)
	}
}

// A página de cada tabela leva ao livro: o número do dado só vale se dá para conferir.
// As páginas estão escritas à mão porque foram conferidas contra o PDF (ver o cabeçalho
// de `improv.templ`), e a 6-7 é a armadilha: o corpo dela começa na p279, e não na p278.
func TestEveryImprovTableLinksItsPageInTheBook(t *testing.T) {
	s := serverWithBook(t, newTestServer(t), "%PDF-1.6")
	eu := seedUser(t, s, "mestre@t20.local")
	body := pedeNoMestre(t, s, eu, "GET", "/mestre/improviso", "").Body.String()

	for _, page := range []string{"259", "263", "265", "269", "270", "274", "279", "347"} {
		if !strings.Contains(body, "/livro/ler?p="+page) {
			t.Errorf("nenhuma tabela leva à p%s do livro", page)
		}
	}
	if !strings.Contains(body, "Tabela 6-5 · ") {
		t.Error("a citação da tabela sumiu de perto da página")
	}
}

// Sem livro servido a página continua escrita: o mestre com o livro de papel na mesa
// usa exatamente isso.
func TestWithoutTheBookTheImprovPageStaysWritten(t *testing.T) {
	s := newTestServer(t)
	eu := seedUser(t, s, "mestre@t20.local")
	body := pedeNoMestre(t, s, eu, "GET", "/mestre/improviso", "").Body.String()

	if strings.Contains(body, "/livro/ler?p=274") {
		t.Error("sem livro não há para onde o link levar")
	}
	if !strings.Contains(body, "<span>p274</span>") {
		t.Error("sem livro a página sumiu da tabela")
	}
}

// O mestre diz os sucessos, e a resposta traz só o lado que eles renderam.
func TestTheSearchConsequenceAnswersTheSuccesses(t *testing.T) {
	s := newTestServer(t)
	eu := seedUser(t, s, "mestre@t20.local")

	three := pedeNoMestre(t, s, eu, "POST", "/mestre/improviso/recompensa/3", `{}`).Body.String()
	if !strings.Contains(three, "Segunda recompensa") || strings.Contains(three, ">Castigo<") {
		t.Error("três sucessos não renderam duas recompensas e nenhum castigo")
	}
	if none := pedeNoMestre(t, s, eu, "POST", "/mestre/improviso/recompensa/0", `{}`).Body.String(); !strings.Contains(none, ">Castigo<") {
		t.Error("nenhum sucesso não rendeu castigo")
	}
	for _, outside := range []string{"4", "-1", "dois"} {
		if got := pedeNoMestre(t, s, eu, "POST", "/mestre/improviso/recompensa/"+outside, `{}`); got.Code != http.StatusBadRequest || !strings.Contains(got.Body.String(), outside) {
			t.Errorf("%s sucessos: status %d e %q, quero 400 dizendo o valor", outside, got.Code, got.Body.String())
		}
	}
}

// A viagem vai nos sinais, como as salas, e não apaga o que já se rolou.
func TestTheTripIsAnsweredWithoutLosingTheRolls(t *testing.T) {
	s := newTestServer(t)
	eu := seedUser(t, s, "mestre@t20.local")
	body := pedeNoMestre(t, s, eu, "POST", "/mestre/improviso/ideias",
		`{"table_rolls":{"ruin":[{"r":4,"t":"Vazia"}]},"travel_speed":6,"travel_distance":36}`).Body.String()
	for _, want := range []string{"1 dia e 4 h", "3 km por hora, 24 km por dia", "Vazia"} {
		if !strings.Contains(body, want) {
			t.Errorf("a resposta não diz %q", want)
		}
	}
}

// Os três interruptores da viagem chegam pelos sinais, mudam a conta e voltam ligados: a resposta redesenha o cartão.
func TestTheTravelSwitchesChangeTheTripAndStayOn(t *testing.T) {
	s := newTestServer(t)
	eu := seedUser(t, s, "mestre@t20.local")
	body := pedeNoMestre(t, s, eu, "POST", "/mestre/improviso/ideias",
		`{"travel_speed":9,"travel_distance":60,"travel_difficult_terrain":true,"travel_bad_weather":true,"travel_forced_march":true}`).Body.String()
	for _, want := range []string{"3 dias e 2 h 40 min", "2,25 km por hora, 18 km por dia", "CD 22 na 8ª",
		"travel_difficult_terrain&#34;:true", "travel_bad_weather&#34;:true", "travel_forced_march&#34;:true"} {
		if !strings.Contains(body, want) {
			t.Errorf("a resposta não diz %q", want)
		}
	}
}

// O clima escolhido chega pelo sinal, e a resposta traz os efeitos dele sem apagar o que já se rolou.
func TestTheChosenWeatherSaysItsEffectsAndStaysChosen(t *testing.T) {
	s := newTestServer(t)
	eu := seedUser(t, s, "mestre@t20.local")
	ask := func(weather string) string {
		return pedeNoMestre(t, s, eu, "POST", "/mestre/improviso/ideias",
			`{"table_rolls":{"ruin":[{"r":4,"t":"Vazia"}]},"weather":"`+weather+`"}`).Body.String()
	}
	for weather, wants := range map[string][]string{
		"tempestade": {"<dd>−10</dd>", "<dd>−5</dd>", "8d10 de eletricidade", "Vazia"},
		"tornado":    {"<dd>Impossível</dd>", "CD 25"},
		"":           {"Escolha o clima da cena."},
		"nublado":    {"Escolha o clima da cena."},
	} {
		body := ask(weather)
		for _, want := range wants {
			if !strings.Contains(body, want) {
				t.Errorf("com o clima %q a resposta não diz %q", weather, want)
			}
		}
	}
	if body := ask("tornado"); strings.Contains(body, "<dt>Percepção</dt>") {
		t.Error("o tornado não mexe na Percepção, e o cartão mostra a linha dela")
	}
}

// O mestre diz quantos testes de calor e frio já foram feitos, e o cartão responde a CD do próximo (p267): 15, e +1 por
// teste anterior. Um número que ninguém quis digitar volta ao começo.
func TestTheHeatAndColdCardSaysTheNextDC(t *testing.T) {
	s := newTestServer(t)
	eu := seedUser(t, s, "mestre@t20.local")
	for tests, want := range map[string]string{"0": "CD 15", "3": "CD 18", "-4": "CD 15", "5000": "CD 15"} {
		body := pedeNoMestre(t, s, eu, "POST", "/mestre/improviso/ideias", `{"temperature_tests":`+tests+`}`).Body.String()
		if !strings.Contains(body, "<b>"+want+"</b>") {
			t.Errorf("com %s testes feitos, a resposta não diz %q", tests, want)
		}
	}
}
