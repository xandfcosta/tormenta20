package reader

import (
	"net/http/httptest"
	"testing"

	"t20engine/serve/web/bookui"
)

// As duas REGRAS do leitor, presas onde elas moram.
//
// O endereço dele é COMPARTILHÁVEL — o mestre manda "olha na p289" no chat da
// mesa —, então ele se digita à mão e chega torto. As duas decisões abaixo são
// sobre o que fazer com o torto, e nenhuma delas precisa de servidor: elas são
// função de uma requisição para um view.
//
// A bancada equivalente do hospedeiro (`TestTheReaderPageRefusesGarbage`) mede a
// mesma coisa pelo HTML servido, e as duas convivem porque medem coisas
// diferentes: aquela prende que a rota está montada e desenha; esta prende o
// VALOR, e por isso pode cobrar os casos de borda um por um sem subir um banco.

// Nunca 404 e nunca erro: derrubar a cena por um número torto na URL trocaria um
// incômodo pequeno por uma tela quebrada, e a primeira página é uma resposta
// honesta a "não entendi qual você quis".
func TestGarbageInThePageFallsBackToTheFirst(t *testing.T) {
	book := bookui.BookAddress{Base: "/livro?v=abc", Opening: 6}
	for _, target := range []string{
		"/livro/ler?p=abacaxi",
		"/livro/ler?p=-3",
		"/livro/ler?p=0",
		"/livro/ler?p=",
		"/livro/ler",
	} {
		v := readerFromRequest(httptest.NewRequest("GET", target, nil), book)
		if v.Page != 1 {
			t.Errorf("%s abriu na página %d, e o torto tem de cair na primeira", target, v.Page)
		}
	}
	// O CONTROLE: um número BOM passa. Sem ele, um `readerFromRequest` que
	// devolvesse 1 sempre passaria em todos os casos acima.
	v := readerFromRequest(httptest.NewRequest("GET", "/livro/ler?p=289", nil), book)
	if v.Page != 289 {
		t.Fatalf("a página válida virou %d — o guarda acima passaria sobre um leitor travado na 1", v.Page)
	}
}

// O VOLTAR LEVA À TELA DE ONDE A PESSOA VEIO, e a mais nenhum lugar. O navegador manda o `Referer` sempre
// absoluto: um caminho solto aqui seria um caso que não acontece.
//
// Vão ao Hub: o endereço de outro site, que poria um terceiro na nossa barra; o link colado, que não diz de onde
// veio; e os dois que devolveriam a pessoa ao próprio leitor, que são ele mesmo e a porta de entrar, por onde
// passa quem abriu o link sem sessão.
func TestTheBackLinkLeadsToTheScreenThePersonCameFrom(t *testing.T) {
	book := bookui.BookAddress{Base: "/livro?v=abc", Opening: 6}
	for referer, want := range map[string]string{
		"http://mesa.local:3001/mestre/bestiario?criatura=lobo": "/mestre/bestiario?criatura=lobo",
		"http://mesa.local:3001/personagens/8":                  "/personagens/8",
		"":                                                      "/",
		"https://exemplo.invalido/pagina":                       "/",
		"http://mesa.local:4000/outro-programa-da-mesma-maquina":     "/",
		"http://mesa.local:3001//outro.site":                         "/",
		"http://mesa.local:3001/livro/ler?p=10":                      "/",
		"http://mesa.local:3001/entrar?redirect=%2Flivro%2Fler%3Fp1": "/",
	} {
		req := httptest.NewRequest("GET", "http://mesa.local:3001/livro/ler?p=10", nil)
		if referer != "" {
			req.Header.Set("Referer", referer)
		}
		if v := readerFromRequest(req, book); v.Back != want {
			t.Errorf("quem veio de %q volta para %q, queria %q", referer, v.Back, want)
		}
	}
}
