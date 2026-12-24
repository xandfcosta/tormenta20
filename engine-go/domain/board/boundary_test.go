package board

import (
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// A FRONTEIRA DO TABULEIRO.
//
// A regra da família é sempre a mesma: um bounded context vale pelo que o
// compilador IMPEDE. A lista aqui admite o REGIME porque o tabuleiro só existe
// DENTRO de uma sessão ao vivo — as peças vêm da fila, e a regra de numerar
// repetidos é a mesma das duas superfícies para elas não numerarem diferente. A
// direção contrária seria o erro: se o regime
// precisasse do tabuleiro, o ciclo apareceria e diria que a fronteira está no
// lugar errado.
//
// O que este guarda protege de verdade é o dia em que o tabuleiro precisar de
// algo da FICHA. Ele já precisa: o deslocamento da peça sai da ficha computada,
// e hoje isso atravessa o `Server` porque o handler ainda mora em `api/`. Quando
// o contexto `ficha` nascer, a tentação será importá-lo daqui — e a resposta
// certa é o caso de uso do `app/` perguntar à ficha e entregar o NÚMERO à regra daqui.
// A mensagem de falha diz isso, porque uma lista que cresce em silêncio é uma
// fronteira que deixou de existir sem ninguém notar.

// permitidos é o que o tabuleiro pode importar de dentro do projeto.
var permitidos = map[string]bool{
	// O regime: a fila é de onde as peças vêm, e a numeração de repetidos é
	// compartilhada de propósito.
	"t20engine/domain/live": true,
	// Não é domínio nenhum; a direção é de mão única e o guarda de lá garante.
	"t20engine/infra/db/dbvalue": true,
	// A persistência do mapa é do tabuleiro: `session_boards` é tabela dele.
	"t20engine/infra/db/sqlcgen": true,
	// As regras de alcance e deslocamento do LIVRO já vivem em `engine/board_*`,
	// e é de lá que elas devem vir — reimplementá-las aqui seria a segunda
	// definição que o oráculo existe para impedir.
	"t20engine/domain/engine": true,
	// O VOCABULÁRIO DA MESA é shared kernel, e não um contexto.
	//
	// Ele entra nesta lista sabendo do aviso que está escrito acima — que
	// acrescentar import aqui transforma a porta em enfeite —, e a diferença
	// está no que ele PODE conter. Uma porta não resolve este caso: um
	// barramento TIPADO exige que os dois lados falem do mesmo tipo, e
	// interface declarada aqui só casaria com um tipo daqui, o que devolveria
	// um vocabulário por contexto e o problema inteiro.
	//
	// O que impede a porta dos fundos ("importe `events` para chegar na ficha")
	// não é confiança: é o `TestVocabularyImportsNothing`, que recusa
	// QUALQUER import do projeto dentro de `events/`. Enquanto ele for folha,
	// depender dele não cria fronteira errada nenhuma — que é exatamente a
	// justificativa da `platform`, por outro caminho.
	"t20engine/infra/events": true,
	// A MÁQUINA DO FATO DE RESULTADO compara e escreve campos pelo JSON, e não conhece regra nenhuma. Entra
	// pela mesma razão do vocabulário: o `TestThePartsMachineImportsNothing` a mantém folha.
	"t20engine/infra/parts": true,
	// O NÚCLEO DE ECS é shared kernel, e entra pela MESMA razão do vocabulário
	// acima: ele não sabe o que é Tormenta — não há atributo, perícia nem peça
	// nele —, e a redação do tabuleiro roda como sistemas sobre um mundo dele
	// desde a ALE-413.
	//
	// O que impede a porta dos fundos não é confiança: é o
	// `TestTheCoreImportsNothingOfTheProject`, que recusa QUALQUER import do
	// projeto dentro de `ecs/`. Enquanto ele for folha, depender dele não cria
	// fronteira errada nenhuma.
	"t20engine/domain/ecs": true,
}

func TestTheBoardDoesNotKnowTheCharacterSheet(t *testing.T) {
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
			t.Errorf("%s importa %q — o tabuleiro não conhece esse contexto.\n"+
				"Se ele precisa de algo de lá, DECLARE UMA PORTA aqui e receba quem\n"+
				"a cumpre por parâmetro. Acrescentar o import à lista acima é\n"+
				"apagar a fronteira sem que ninguém perceba.",
				name, path)
		}
	}

	if visited == 0 {
		t.Fatal("nenhum arquivo .go visitado — o guarda ficou cego")
	}
}
