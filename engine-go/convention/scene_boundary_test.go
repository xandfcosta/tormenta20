package convention

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// sceneBoundary é a fronteira de uma pasta de `serve/web`: o que ela pode importar deste projeto e por quê.
type sceneBoundary struct {
	// allows vai do pacote, sem o `t20engine/`, ao PORQUÊ. Entrada nova é decisão, e o argumento vai na linha.
	allows map[string]string
	// refuses são os pacotes da biblioteca padrão que a cena não importa, com o que fazer no lugar. Só entra aqui
	// o que já deu defeito: lista de perigo imaginado envelhece.
	refuses map[string]string
	// instead é a resposta certa para o atalho que tenta esta cena, e sai na falha.
	instead string
}

// Os porquês que se repetem entre as cenas.
const (
	whyKit     = "o kit do sistema: peças de desenho, sem estado nem regra"
	whyShell   = "a casca, os ícones e a identidade visual"
	whyRoutes  = "os endereços que as cenas citam umas das outras, num pacote que não importa nada"
	whyRows    = "as linhas do banco, pelo `Queries` do `GestureTx` da porta"
	whyGesture = "a transação do gesto: a cena só nomeia o tipo na `Deps`, e quem monta o entrega"
	whyCause   = "a causa de um 500 vai para o log (`httpio.RecordCause`), e não para a tela"
	whyBook    = "o catálogo TIPADO, e não o `domain/catalog` cru"
	whySearch  = "o casamento da busca, sem acento"
	whyUseCase = "o caso de uso, que chega pelo construtor: está abaixo da cena, então não há ciclo nem interface a declarar"
	whyRefusal = "a recusa por campo"
	whyDBValue = "a tradução entre vazio e NULL"
)

const (
	insteadOfRawCatalog = "Se for o `domain/catalog`: o leitor tipado vai para o `book`, e a cena o chama de lá."
	insteadOfRawDB      = "Se a vontade for o banco cru para uma coluna nova: a porta cresce com a PERGUNTA, e não com a tabela, " +
		"e encolhe quando a pergunta vira caso de uso."
)

