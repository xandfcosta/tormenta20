package master

import (
	"maps"

	"t20engine/domain/book"
)

// improvTable é uma tabela em que se rola, inteira: o cartão, a rota e o histórico leem daqui. Tabela nova é um valor
// destes, a entrada dela em `improvTables`, e o lugar do cartão na cena.
type improvTable struct {
	// ID é o pedaço da rota, e Signal é a chave do histórico dela em `table_rolls`.
	ID, Signal string
	Title      string
	// Die é o dado como o botão o diz: "d20".
	Die string
	// Number é o número da tabela no livro, quando tem. Page e Term são a página e o que se grifa nela.
	Number string
	Page   int
	Term   string
	Roll   func() (roll, error)
}

var (
	ideasTable = improvTable{
		ID: "ideias", Signal: "ideas", Title: "Ideias de masmorra", Die: "d20",
		Number: "Tabela 6-2", Page: book.DungeonIdeasPage, Term: "Tabela 6-2", Roll: rollIdea,
	}
	chaseTable = improvTable{
		ID: "perseguicao", Signal: "chase", Title: "Perseguição: evento", Die: "d20",
		Number: "Tabela 6-5", Page: book.ChaseEventsPage, Term: "Tabela 6-5", Roll: rollChase,
	}
	ruinTable = improvTable{
		ID: "ruina", Signal: "ruin", Title: "Ruína nos ermos", Die: "d6",
		Page: book.RuinPage, Term: "Ruína", Roll: rollRuin,
	}
	searchTable = improvTable{
		ID: "desafio", Signal: "search", Title: "Desafio da busca", Die: "2d12",
		Number: "Tabela 6-6", Page: book.SearchChallengesPage, Term: "Tabela 6-6", Roll: rollSearchChallenge,
	}
	chaosTable = improvTable{
		ID: "baralho", Signal: "chaos", Title: "Baralho do Caos: carta", Die: "1d%",
		Page: book.ChaosDeckPage, Term: "Baralho do Caos", Roll: rollChaosCard,
	}
)

var improvTables = []improvTable{ideasTable, chaseTable, ruinTable, searchTable, chaosTable}

// improvTableAt é a tabela da rota `id`.
func improvTableAt(id string) (improvTable, bool) {
	for _, t := range improvTables {
		if t.ID == id {
			return t, true
		}
	}
	return improvTable{}, false
}

// tableRolls são os históricos, um por tabela. São separados porque as tabelas são independentes: rolar ruína não pode
// empurrar o evento de perseguição para fora da tela.
type tableRolls map[string][]roll

func (h tableRolls) of(t improvTable) []roll { return h[t.Signal] }

// with é o histórico com a tabela `t` trocada, e as outras intactas.
func (h tableRolls) with(t improvTable, rolls []roll) tableRolls {
	changed := tableRolls{}
	maps.Copy(changed, h)
	changed[t.Signal] = rolls
	return changed
}
