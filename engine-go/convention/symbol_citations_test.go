package convention

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// citedSymbol é o que parece identificador dentro de um comentário: entre crases, ou camelCase de verdade. Uma palavra
// só, sem maiúscula no meio, é prosa até prova em contrário: `filtra` e `sorteio` são palavras portuguesas.
var citedSymbol = regexp.MustCompile("`([A-Za-z][\\w.]*)`|\\b([a-z]+[A-Z]\\w*)\\b")

// A FORMA é mais exigente com quem foi citado SEM crase: duas minúsculas antes da maiúscula separam identificador de
// unidade (vCPUs, mAh). Entre CRASES quem escreveu já declarou que aquilo é um símbolo.
var (
	looseShape    = regexp.MustCompile(`^[a-z]{2,}[A-Z]\w*$|^[A-Z][a-z]+[A-Z]\w*$`)
	backtickShape = regexp.MustCompile(`^[a-z]+[A-Z]\w*$|^[A-Z][a-z]+[A-Z]\w*$`)
)

// NENHUMA CITAÇÃO NOMEIA UM SÍMBOLO QUE NÃO EXISTE.
//
// Terceiro da família: o `TestNoCitationNamesAMissingTest` prende nome de teste, o `TestNoCitationNamesAMissingFile`,
// nome de arquivo, e este a função, o tipo ou a variável que sumiu. Quem renomeia protege o comentário, e o preço é a
// docstring falando do nome velho.
//
// O que EXISTE é colhido do código, e não enumerado: declaração, chave de `json:`, coluna do `.sql`, chave de catálogo,
// literal de string (nome de sinal, id de poder), método chamado e palavra das ilhas de JS. O comentário não conta como
// declaração, senão uma citação morta em dois lugares se perdoaria sozinha.
//
// A CAIXA não conta: `stateForRole` citado com `StateForRole` na árvore é a mesma coisa.
//
// # O que ele NÃO lê
//
// O `APRENDIZADOS.md` e o `adr/`: são registros com data, e o caso contado ali usa os nomes do dia em que aconteceu.
func TestNoCitationNamesAMissingSymbol(t *testing.T) {
	t.Parallel()
	exists, anyCase := declaredSymbols(t)
	inCode, inProse := 0, 0
	excused := map[string]bool{}
	for _, source := range citingTexts(t) {
		if source.path == "APRENDIZADOS.md" || strings.HasPrefix(source.path, "adr/") {
			continue
		}
		isProse := strings.HasSuffix(source.path, ".md")
		for number, row := range strings.Split(source.text, "\n") {
			if !isProse {
				_, comment, has := strings.Cut(row, "//")
				if !has {
					continue
				}
				row = comment
			}
			for _, found := range citedSymbol.FindAllStringSubmatch(row, -1) {
				symbol, shape := found[1], backtickShape
				if symbol == "" {
					symbol, shape = found[2], looseShape
				}
				owner, _, _ := strings.Cut(symbol, ".")
				name := symbol[strings.LastIndex(symbol, ".")+1:]
				if !shape.MatchString(name) {
					continue
				}
				if isProse {
					inProse++
				} else {
					inCode++
				}
				if exists[name] || exists[owner] || anyCase[strings.ToLower(name)] {
					continue
				}
				if foreignSymbols[name] != "" {
					excused[name] = true
					continue
				}
				t.Errorf("%s:%d cita `%s`, que não existe na árvore.\n"+
					"Se o símbolo foi RENOMEADO, a citação acompanha; se foi APAGADO, a frase sai ou passa a dizer a "+
					"regra sem o nome dele.\nSe ele é de FORA do repositório, entra em `foreignSymbols` com a origem.",
					source.path, number+1, symbol)
			}
		}
	}
	for name := range foreignSymbols {
		if !excused[name] {
			t.Errorf("`foreignSymbols` perdoa `%s`, que ninguém cita ou que já existe na árvore: tire-o da lista", name)
		}
	}
	// O DENOMINADOR, um por varredura: a prosa é pequena, e um piso só somando as duas não veria ela parar de ser lida.
	if inCode < 1000 || inProse < 80 {
		t.Fatalf("só %d citações lidas em código e %d em prosa — o guarda ficou cego", inCode, inProse)
	}
}