// sceneBoundaries tem uma entrada por pasta de `serve/web`.
//
// Cena que lê cena (`campaigns` e `sheetui` leem `characters`; a Mesa lê `master` e `sheetui`) é concessão
// deliberada: a alternativa era o mesmo desenho mantido em dois lugares, e quem importa é quem desenha depois.
var sceneBoundaries = map[string]sceneBoundary{
	// Todas as cenas importam estes. O que um deles alcançar, todas alcançam de graça, com a própria lista verde.
	"routes": {instead: "Este pacote não alcança NADA do projeto: toda cena o importa, e um alcance aqui é concedido a todas."},
	"ui": {allows: map[string]string{
		"domain/engine":    "os tipos computados que as peças da casca desenham",
		"serve/web/routes": whyRoutes,
	}},
	"ds": {allows: map[string]string{
		"serve/web/routes": whyRoutes,
		"serve/web/ui":     whyShell,
	}},
	"assets": {allows: map[string]string{
		"infra/httpio": "a resposta HTTP dos arquivos estáticos",
	}},
	"bookui": {
		allows: map[string]string{
			"domain/book":      whyBook,
			"serve/web/ds":     whyKit,
			"serve/web/routes": whyRoutes,
			"serve/web/ui":     whyShell,
		},
		instead: "Quase toda cena importa este pacote: ele sabe do livro e não sabe de HTTP.",
	},

	// A tentação é a `Config` inteira, que pouparia métodos da porta e entregaria trinta campos para mostrar dois.
	"admin": {allows: map[string]string{
		"app/accounts":     whyUseCase,
		"infra/db/dbvalue": whyDBValue,
		"infra/db/sqlcgen": whyRows,
		"infra/journal":    whyGesture,
		"serve/web/ds":     whyKit,
		"serve/web/routes": whyRoutes,
		"serve/web/ui":     whyShell,
	}},
	"campaigns": {
		allows: map[string]string{
			"app":                  "quem pede e as recusas tipadas",
			"app/boards":           "o acervo de lugares da campanha, " + whyUseCase,
			"app/campaign":         whyUseCase,
			"app/character":        "quem lê a ficha: o cartão mostra as classes, e o editor das regras, o que elas alcançam",
			"app/session":          "a trava da sessão, " + whyUseCase,
			"domain/board":         "as aparências de um lugar: uma lista copiada ofereceria um chão que o servidor não conhece",
			"domain/book":          "as opções do editor das regras da mesa",
			"domain/campaign":      "as regras do nome, da descrição e das regras opcionais",
			"domain/engine":        "quem uma regra da mesa alcança",
			"domain/refusal":       whyRefusal,
			"domain/search":        whySearch,
			"domain/sheet":         "a forma do personagem que senta à mesa",
			"infra/db/sqlcgen":     whyRows,
			"infra/httpio":         whyCause,
			"infra/journal":        whyGesture,
			"serve/web/characters": "a linha de classes do herói, uma só",
			"serve/web/ds":         whyKit,
			"serve/web/routes":     whyRoutes,
			"serve/web/ui":         whyShell,
		},
		instead: insteadOfRawDB,
	},
	"characters": {
		allows: map[string]string{
			"domain/book":      "os rótulos de raça e de origem do cartão",
			"domain/engine":    "só o tipo `*Catalogs`, que a porta repassa",
			"domain/search":    whySearch,
			"domain/sheet":     "a forma da ficha e o `Compute` que dá a Defesa",
			"serve/web/ds":     whyKit,
			"serve/web/routes": whyRoutes,
			"serve/web/ui":     whyShell,
		},
		instead: "Se for o banco: esta cena não grava, então ela precisa de uma PERGUNTA nova na porta.",
	},
	// Hashear senha não é trabalho de quem desenha o formulário: a redefinição acontece no `app/accounts`.
	"door": {allows: map[string]string{
		"app/accounts":     whyUseCase,
		"domain/account":   "o que uma conta aceita: e-mail, senha, a forma do pedido",
		"domain/refusal":   whyRefusal,
		"infra/db/sqlcgen": whyRows,
		"infra/httpio":     whyCause,
		"infra/wire":       "a grafia única do e-mail",
		"serve/web/ds":     whyKit,
		"serve/web/routes": whyRoutes,
		"serve/web/ui":     whyShell,
	}},
	"finder": {
		allows: map[string]string{
			"domain/book":      whyBook,
			"domain/search":    "o casamento e a pontuação dos achados",
			"serve/web/ds":     whyKit,
			"serve/web/routes": whyRoutes,
			"serve/web/ui":     whyShell,
		},
		instead: insteadOfRawCatalog,
	},
	"forge": {
		allows: map[string]string{
			"app/character":    "o nascimento do personagem, " + whyUseCase,
			"domain/book":      whyBook,
			"domain/engine":    "as regras do livro",
			"domain/refusal":   whyRefusal,
			"domain/search":    whySearch,
			"domain/sheet":     "a forma e a construção da ficha",
			"infra/db/dbvalue": whyDBValue,
			"infra/db/sqlcgen": whyRows,
			"infra/httpio":     whyCause,
			"infra/journal":    whyGesture,
			"serve/web/bookui": "o selo que aponta a página do livro",
			"serve/web/ds":     whyKit,
			"serve/web/routes": whyRoutes,
			"serve/web/ui":     whyShell,
		},
		instead: insteadOfRawCatalog,
	},
	// A lista curta é o desenho: o hub não lê o livro nem computa ficha.
	"hub": {allows: map[string]string{
		"app/accounts":     whyUseCase,
		"infra/db/sqlcgen": whyRows,
		"infra/journal":    whyGesture,
		"serve/web/ds":     whyKit,
		"serve/web/routes": whyRoutes,
		"serve/web/ui":     whyShell,
	}},
	"master": {
		allows: map[string]string{
			"domain/book":      whyBook,
			"domain/creature":  "o bloco de criatura, para o verbete virar rascunho",
			"domain/engine":    "as contas do encontro e a rolagem do improviso",
			"domain/search":    "o casamento e a pontuação da busca do acervo",
			"serve/web/bookui": "o desenho do verbete, do elo e do selo de página",
			"serve/web/ds":     whyKit,
			"serve/web/routes": whyRoutes,
			"serve/web/ui":     whyShell,
		},
		instead: insteadOfRawCatalog,
	},
	"reader": {
		allows: map[string]string{
			"serve/web/bookui": "o endereço do livro e a abertura dele",
			"serve/web/ds":     whyKit,
			"serve/web/routes": whyRoutes,
			"serve/web/ui":     whyShell,
		},
		instead: "Se for o `infra/config`: quem lê configuração e serve o ARQUIVO é o hospedeiro; esta cena só desenha a página.",
	},
	"sheetui": {
		allows: map[string]string{
			"app":           "quem pede, que o comando da ficha confere por conta própria (ADR 0017)",
			"app/character": "os gestos da ficha, " + whyUseCase,
			"domain/book":   whyBook,
			// Só o `target_label_rules_test.go` o importa: ele confere que todo alvo de modificador do livro tem
			// rótulo, e o livro tipado não lista os alvos. A produção desta cena lê pelo `book`.
			"domain/catalog":       "só o teste dos rótulos, que varre o catálogo cru de propósito",
			"domain/picture":       "o teto do arquivo e o do recorte, que o diálogo diz e o pedido corta",
			"domain/engine":        "os tipos computados que os painéis desenham",
			"domain/search":        whySearch,
			"domain/sheet":         "a ficha: a forma do dado e as regras dela",
			"infra/db/dbvalue":     whyDBValue,
			"infra/db/sqlcgen":     whyRows,
			"infra/events":         "o barramento, para o fluxo da ficha solta saber que ela mudou",
			"infra/journal":        whyGesture,
			"serve/web/characters": "a linha de classes do herói, uma só",
			"serve/web/ds":         whyKit,
			"serve/web/routes":     whyRoutes,
			"serve/web/ui":         whyShell,
		},
		instead: insteadOfRawDB,
	},
	"specimen": {
		allows: map[string]string{
			"serve/web/ds":     whyKit,
			"serve/web/routes": whyRoutes,
			"serve/web/ui":     whyShell,
		},
		instead: "A folha viva desenha PEÇAS: a pergunta é o que está sendo desenhado aqui que não é peça.",
	},
	"table": {
		allows: map[string]string{
			"app":               "quem pede e as recusas tipadas",
			"app/accounts":      "os presets da mesa do mestre, que são da conta, " + whyUseCase,
			"app/boards":        "os tabuleiros abertos, " + whyUseCase,
			"app/campaign":      "o elenco de NPCs, que é da campanha, " + whyUseCase,
			"app/character":     "a condição marcada pela Mesa grava na ficha, " + whyUseCase,
			"app/combat":        "o ataque, que junta a ficha, a regra e o regime: numa cena, seria regra de combate num handler",
			"app/initiative":    "quem entra na fila, " + whyUseCase,
			"app/rest":          "o descanso e a expiração de escopo, " + whyUseCase,
			"app/session":       "a sessão ao vivo, " + whyUseCase,
			"domain/account":    "a forma do preset, que a mesa desenha e guarda",
			"domain/board":      "o mapa: peça, marcador, terreno, lugar",
			"domain/book":       "o catálogo tipado do bestiário e das condições",
			"domain/creature":   "o bloco de criatura que o NPC edita",
			"domain/engine":     "a medição de área e a ficha computada",
			"domain/picture":    "o teto do arquivo e o do mapa, que o cartão diz e o pedido corta",
			"domain/library":    "as silhuetas prontas, que a peça e a Biblioteca mostram",
			"domain/search":     "a dobra do nome, que a busca da Biblioteca compara no navegador",
			"app/library":       "onde a imagem da conta está em uso, e apagá-la",
			"domain/live":       "a fila, a cena e a presença",
			"domain/markdown":   "as notas do mestre",
			"domain/sheet":      "o agregado da ficha, que dá a Defesa do Grupo",
			"infra/db/dbvalue":  whyDBValue,
			"infra/db/sqlcgen":  whyRows,
			"infra/events":      "o barramento, para o fluxo saber o que houve",
			"infra/journal":     whyGesture,
			"serve/web/bookui":  "o endereço do livro que o bestiário linka",
			"serve/web/ds":      whyKit,
			"serve/web/master":  "o MESMO desenho do bestiário do mestre",
			"serve/web/routes":  whyRoutes,
			"serve/web/sheetui": "o MESMO painel da ficha, embutido",
			"serve/web/ui":      whyShell,
		},
		refuses: map[string]string{
			"database/sql": "Esta cena não monta SQL: as colunas sem consulta no sqlc (`title` e `notes`) são gravadas pelo " +
				"hospedeiro (ver `SaveNotes` na porta).",
		},
		instead: insteadOfRawDB,
	},
}

