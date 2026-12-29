package convention

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// NOME DE SINAL DO DATASTAR: `snake_case`, INGLÊS, UMA GRAFIA SÓ (ALE-301).
//
// O padrão inteiro e a razão de cada metade estão em `engine-go/docs/datastar.md`, seção
// "Os nomes de sinal e de id". O que este guarda cobra é a FORMA — `snake_case` —, porque é ela
// que o parser do navegador decide, e é ela que já produziu defeito.
//
// A metade do IDIOMA não tem guarda próprio e não deve ter: "está em inglês"
// não é mecanizável sem dicionário, e a lista de proibidos que tentaria isso
// subconta em silêncio — foi o que a fatia dos nomes de arquivo mediu, 96
// arquivos contados como 13. Quem cobra o idioma aqui é a CATRACA: um sinal só
// sai da linha de base quando alguém o renomeia, e renomeá-lo passa pela regra.
//
// # Por que `snake_case`, e não camelCase nem kebab
//
// Medido no navegador, não deduzido:
//
//   - **camelCase quebra.** Chave de atributo é minusculada pelo analisador de
//     HTML. `data-bind:buscaCriatura` chega como `data-bind:buscacriatura` e o
//     Datastar liga um sinal NOVO; o declarado fica intocado e o fio leva os
//     DOIS. Estava vivo no construtor de encontros, e funcionava só porque o
//     `encoding/json` do Go casa campo sem diferenciar caixa e a chave ligada
//     vinha por último — invertida a ordem, a busca deixa de filtrar em
//     silêncio.
//   - **kebab vira outra coisa.** O Datastar transforma `-[a-z]` em maiúscula
//     por padrão (o modificador `case`), então `data-bind:creature-search` liga
//     um sinal em camelCase, e a expressão teria de lê-lo nessa outra grafia.
//     São DUAS grafias para um conceito, que é exatamente a raiz do defeito
//     acima.
//   - **`_` atravessa intacto.** Não há caixa para perder e o `-` é o único
//     caractere que a transformação toca. Medido: `data-bind:creature_search`
//     chega ao parser como `data-bind:creature_search` e o fio leva uma chave
//     só.
const signalDebt = "testdata/signal_debt.txt"

var (
	signalInExpression = regexp.MustCompile(`(?:^|[^$])\$([a-zA-Z_][a-zA-Z0-9_]*)`)
	signalInBindKey    = regexp.MustCompile(`\bdata-(?:bind|indicator|ref|computed)[a-z-]*:([a-zA-Z0-9_-]+)`)
	signalIsSnakeCase  = regexp.MustCompile(`^_?[a-z][a-z0-9_]*$`)
)

func TestNoNewSignalBreaksTheNamingStandard(t *testing.T) {
	t.Parallel()
	debt := map[string]bool{}
	raw, err := os.ReadFile(signalDebt)
	if err != nil {
		t.Fatalf("ler a linha de base %s: %v", signalDebt, err)
	}
	for _, l := range strings.Split(string(raw), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			debt[l] = true
		}
	}

	found := map[string]string{}
	for _, source := range writtenTexts(t, "*.templ", "*.go", "*.ts", "*.tsx") {
		// O `dump.go` da semente carrega um hash bcrypt — `$2a$12$Ku…` —, que casa com qualquer sonda de `$nome`.
		if source.path == "engine-go/cmd/seed/dump.go" {
			continue
		}
		for _, line := range strings.Split(source.text, "\n") {
			trimmed := strings.TrimSpace(line)
			// COMENTÁRIO fica de fora: os treze comentários que ensinam a
			// armadilha citam a forma errada de propósito, e um guarda que os
			// proibisse tiraria do repositório a explicação que a impede.
			if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "*") {
				continue
			}
			for _, rx := range []*regexp.Regexp{signalInExpression, signalInBindKey} {
				for _, m := range rx.FindAllStringSubmatch(line, -1) {
					if _, seen := found[m[1]]; !seen {
						found[m[1]] = source.path
					}
				}
			}
		}
	}

	// O DENOMINADOR: "nenhum sinal fora do padrão" e "nenhum sinal lido" são a
	// mesma cor no terminal.
	if len(found) < 100 {
		t.Fatalf("a varredura achou só %d sinais: o padrão parou de casar", len(found))
	}

	// O QUE ESTE GUARDA PEGA, dito sem exagero: nome NOVO fora da forma, e nome
	// baselinado que sumiu. Ele NÃO cobra tradução — um `$search` é `snake_case`
	// válido e passaria se não estivesse na linha de base. Quem força a tradução
	// é a linha de base encolher: renomear um sinal o tira de `found`, e aí o
	// ramo `gone` abaixo cobra que ele saia do arquivo também.
	var fresh, gone []string
	for name, where := range found {
		if debt[name] {
			continue
		}
		if !signalIsSnakeCase.MatchString(name) {
			fresh = append(fresh, name+" — "+where)
		}
	}
	for name := range debt {
		if _, still := found[name]; !still {
			gone = append(gone, name)
		}
	}
	sort.Strings(fresh)
	sort.Strings(gone)

	if len(fresh) > 0 {
		t.Errorf("sinal fora do padrão de nome — %d:\n  %s\n"+
			"Nome de sinal é `snake_case`, em inglês, com UMA grafia em todos os canais "+
			"(engine-go/docs/datastar.md, \"Os nomes de sinal e de id\"). Caixa alta em chave de atributo é minusculada pelo parser e "+
			"liga um sinal NOVO — o gesto passa a \"não fazer nada\", sem erro em lugar nenhum. "+
			"A linha de base em %s registra a dívida ANTIGA e não aceita nome novo.",
			len(fresh), strings.Join(fresh, "\n  "), signalDebt)
	}
	if len(gone) > 0 {
		t.Errorf("a linha de base cita %d sinal(is) que não existem mais:\n  %s\n"+
			"Tire-os de %s: uma catraca que não encolhe deixa de ser catraca, e um arquivo que "+
			"descreve o que já não existe é defeito entregue igual a qualquer outro.",
			len(gone), strings.Join(gone, "\n  "), signalDebt)
	}
	t.Logf("sinais: %d achados, %d ainda na dívida", len(found), len(debt))
}

