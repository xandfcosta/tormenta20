package reader

import (
	"net/http"
	"net/url"
	"strconv"

	"t20engine/serve/web/bookui"
	"t20engine/serve/web/routes"
	"t20engine/serve/web/ui"
)

// O LEITOR: a cena que abre o PDF do livro na página do verbete e o DESTACA.
//
// Servir o ARQUIVO é do hospedeiro — ler `LIVRO_PDF` no boot, cunhar o dígito
// de cache, responder com faixas. A divisão é por dependência: aquilo toca
// `os.Stat` e o disco do dono da mesa; esta cena desenha uma página e não sabe
// onde o arquivo está, só o endereço dele.
//
// **Não é o visualizador do navegador**, que continua a um clique de distância.
// A distinção importa e está no GLOSSARY: o leitor mostra uma página por vez
// com o termo marcado, o visualizador tem busca, miniaturas e impressão. Ele
// existe por medição — o Chrome ignora `#search=` e transfere o arquivo inteiro
// (85 MiB) para abrir uma página; o leitor destaca e custou 1 MiB.

// readerView é o que a cena precisa saber: onde está o PDF, em que página abrir,
// o que destacar e para onde voltar.
type readerView struct {
	PDF     string
	Page    int
	Opening int
	// Worker é o endereço VERSIONADO do worker do pdf.js, e ele vem no view em
	// vez de a cena chamá-lo direto: os estáticos são `go:embed` do hospedeiro, e
	// um componente `templ` não alcança a porta. É a mesma decisão do
	// `ui.Page.Asset` — a casca RECEBE o que ela não pode conhecer.
	Worker string
	Term   string
	Back   string
	// InDialog diz que esta cena está dentro do `<iframe>` do diálogo que a
	// casca desenha, e não numa aba própria. A diferença na tela é o link de
	// VOLTAR: dentro do diálogo ele levaria o iframe para a cena anterior, com a
	// mesa aparecendo miniaturizada dentro de uma caixa — quem fecha é o X do
	// diálogo, que é do lado de fora.
	InDialog bool
}

// title é o que a barra diz: o nome do que se abriu, ou que aquilo é o livro.
func (v readerView) title() string {
	if v.Term != "" {
		return v.Term
	}
	return "O livro"
}

// readerFromRequest lê a URL e recusa o que não faz sentido.
//
// A página vem da URL porque este endereço é COMPARTILHÁVEL: o mestre manda
// "olha na p289" no chat da mesa, e o link tem de abrir lá. Página fora do livro
// cai na primeira em vez de derrubar a cena — endereço se digita à mão.
func readerFromRequest(r *http.Request, book bookui.BookAddress) readerView {
	page, err := strconv.Atoi(r.URL.Query().Get("p"))
	if err != nil || page <= 0 {
		page = 1
	}
	return readerView{
		PDF:  book.Base,
		Page: page,
		// `Opening` é nome NOVO e `Abertura` é o nome CHAMADO: a costura PT/EN
		// aparece nesta linha de propósito, e o GLOSSARY diz por quê.
		Opening:  book.Opening,
		Term:     r.URL.Query().Get("t"),
		Back:     backFrom(r),
		InDialog: r.URL.Query().Get("dialogo") != "",
	}
}

// backFrom é a tela deste app de onde a pessoa veio, ou o Hub quando não há uma para onde voltar.
//
// O `Referer` chega sempre com o endereço completo, então o que diz que ele é nosso é o host do pedido. O leitor
// e a porta ficam de fora porque os dois devolveriam a pessoa ao próprio leitor: quem abre um link colado sem
// sessão passa pela porta antes de chegar aqui.
func backFrom(r *http.Request) string {
	from, err := url.Parse(r.Referer())
	if err != nil || from.Host != r.Host || from.Path == routes.Reader || from.Path == routes.SignIn {
		return "/"
	}
	return routes.LocalPath(from.RequestURI())
}

func (s Scene) handleReader(w http.ResponseWriter, r *http.Request) {
	book := s.deps.BookAddress()
	// "Há livro configurado?" é respondida pelo próprio ENDEREÇO estar vazio, e
	// não por um método a mais na porta: sem `LIVRO_PDF` o hospedeiro não monta
	// endereço nenhum. Uma pergunta que o valor já responde não precisa de
	// assinatura.
	if book.Base == "" {
		http.NotFound(w, r)
		return
	}
	v := readerFromRequest(r, book)
	v.Worker = s.deps.Asset("pdf.worker.js")
	title := "Livro · Tormenta 20"
	if v.Term != "" {
		title = v.Term + " · Livro · Tormenta 20"
	}
	s.deps.WritePage(w, r, http.StatusOK, ui.Page{
		Title: title,
		Shape: ui.ShellBare,
		Back:  v.Back,
		// O módulo do leitor só entra AQUI: são 540 KB de pdf.js, e mandá-los em
		// toda cena seria pôr um visualizador de PDF no caminho de quem abriu a
		// ficha de um personagem.
		Scripts: []string{s.deps.Asset("reader.js")},
	}, readerScene(v))
}