// NENHUMA CENA IMPORTA O QUE A FRONTEIRA DELA NÃO PERMITE.
//
// O ciclo com o `serve/api` o compilador já recusa. O que este guarda pega é o atalho que compila: a cena que lê o
// `domain/catalog` contornando o `book`, ou pede o banco em vez de uma pergunta na porta. E a pasta nova de
// `serve/web` reprova até alguém escrever a lista dela.
//
// Ele lê os testes da cena também: um teste que alcança o hospedeiro é a mesma porta dos fundos.
func TestNoSceneImportsBeyondItsBoundary(t *testing.T) {
	t.Parallel()
	scenes := filepath.Join("..", "serve", "web")
	entries, err := os.ReadDir(scenes)
	if err != nil {
		t.Fatalf("ler %s: %v", scenes, err)
	}
	present := map[string]bool{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		present[name] = true
		boundary, declared := sceneBoundaries[name]
		if !declared {
			t.Errorf("serve/web/%s não tem fronteira: escreva em `sceneBoundaries` o que ela pode importar, e por quê", name)
			continue
		}
		refuseImportsBeyond(t, filepath.Join(scenes, name), boundary)
	}
	for name, boundary := range sceneBoundaries {
		if !present[name] {
			t.Errorf("serve/web/%s não existe mais: tire a entrada de `sceneBoundaries`", name)
		}
		for path, why := range boundary.allows {
			if why == "" {
				t.Errorf("serve/web/%s permite %s sem dizer por quê", name, path)
			}
		}
	}
}

// refuseImportsBeyond reprova cada import da pasta que a fronteira não permite.
func refuseImportsBeyond(t *testing.T, dir string, boundary sceneBoundary) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("nenhum arquivo .go em %s (%v): o guarda não mediu esta cena", dir, err)
	}
	for _, path := range files {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("ler %s: %v", path, err)
		}
		for _, imp := range file.Imports {
			target := strings.Trim(imp.Path.Value, `"`)
			if reason, refused := boundary.refuses[target]; refused {
				t.Errorf("%s importa %q. %s", path, target, reason)
				continue
			}
			ours, isOurs := strings.CutPrefix(target, "t20engine/")
			if _, allowed := boundary.allows[ours]; !isOurs || allowed {
				continue
			}
			t.Errorf("%s importa %q, fora da fronteira da cena.\n"+
				"Se ela precisa de algo de lá, DECLARE na `Deps` e receba de quem monta: acrescentar o import à lista "+
				"transforma a porta em enfeite.\n%s", path, target, boundary.instead)
		}
	}
}
