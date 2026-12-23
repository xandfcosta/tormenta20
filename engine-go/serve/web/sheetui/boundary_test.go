package sheetui

import (
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// A CENA NÃO IMPORTA O HOSPEDEIRO.
//
// É a maior cena do app — 36 arquivos de produção, sete abas, mais de trinta
// mutações —, e o guarda existe para a porta parar de crescer pela TABELA em vez
// de pela PERGUNTA.
//
// A tentação tem nome: **o `s.db`**. Cena que compõe SQL é cena com o banco
// dentro, e o remédio é um método que nomeia a pergunta (`SaveItemOverlays`,
// `PickClassPower`).
//
// O caderno (o `Queries` do `GestureTx`) continua permitido — as sete abas leem e escrevem a mesma linha de
// personagem, e é a concessão da forja, da administração e das campanhas. O
// sinal de que ela está no lugar é nenhum handler daqui tocar banco fora dele.
//
// **O `web/characters` na lista é cena lendo cena**, e é a mesma concessão que a
// Mesa faz com o bestiário do `web/master`: a ficha reaproveita quatro campos do
// cartão do herói. A direção continua legal — quem importa é quem desenha
// depois.
var permitidos = map[string]bool{
	// O `app/character` NÃO é concessão: ele está ABAIXO desta cena, então não há
	// ciclo para desviar — e por isso não há interface. As entradas da porta que
	// viraram gesto dele saíram da `Deps` em vez de ganhar um adaptador. A
	// direção continua legal: quem importa é quem desenha depois.
	"t20engine/app/character": true,
	// `app.Caller`, quem pede, que o comando da ficha confere por conta própria (ADR 0017), pela mesma razão.
	"t20engine/app":              true,
	"t20engine/domain/book":      true, // o catálogo TIPADO: poder, origem, deus, condição, ativação
	"t20engine/domain/catalog":   true, // ver a nota abaixo — só o teste dos rótulos
	"t20engine/infra/db/sqlcgen": true, // as linhas do banco, pelo caderno do `GestureTx` da porta
	// A transação do gesto, pela `Deps`: a cena só NOMEIA o tipo para declará-lo na porta, e quem monta o
	// entrega. Ela está abaixo de todas as cenas, então não há ciclo a desviar.
	"t20engine/infra/journal":    true,
	"t20engine/domain/engine":    true, // os tipos computados que os painéis desenham
	"t20engine/infra/db/dbvalue": true,
	"t20engine/infra/events":     true, // o barramento, para o fluxo da ficha solta saber que ela mudou
	// O `domain/search` é a DOBRA DE ACENTO das buscas desta cena, e ele entrou
	// tirando uma cópia daqui: havia uma tabela de nove pares no
	// `expertises.go`, com doze chamadores, enquanto o buscador do livro já
	// dobrava por NFD. Medido antes de trocar — nos catálogos de hoje as duas
	// concordam em tudo; a que sai errava no nome que um JOGADOR inventa
	// (ALE-352).
	"t20engine/domain/search":        true,
	"t20engine/domain/sheet":         true, // a ficha: a forma do dado E as regras dela
	"t20engine/serve/web/characters": true, // a linha de classes do herói, uma só
	"t20engine/serve/web/ui":         true, // o kit, a casca e a identidade visual
	"t20engine/serve/web/ds":         true, // o kit do Tempestade, para a ficha (ALE-473)
	"t20engine/serve/web/routes":     true, // o endereço desta cena, que o elenco, a forja, a campanha e a Mesa citam
}

// O `catalog` está na lista, e a linha é entre LEITURA CRUA e ACESSOR TIPADO.
//
// `Resource(…)` não entra: quem lê o catálogo cru é o `domain/book`, e as
// leituras que existiam aqui viraram `book.ClassPowersWithModifiers`,
// `book.PowersThatTeachSpells` e `book.Activations`.
//
// A produção desta cena não o importa mais: a magia é o `book.Spell`. Quem fica
// é o `target_label_rules_test.go`, que varre o catálogo CRU de propósito — ele
// confere que todo alvo de modificador do livro tem rótulo, e o livro tipado
// não lista os alvos.
func TestTheSheetSceneDoesNotImportItsHost(t *testing.T) {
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
			t.Errorf("%s importa %q.\n"+
				"Se a cena precisa de algo de lá, DECLARE na `Deps` e receba de quem monta.\n"+
				"Acrescentar o import à lista transforma a porta em enfeite — e se %q for\n"+
				"o `api`, é ciclo, porque ele importa esta cena para montar a Mesa.\n"+
				"Se a vontade for o banco cru para uma coluna nova, a resposta é outra: a\n"+
				"porta cresce com a PERGUNTA (ver `SaveChoices`), não com a tabela.",
				name, path, path)
		}
	}

	// O DENOMINADOR: um diretório não lido e uma lista de reprovados vazia se
	// parecem no terminal. Esta cena tem 36 arquivos `.go` de produção e mais os
	// de teste; o piso é folgado de propósito, para ele acusar o guarda medindo o
	// diretório errado e não uma fatia que junta dois arquivos.
	if visited < 30 {
		t.Fatalf("o guarda visitou só %d arquivos `.go` — ele está medindo o "+
			"diretório errado", visited)
	}
}
