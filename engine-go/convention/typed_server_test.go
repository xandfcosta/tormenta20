package convention

import (
	"sync"
	"testing"

	"golang.org/x/tools/go/packages"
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
