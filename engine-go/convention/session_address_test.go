package convention

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"
	"testing"
)

// O ENDEREÇO RESOLVIDO DA SESSÃO TEM UM DONO SÓ: o `routes.Session`.
//
// Nada quebra quando uma segunda grafia diverge. Ela compila, passa na revisão de diff e funciona — até o dia em que o
// prefixo muda e sobra uma que aponta para um endereço que responde 404, e devolve uma tela que não mudou.
//
// # O que passa
//
//   - o `routes.go` do pacote `routes`, que é onde a regra MORA;
//   - a REGISTRAÇÃO da rota, que é o padrão do chi com os parâmetros nomeados
//     (`{campaignId}`, `{sessionId}`) — ela não é um gesto postando, é a
//     declaração de quem atende.
//
// Nos `.go` ele lê só os literais de string, e o comentário que explica a regra sai de graça. O `.templ` não tem AST
// aqui, então é varrido por texto, com o comentário tirado antes.
func TestNoHandwrittenSessionAddress(t *testing.T) {
	t.Parallel()
	flags := func(where, literal string) {
		t.Errorf("%s escreve o endereço da sessão à mão: %s\n"+
			"Use o `routes.Session(campanha, sessao)` e pendure o verbo nele —\n"+
			"numa cena da Mesa, o `v.SessionBase()` já o resolve.\n"+
			"Uma segunda grafia do mesmo endereço é a que sobra apontando para\n"+
			"o lugar errado no dia em que o prefixo mudar.", where, literal)
	}
	for _, source := range productionGo(t) {
		if source.path == "serve/web/routes/routes.go" {
			continue
		}
		ast.Inspect(source.file, func(n ast.Node) bool {
			literal, ok := n.(*ast.BasicLit)
			if ok && literal.Kind == token.STRING && isResolvedSessionAddress(literal.Value) {
				flags(source.at(literal), literal.Value)
			}
			return true
		})
	}
	for _, source := range writtenTexts(t, "*.templ") {
		for number, row := range withoutComments(source.text) {
			if isResolvedSessionAddress(row) {
				flags(fmt.Sprintf("%s:%d", source.path, number+1), strings.TrimSpace(row))
			}
		}
	}
}

// isResolvedSessionAddress separa o endereço RESOLVIDO do padrão de REGISTRO.
//
// O nome sai em inglês porque é identificador, e a prosa em português porque é
// comentário — a linha passa entre o que o compilador consome e o que uma pessoa
// lê.
//
// O que distingue os dois é o parâmetro nomeado: `/campanhas/{campaignId}/sessoes/{sessionId}`
// é o chi declarando quem atende, e `/campanhas/1/sessoes/4` é alguém mandando
// o navegador para lá.
func isResolvedSessionAddress(literal string) bool {
	if !strings.Contains(literal, "/sessoes") {
		return false
	}
	return !strings.Contains(literal, "{campaignId}") && !strings.Contains(literal, "{sessionId}")
}
