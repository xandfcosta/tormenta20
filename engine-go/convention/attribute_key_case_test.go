package convention

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// CHAVE DE ATRIBUTO DO DATASTAR É MINÚSCULA, E NÃO É ESTILO (ALE-301).
//
// O analisador de HTML minuscula NOME DE ATRIBUTO. Uma chave escrita em
// camelCase chega minúscula ao Datastar e liga um sinal NOVO — o declarado
// fica intocado, o fio leva os DOIS, e o servidor lê o errado. Só o
// VALOR de um atributo preserva a caixa, que é por que o `$sheet_open` pode ser
// camelCase: ele só aparece dentro de expressões.
//
// # Por que este guarda existe, e por que ele existe TARDE
//
// A regra já estava escrita — **treze vezes**, em treze comentários espalhados
// por `web/table`, `web/sheetui`, `web/finder` e `web/master`, cada um contando
// a mesma história com um exemplo diferente. Ela nunca foi VARRIDA, e o
// resultado é o de "Como uma convenção passa a valer", no `CLAUDE.md`: convenção escrita e não varrida vale exatamente
// nos arquivos que alguém apontou. O décimo quarto sítio — o `buscaCriatura` do
// construtor de encontros — tinha o defeito.
//
// **E ele estava MASCARADO**, que é por que ninguém o viu. Medido no navegador:
// o pedido sai com as duas chaves, `"buscaCriatura":""` (a declarada, intocada)
// e `"buscacriatura":"ogro"` (a ligada, o que a pessoa digitou). O
// `encoding/json` do Go casa campo SEM diferenciar caixa quando não há
// correspondência exata, então a segunda chave também caía no campo — e a
// última a chegar vencia. A busca funcionava por ORDEM DAS CHAVES: invertida a
// ordem, o mesmo código lê `""` e a caixa de busca deixa de filtrar, sem erro
// em lugar nenhum.
//
// Nenhum teste podia pegar isso onde ele morava: a minusculação acontece no
// PARSER DO NAVEGADOR, então o HTML servido ainda tem a caixa certa e todo teste
// de Go vê o nome que o autor escreveu. O navegador foi a única testemunha, e
// uma testemunha que só é chamada quando alguém já suspeita não é guarda. Por
// isso a garantia desceu para a camada mais barata que a segura: o TEXTO do
// atributo, que é onde o autor erra.
var attributeKeyWithCase = regexp.MustCompile(`\bdata-[a-z][a-z-]*:([a-zA-Z0-9_-]+)`)

func TestNoDatastarAttributeKeyCarriesUppercase(t *testing.T) {
	t.Parallel()
	keysRead := 0
	var offenders []string
	for _, source := range writtenTexts(t, "*.templ", "*.go") {
		for n, line := range strings.Split(source.text, "\n") {
			// A LINHA DE COMENTÁRIO fica de fora, e a exclusão é o que torna
			// este guarda possível: os treze comentários que ENSINAM a regra
			// citam a forma errada de propósito, e um guarda que os proibisse
			// tiraria do repositório justamente a explicação que impede o
			// defeito. É a mesma fresta que a lista de lápides do
			// `TestNoCitationNamesAMissingSymbol` abre para o nome hipotético.
			if strings.HasPrefix(strings.TrimSpace(line), "//") {
				continue
			}
			for _, m := range attributeKeyWithCase.FindAllStringSubmatch(line, -1) {
				keysRead++
				if strings.ToLower(m[1]) == m[1] {
					continue
				}
				offenders = append(offenders, source.path+":"+strconv.Itoa(n+1)+" — "+m[0])
			}
		}
	}

	// O DENOMINADOR: "nenhuma chave com caixa alta" e "nenhuma chave lida" são a
	// mesma cor no terminal, e este guarda depende de um regex que casa uma
	// forma estreita — é justamente o tipo que passa verde por não casar nada.
	if keysRead < 100 {
		t.Fatalf("a varredura achou só %d chaves de atributo: o padrão parou de casar", keysRead)
	}

	sort.Strings(offenders)
	if len(offenders) > 0 {
		t.Errorf("chave de atributo do Datastar com CAIXA ALTA — %d de %d:\n  %s\n"+
			"O analisador de HTML a minuscula e o Datastar liga um sinal NOVO: o declarado fica "+
			"intocado, o fio leva os dois e o servidor lê o errado — sem erro em lugar nenhum. "+
			"Escreva a chave toda minúscula (`data-bind:new_name`). Caixa alta só sobrevive "+
			"dentro de EXPRESSÃO (`$sheet_open`), onde o valor do atributo preserva a caixa.",
			len(offenders), keysRead, strings.Join(offenders, "\n  "))
	}
	t.Logf("chaves de atributo do Datastar: %d, %d com caixa alta", keysRead, len(offenders))
}