// declaredSymbols são os nomes que o repositório declara ou usa, como estão e em minúscula.
func declaredSymbols(t *testing.T) (exists, anyCase map[string]bool) {
	t.Helper()
	exists = map[string]bool{}
	// A última alternância é a constante de `iota` sem tipo: num bloco `const (…)` só a primeira linha carrega o tipo, e
	// um identificador sozinho numa linha indentada não é outra coisa em Go.
	decl := regexp.MustCompile(`(?m)^func\s+(?:\([^)]*\)\s*)?(\w+)|^(?:type|var|const)\s+(\w+)|^templ\s+(\w+)|^\t(\w+)[ \t]+[\w\[\]\*\.]|^\t(\w+)[ \t]*=|^\t(\w+)[ \t]*$`)
	local := regexp.MustCompile(`\b(\w+)\s*:=`)
	// `var a, b bool` dentro de uma função: o `:=` não a pega, e ela é
	// declaração igual.
	localVar := regexp.MustCompile(`\bvar\s+([\w,\s]+?)\s+[\w\[\]\*]`)
	tagJSON := regexp.MustCompile(`json:"([^",]+)`)
	call := regexp.MustCompile(`\.(\w+)\(`)
	literal := regexp.MustCompile(`"([^"\n]{2,60})"`)
	word := regexp.MustCompile(`[A-Za-z_]\w*`)
	param := regexp.MustCompile(`(?m)^(?:func|templ)[^{]*\(([^)]*)\)`)
	// CHAVE DE LITERAL COMPOSTO: `ReadHeaderTimeout: 5 * time.Second` nomeia um
	// campo de um tipo de OUTRO pacote, que nenhuma das outras naturezas colhe.
	literalField := regexp.MustCompile(`(?m)^\s*(\w+):\s`)

	for _, source := range writtenTexts(t, "*.go", "*.templ", "*.sql", "*.ts", "*.tsx", "*.js", "*.json") {
		if source.path == "engine-go/convention/foreign_symbols_test.go" {
			exists["foreignSymbols"] = true // só o nome da lista: ela não declara o que perdoa
			continue
		}
		switch filepath.Ext(source.path) {
		case ".go", ".templ":
			s := strings.Join(withoutComments(source.text), "\n")
			for _, m := range decl.FindAllStringSubmatch(s, -1) {
				for _, g := range m[1:] {
					if g != "" {
						exists[g] = true
					}
				}
			}
			for _, m := range local.FindAllStringSubmatch(s, -1) {
				exists[m[1]] = true
			}
			for _, m := range localVar.FindAllStringSubmatch(s, -1) {
				for _, w := range word.FindAllString(m[1], -1) {
					exists[w] = true
				}
			}
			for _, m := range tagJSON.FindAllStringSubmatch(s, -1) {
				exists[m[1]] = true
			}
			for _, m := range call.FindAllStringSubmatch(s, -1) {
				exists[m[1]] = true
			}
			for _, m := range literal.FindAllStringSubmatch(s, -1) {
				for _, w := range word.FindAllString(m[1], -1) {
					exists[w] = true
				}
			}
			for _, m := range param.FindAllStringSubmatch(s, -1) {
				for _, w := range word.FindAllString(m[1], -1) {
					exists[w] = true
				}
			}
			for _, m := range literalField.FindAllStringSubmatch(s, -1) {
				exists[m[1]] = true
			}
		case ".sql", ".ts", ".tsx", ".js":
			for _, w := range word.FindAllString(strings.Join(withoutComments(source.text), "\n"), -1) {
				exists[w] = true
			}
		case ".json":
			var anything any
			if json.Unmarshal([]byte(source.text), &anything) == nil {
				collectKeys(anything, exists)
			}
		}
	}

	if len(exists) < 10000 {
		t.Fatalf("a coleta achou só %d símbolos — ela está medindo a árvore errada", len(exists))
	}

	anyCase = make(map[string]bool, len(exists))
	for name := range exists {
		anyCase[strings.ToLower(name)] = true
	}
	return exists, anyCase
}

func collectKeys(o any, exists map[string]bool) {
	switch v := o.(type) {
	case map[string]any:
		for k, child := range v {
			exists[k] = true
			collectKeys(child, exists)
		}
	case []any:
		for _, child := range v {
			collectKeys(child, exists)
		}
	}
}
