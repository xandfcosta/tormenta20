package convention

import (
	"fmt"
	"go/ast"
	"go/types"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"
)

// loadTypedServer carrega o servidor e tudo de que ele depende, com sintaxe e tipos, UMA vez por processo: a carga
// é o custo dos guardas que leem tipo, e cada um fazendo a sua a pagava de novo pelos mesmos pacotes.
//
// Da FONTE, e não dos dados de exportação: o `x/tools` deste módulo não lê os do Go da máquina.
var loadTypedServer = sync.OnceValues(func() ([]*packages.Package, error) {
	return packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: ".."}, "./cmd/api")
})

// typedServer é a raiz do servidor carregado, o `cmd/api`.
func typedServer(t *testing.T) []*packages.Package {
	t.Helper()
	roots, err := loadTypedServer()
	if err != nil {
		t.Fatalf("carregar o servidor: %v", err)
	}
	if packages.PrintErrors(roots) > 0 {
		t.Fatal("o servidor não compila, e os guardas que leem tipo não medem nada")
	}
	return roots
}

// typedPackages são os pacotes pedidos, pelo caminho de importação, entre os que o servidor usa.
//
//	typedPackages(t, "t20engine/app/campaign", "t20engine/app/accounts")
func typedPackages(t *testing.T, paths ...string) []*packages.Package {
	t.Helper()
	byPath := map[string]*packages.Package{}
	packages.Visit(typedServer(t), nil, func(pkg *packages.Package) { byPath[pkg.PkgPath] = pkg })
	var found []*packages.Package
	for _, path := range paths {
		pkg, used := byPath[path]
		if !used {
			t.Fatalf("o servidor não usa o pacote %s: se ele mudou de lugar, o guarda acompanha", path)
		}
		found = append(found, pkg)
	}
	return found
}

// typedPackagesUnder são os pacotes do servidor que moram dentro de uma pasta do `engine-go/`.
//
//	typedPackagesUnder(t, "app") // t20engine/app, t20engine/app/campaign, …
func typedPackagesUnder(t *testing.T, folder string) []*packages.Package {
	t.Helper()
	root := "t20engine/" + folder
	var found []*packages.Package
	packages.Visit(typedServer(t), nil, func(pkg *packages.Package) {
		if pkg.PkgPath == root || strings.HasPrefix(pkg.PkgPath, root+"/") {
			found = append(found, pkg)
		}
	})
	if len(found) == 0 {
		t.Fatalf("o servidor não usa pacote nenhum de %s: se a pasta mudou de lugar, o guarda acompanha", root)
	}
	return found
}

// calledFunc é a função ou o método que a chamada chama, ou nil quando é um valor de função ou uma conversão.
func calledFunc(info *types.Info, call *ast.CallExpr) *types.Func {
	called, _ := typeutil.Callee(info, call).(*types.Func)
	return called
}

// positionIn é o endereço de um nó de um pacote carregado, a partir do `engine-go/`.
func positionIn(pkg *packages.Package, node ast.Node) string {
	where := pkg.Fset.Position(node.Pos())
	_, relative, _ := strings.Cut(filepath.ToSlash(where.Filename), "/engine-go/")
	return fmt.Sprintf("%s:%d", relative, where.Line)
}
