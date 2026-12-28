package convention

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// TODO ID REFERENCIADO EXISTE EM ALGUM `.templ` (ALE-302).
//
// Um id apontado e ausente falha de TRÊS jeitos, e dois deles não fazem barulho
// nenhum:
//
//   - `getElementById` devolve `null` e a expressão do Datastar não faz nada —
//     o gesto morre em silêncio, que é a família inteira desta issue;
//   - `aria-labelledby` aponta para o vazio e o leitor de tela perde o nome do
//     diálogo. **Nada na tela muda**, e nenhum teste de Go vê;
//   - `for=` órfão deixa o clique no rótulo de focar o campo. Some a
//     afordância, o campo continua lá.
//
// O primeiro quebra alto o bastante para o Playwright pegar. Os outros dois não
// quebram nada, e é por eles que este guarda existe.
//
// # O que ele NÃO vê, dito de propósito
//
// O par DINÂMICO — um `id={ sceneId }` no `.templ` e um `getElementById(%q)`
// alimentado pela mesma constante — é invisível dos dois lados. Isso não é
// buraco: os dois saem da MESMA constante, então renomeá-la move as duas pontas
// de uma vez. O que o guarda pega é justamente a assimetria, que é onde o
// descuido mora: um lado literal e o outro não.
//
// Ele também NÃO cobra o contrário ("todo id declarado é referenciado"), e isso
// é escolha: um id existe legitimamente só para o CSS ou como âncora, e um
// guarda que os proibisse mandaria apagar desenho válido.
var (
	// A peça do kit que RECEBE o id (`ds.Dialog("x", …)`) declara tanto quanto
	// um `id="x"` escrito: o kit o escreve no `<dialog>`, e o guarda lê a fonte.
	idDeclarations = []*regexp.Regexp{
		regexp.MustCompile(`(?:^|\s)id="([a-zA-Z][\w-]*)"`),
		regexp.MustCompile(`ds\.Dialog(?:With)?\("([a-zA-Z][\w-]*)"`),
		regexp.MustCompile(`sheet(?:Lazy)?Dialog\(v, "([a-zA-Z][\w-]*)"`),
		regexp.MustCompile(`ds\.SearchField\("([a-zA-Z][\w-]*)"`),
	}
	idReferences = []*regexp.Regexp{
		regexp.MustCompile(`getElementById\(['"]([a-zA-Z][\w-]*)['"]\)`),
		// O `commandfor` é o NONO canal: o botão que abre o `<dialog>` sem uma
		// linha de JavaScript (ALE-473). Ele vem escrito como atributo ou como
		// chave de `templ.Attributes`, e as duas formas apontam.
		regexp.MustCompile(`\b(?:aria-labelledby|aria-describedby|popovertarget|commandfor|for)="([a-zA-Z][\w-]*)"`),
		regexp.MustCompile(`"commandfor":\s*"([a-zA-Z][\w-]*)"`),
		regexp.MustCompile(`querySelector\(['"]#([a-zA-Z][\w-]*)['"]\)`),
		// `el.id === 'x'` é o OITAVO canal, e ele custou um vermelho de
		// Playwright: o Enter do buscador comparava `activeElement.id` com um
		// literal, e nenhum dos sete padrões acima o via. Um renome que passa por
		// cima dele não quebra nada visível — o Enter simplesmente deixa de abrir
		// o primeiro achado (ALE-302).
		regexp.MustCompile(`\.id\s*={2,3}\s*['"]([a-zA-Z][\w-]*)['"]`),
	}
)

func TestEveryReferencedElementIdExists(t *testing.T) {
	t.Parallel()
	declared := map[string]bool{}
	referenced := map[string][]string{}
	refsRead := 0
	for _, source := range writtenTexts(t, "*.templ", "*.go", "*.ts") {
		production := !strings.HasSuffix(source.path, "_test.go") && !strings.HasPrefix(source.path, "e2e/")
		for n, row := range strings.Split(source.text, "\n") {
			if strings.HasPrefix(strings.TrimSpace(row), "//") {
				continue
			}
			// O id que só um TESTE escreve não é declaração: renomeado na tela, ele seguiria "existindo" na asserção.
			if production {
				for _, rx := range idDeclarations {
					for _, m := range rx.FindAllStringSubmatch(row, -1) {
						declared[m[1]] = true
					}
				}
			}
			for _, rx := range idReferences {
				for _, m := range rx.FindAllStringSubmatch(row, -1) {
					refsRead++
					// TODOS os sítios, e não só o primeiro: quem renomeou um id
					// precisa da lista para fechar as pontas de uma vez.
					referenced[m[1]] = append(referenced[m[1]], source.path+":"+strconv.Itoa(n+1))
				}
			}
		}
	}

	// O DENOMINADOR: "nenhuma referência solta" e "nenhuma referência lida" são
	// a mesma cor no terminal, e este guarda depende de seis regexes estreitos —
	// é justamente o tipo que passa verde por deixar de casar.
	// Os pisos são folgados e vêm da medição de hoje — 112 declarados e 113
	// referências. A primeira versão pediu 150 porque eu contei as ocorrências
	// COM os `_templ.go`, que o guarda exclui: o piso reprovou a árvore sã, que
	// é o jeito barato de descobrir que o denominador estava errado.
	if len(declared) < 80 || refsRead < 90 {
		t.Fatalf("a varredura achou só %d ids declarados e %d referências: o padrão parou de casar",
			len(declared), refsRead)
	}

	var loose []string
	for id, where := range referenced {
		if !declared[id] {
			sort.Strings(where)
			loose = append(loose, id+" — apontado em "+strings.Join(where, ", "))
		}
	}
	sort.Strings(loose)
	if len(loose) > 0 {
		t.Errorf("id apontado que NÃO existe em `.templ` nenhum — %d de %d referências distintas:\n  %s\n"+
			"Um `getElementById` assim devolve `null` e o gesto não faz nada; um `aria-labelledby` assim "+
			"tira o nome do diálogo do leitor de tela, e a TELA NÃO MUDA. Se o id foi renomeado, as duas "+
			"pontas andam juntas.",
			len(loose), len(referenced), strings.Join(loose, "\n  "))
	}
	t.Logf("ids: %d declarados, %d referências distintas (%d no total)", len(declared), len(referenced), refsRead)
}
