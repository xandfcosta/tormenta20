package live

import (
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// A FRONTEIRA DO REGIME.
//
// O irmão deste guarda vive em `platform/` e a regra é a mesma: um bounded
// context vale pelo que o compilador IMPEDE. O regime não fala com a
// persistência nem com a plataforma (ADR 0017), e o que esta lista acrescenta é que
// ele não conhece os outros contextos.
//
// O caso concreto que este guarda protege é a pancada: o PV mora na ficha, e a
// regra de dano dela não é daqui. Quem junta as duas é o caso de uso
// (`app/session`), que decide na ficha aberta (`character.OpenSheets`) e na sessão,
// e entrega ao regime só o que ele guarda. Sem este guarda, o próximo a precisar
// de algo da ficha acrescenta o import, compila, e as duas regras se misturam.
//
// `api` não está na lista de propósito, e é o teste mais importante: `api` monta
// as rotas e importa o regime, então o regime importá-lo de volta seria ciclo —
// o compilador já pega. O que ele NÃO pega é `engine` ou `catalog` entrando
// aqui, e é isso que a lista fecha.

// permitidos é o que o regime pode importar de dentro do projeto.
var permitidos = map[string]bool{
	// A MÁQUINA DO FATO DE RESULTADO compara e escreve campos pelo JSON, e não conhece regra nenhuma, e o
	// `TestThePartsMachineImportsNothing` a mantém folha.
	"t20engine/domain/parts": true,
}

func TestTheLiveRuntimeDoesNotKnowTheOtherContexts(t *testing.T) {
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ler o pacote: %v", err)
	}

	set := token.NewFileSet()
	visited := 0
	for _, entry := range files {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") {
			continue
		}
		visited++
		file, err := parser.ParseFile(set, name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("ler %s: %v", name, err)
		}
		for _, imp := range file.Imports {
			path := strings.Trim(imp.Path.Value, `"`)
			if !strings.HasPrefix(path, "t20engine/") || permitidos[path] {
				continue
			}
			t.Errorf("%s importa %q — o regime não conhece outros contextos.\n"+
				"Se o regime precisa de algo de lá, DECLARE UMA PORTA aqui e receba\n"+
				"quem a cumpre por parâmetro, como `VitaisDaFicha` faz com a ficha.\n"+
				"Acrescentar o import à lista transforma a porta em enfeite.",
				name, path)
		}
	}

	// Sem isto, apagar o pacote deixaria o guarda VERDE — ausência lida como
	// aprovação, que é a família que o `docs/testing.md` descreve.
	if visited == 0 {
		t.Fatal("nenhum arquivo .go visitado — o guarda ficou cego")
	}
}