// TODO SINAL DECLARADO POR VALOR TEM QUEM O LEIA (ALE-301).
//
// O Datastar declara sinal por DOIS caminhos, e um renomeador que só conhece o
// primeiro produz o defeito desta família:
//
//	data-ref:nome        -> chave de atributo   (o `$nome` acompanha o renome)
//	data-ref="nome"      -> VALOR de atributo   (não acompanha nada)
//
// A varredura da fatia renomeou `$excluir` para `$delete_dialog` e deixou o
// `data-ref="excluir"` para trás em três diálogos — apagar campanha, apagar
// conta e redefinir senha. O `data-ref` passou a ligar um sinal que ninguém lê e
// a expressão passou a ler `undefined`: o diálogo simplesmente não abre. Nem o
// `go build`, nem o `go vet`, nem os 190 testes de Go viram nada; quem viu foi
// o Playwright, três casos vermelhos.
//
// Este guarda desce a garantia para o TEXTO, que é a camada mais barata que a
// segura: um sinal declarado por valor sem NENHUM leitor é uma ponta solta, e
// uma ponta solta nesta família nunca estoura — ela faz o gesto "não fazer
// nada".
//
// **LER É DE DOIS LADOS**, e a primeira versão deste guarda só conhecia um: ele
// acusou o `novapecanome`, que está CERTO — o cliente só o ESCREVE, pelo
// `data-bind`, e quem o lê é o servidor, por uma tag `json:"new_token_name"`. Um
// guarda que ignora o canal do servidor transforma o desenho normal desta cena
// em falha, e guarda que grita sobre o que está certo é desligado na segunda
// semana. Por isso "leitor" aqui é a expressão `$nome` OU a tag JSON.
var (
	signalDeclaredByValue = regexp.MustCompile(`\bdata-(?:ref|bind|indicator)="([a-zA-Z_][a-zA-Z0-9_]*)"`)
	signalReadByServer    = regexp.MustCompile(`json:"([a-zA-Z_][a-zA-Z0-9_]*)"`)
)

func TestEverySignalDeclaredByValueHasAReader(t *testing.T) {
	t.Parallel()
	declared := map[string]string{}
	readers := map[string]bool{}
	for _, source := range productionTexts(t, "*.templ", "*.go", "*.ts") {
		// O `dump.go` da semente carrega um hash bcrypt — `$2a$12$Ku…` —, que casa com qualquer sonda de `$nome`.
		if source.path == "engine-go/cmd/seed/dump.go" {
			continue
		}
		for _, line := range strings.Split(source.text, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "*") {
				continue
			}
			for _, m := range signalDeclaredByValue.FindAllStringSubmatch(line, -1) {
				if _, seen := declared[m[1]]; !seen {
					declared[m[1]] = source.path
				}
			}
			for _, m := range signalInExpression.FindAllStringSubmatch(line, -1) {
				readers[m[1]] = true
			}
			for _, m := range signalReadByServer.FindAllStringSubmatch(line, -1) {
				readers[m[1]] = true
			}
		}
	}

	// O DENOMINADOR. O piso de `declared` é baixo de propósito: a forma de VALOR
	// é a minoria (os diálogos e meia dúzia de campos), e o que ele denuncia é o
	// regex que parou de casar, não uma fatia que apagou um diálogo.
	if len(declared) < 4 {
		t.Fatalf("a varredura achou só %d sinais declarados por valor: o padrão parou de casar", len(declared))
	}

	var loose []string
	for name, where := range declared {
		if !readers[name] {
			loose = append(loose, name+" — declarado em "+where)
		}
	}
	sort.Strings(loose)
	if len(loose) > 0 {
		t.Errorf("sinal declarado por VALOR que ninguém lê — %d de %d:\n  %s\n"+
			"Leitor é uma expressão `$nome` no cliente OU uma tag `json:\"nome\"` no servidor. Sem "+
			"nenhum dos dois: ou o renome deixou a declaração para trás (o leitor mudou de nome e o "+
			"`data-ref=\"…\"` não), ou o sinal morreu e a declaração ficou. Nos dois casos o gesto "+
			"passa a não fazer nada, em silêncio: a expressão lê `undefined` e nada estoura.",
			len(loose), len(declared), strings.Join(loose, "\n  "))
	}
	t.Logf("sinais declarados por valor: %d, todos com leitor", len(declared))
}
