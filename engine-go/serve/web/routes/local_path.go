package routes

import "strings"

// LocalPath devolve o caminho pedido quando ele é DESTE app, e "/" quando não é.
//
// O texto é do cliente (`?redirect=`, `voltar`), e redirecionar para ele sem conferir faz o nosso endereço levar
// a pessoa para uma página que imita esta. O que se confere é como o NAVEGADOR lê, e não como o texto parece:
// ele descarta TAB e quebra de linha e lê `\` como `/`, então `/\outro.site` é outro site.
//
// A barra invertida é recusada no caminho inteiro, e não só no começo: o `http.Redirect` limpa o caminho antes
// de escrevê-lo, e `/./\outro.site` sairia como `/\outro.site`. Na busca (`?busca=a\b`) ela não muda de site.
//
//	LocalPath("/campanhas/7")  // "/campanhas/7"
//	LocalPath("//outro.site")  // "/"
func LocalPath(raw string) string {
	path, _, _ := strings.Cut(raw, "?")
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") ||
		strings.Contains(path, `\`) || strings.ContainsAny(raw, "\t\r\n") {
		return "/"
	}
	return raw
}
