package convention

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/callgraph"
	"golang.org/x/tools/go/callgraph/cha"
	"golang.org/x/tools/go/callgraph/vta"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

// NENHUMA ROTA GRAVA FATO DA FICHA FORA DE UM GESTO.
//
// O fato da ficha só se grava dentro do gesto (`journal.GestureTx.Do`), porque a gênese lê a ficha inteira
// pela transação dele; fora, o `domain/sheet` recusa. A recusa é em tempo de execução, e a suíte só a alcança pelos caminhos
// que algum teste exercita: uma rota sem gesto que leve o PV a zero viraria 500 na mesa, com a suíte verde.
//
// Por isso este guarda lê o GRAFO DE CHAMADAS do servidor (VTA, sobre o CHA), e não o texto: o gesto é aberto
// por quem chama, às vezes três funções acima, e o corpo chega ao abridor como valor de função, que nenhum
// `grep` segue. Ele procura, do `recordCharacterFacts` para trás, as portas — o `main` e todo método que recebe
// um `http.ResponseWriter` — que chegam lá sem atravessar o abridor do gesto. Toda família nova de fato da ficha
// grava por aquela função, e entra aqui sem ninguém lembrar dela.
//
// O abridor é o `inGesture` EXATO, por onde todo `GestureTx.Do` passa, e não o pacote `journal`: o
// `AfterCommit` roda DEPOIS do commit, fora da transação, e o pacote inteiro o esconderia.
//
// O VTA superestima arestas, então um zero aqui é robusto; o custo é que um caminho acusado pode não existir em
// produção. Quem decide é a leitura do caminho, que a falha imprime.
func TestNoRouteRecordsASheetFactOutsideAGesture(t *testing.T) {
	const (
		recorder = "t20engine/domain/sheet.recordCharacterFacts"
		opener   = "t20engine/infra/journal.inGesture"
	)
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("achar a raiz: %v", err)
	}
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: root}, "./cmd/api")
	if err != nil || packages.PrintErrors(pkgs) > 0 {
		t.Fatalf("carregar o servidor: %v", err)
	}
	prog, _ := ssautil.AllPackages(pkgs, ssa.InstantiateGenerics)
	prog.Build()
	graph := vta.CallGraph(ssautil.AllFunctions(prog), cha.CallGraph(prog))

	var target *callgraph.Node
	for fn, node := range graph.Nodes {
		if fn != nil && fn.String() == recorder {
			target = node
		}
	}
	if target == nil {
		t.Fatalf("o grafo do servidor não tem o %s: se ele foi renomeado, o guarda acompanha", recorder)
	}

	// O CONTROLE: sem descontar o abridor, alguma porta tem de chegar lá. Sem isso, um grafo que não ligasse as
	// rotas a nada daria o zero que este guarda espera.
	if len(portsReaching(target, func(string) bool { return false })) == 0 {
		t.Fatalf("nenhuma porta do servidor chega ao %s nem pelo gesto: o grafo não está medindo as rotas", recorder)
	}
	for _, path := range portsReaching(target, func(name string) bool { return name == opener }) {
		t.Errorf("a porta chega ao fato da ficha sem passar pelo gesto (journal.GestureTx.Do), e o fato seria recusado:\n    %s\n"+
			"Abra o gesto na porta (o `Plays.Gesture`, o `Lifecycle.Gesture`, a unidade da sessão) ou no caso de uso "+
			"que ela chama.", strings.Join(path, "\n    -> "))
	}
}

// portsReaching anda do alvo para trás sem atravessar as funções que `stops` reconhece, e devolve, de cada porta
// alcançada, o caminho dela até o alvo.
func portsReaching(target *callgraph.Node, stops func(string) bool) [][]string {
	next := map[*callgraph.Node]*callgraph.Node{target: nil}
	queue := []*callgraph.Node{target}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		for _, edge := range node.In {
			caller := edge.Caller
			if caller.Func == nil || stops(caller.Func.String()) {
				continue
			}
			if _, seen := next[caller]; !seen {
				next[caller] = node
				queue = append(queue, caller)
			}
		}
	}
	// A porta é o handler do PROJETO mais perto do fato: o middleware (o do chi, o `requireAuth`, o gzip) também
	// recebe um `ResponseWriter`, e acusá-lo repetiria cada caminho uma vez por camada.
	var paths [][]string
	for node := range next {
		if !isPort(node.Func) {
			continue
		}
		path := []string{strings.ReplaceAll(node.Func.String(), "t20engine/", "")}
		inner := false
		for step := next[node]; step != nil; step = next[step] {
			inner = inner || isPort(step.Func)
			path = append(path, strings.ReplaceAll(step.Func.String(), "t20engine/", ""))
		}
		if !inner {
			paths = append(paths, path)
		}
	}
	slices.SortFunc(paths, func(a, b []string) int { return strings.Compare(a[0], b[0]) })
	return paths
}

// isPort é o `main` ou um handler do projeto: uma função dele que recebe um `http.ResponseWriter`.
func isPort(fn *ssa.Function) bool {
	ours := fn.Pkg != nil && strings.HasPrefix(fn.Pkg.Pkg.Path(), "t20engine/")
	return ours && (fn.Name() == "main" || strings.Contains(fn.Signature.String(), "net/http.ResponseWriter"))
}
