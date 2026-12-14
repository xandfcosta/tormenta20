package api

import (
	"fmt"
	"reflect"
	"sync"
	"testing"

	"t20engine/infra/db"
)

// TODA GRAVAÇÃO NA PROJEÇÃO ENTRA NO MESMO COMMIT QUE O FATO QUE A EXPLICA.
//
// O diário só refaz uma linha do tempo se TODA mudança dela tiver virado fato
// (ver "projeção" no GLOSSARY.md). Este guarda pendura no detector de gravação
// (`writeWatch.observe`) e julga o COMMIT, e não o pedido: um fato gravado num
// commit e a projeção em outro dão uma linha do tempo que mente entre os dois.
//
// O QUE ELE COBRE HOJE é o `journaledProjections`, e cresce a cada fatia do
// event sourcing. A linha de base são os pedidos que ainda gravam a projeção
// sem fato — os gestos que ainda não falam em fatos —, e ela só encolhe.

// journaledProjection é a coluna que é projeção do diário numa tabela (vazia: a linha inteira), e se a linha
// NASCER ou MORRER também pede fato.
type journaledProjection struct {
	column          string
	birthsAndDeaths bool
}

// journaledProjections são as projeções do diário, por tabela.
//
// A sessão NASCE sem fato, porque a gênese dela é preguiçosa, e a que é apagada leva os fatos na cascata: só a
// regravação conta. A aba do tabuleiro, não: abrir é a gênese da linha do tempo dela, e fechar é o fato que a
// encerra.
var journaledProjections = map[string]journaledProjection{
	"sessions":    {column: "runtimeState"},
	"open_boards": {column: "state", birthsAndDeaths: true},
}

// sheetProjection é a FICHA, que não é um JSON numa coluna: são as linhas de várias tabelas, e qualquer
// coluna delas, nascendo ou morrendo, muda o herói. A ficha nova grava a gênese ao nascer, como a aba.
var sheetProjection = journaledProjection{birthsAndDeaths: true}

// projectionOf é a projeção do diário numa tabela. A ficha é a regra do `db.IsSheetTable`, a mesma que dá
// os gatilhos às tabelas dela.
func projectionOf(table string) (journaledProjection, bool) {
	if projection, journaled := journaledProjections[table]; journaled {
		return projection, true
	}
	if db.IsSheetTable(table) {
		return sheetProjection, true
	}
	return journaledProjection{}, false
}

// projectionChanged diz se a linha gravada mudou uma projeção do diário. `before` nulo é a linha que nasceu ou
// morreu.
func projectionChanged(table string, columns []string, before, after []any) bool {
	projection, journaled := projectionOf(table)
	if !journaled {
		return false
	}
	if before == nil {
		return projection.birthsAndDeaths
	}
	// A LINHA INTEIRA é a projeção: a regravação igual já não chega aqui (o gancho a descarta).
	if projection.column == "" {
		return true
	}
	for i, name := range columns {
		if name == projection.column {
			return !reflect.DeepEqual(before[i], after[i])
		}
	}
	return false
}

// unjournaledCommit acumula, numa conexão, se o commit em curso gravou
// projeção e se gravou fato.
//
// O HERÓI APAGADO leva a linha do tempo dele na cascata, como a sessão apagada: o commit cuja ficha só MORRE,
// e morre junto de um herói, não deve fato. Basta uma linha da ficha que nasce ou muda para ele dever de novo.
type unjournaledCommit struct {
	projections map[string]bool
	fact        bool
	heroDied    bool
	sheetLives  bool
}

func (c *unjournaledCommit) see(table string, columns []string, before, after []any, died bool) {
	if table == "facts" {
		c.fact = true
	}
	if db.IsSheetTable(table) {
		c.heroDied = c.heroDied || (died && table == "characters")
		c.sheetLives = c.sheetLives || !died
	}
	if projectionChanged(table, columns, before, after) {
		if c.projections == nil {
			c.projections = map[string]bool{}
		}
		c.projections[table] = true
	}
}

// unjournaled é o que o commit gravou na projeção sem fato.
func (c *unjournaledCommit) unjournaled() []string {
	if c.fact {
		return nil
	}
	heroGone := c.heroDied && !c.sheetLives
	var tables []string
	for table := range c.projections {
		if heroGone && db.IsSheetTable(table) {
			continue
		}
		tables = append(tables, table)
	}
	return tables
}

var (
	journalViolationsM sync.Mutex
	journalViolations  = map[string]bool{}
)

// unjournaledViolations são as violações de um pedido, uma por tabela.
func unjournaledViolations(route string, tables []string) []string {
	seen := map[string]bool{}
	var violations []string
	for _, table := range tables {
		if seen[table] {
			continue
		}
		seen[table] = true
		violations = append(violations, fmt.Sprintf("%s grava %s.%s sem um fato no mesmo commit",
			route, table, columnOrRow(table)))
	}
	return violations
}

func recordJournalViolation(v string) {
	journalViolationsM.Lock()
	journalViolations[v] = true
	journalViolationsM.Unlock()
}

// journalBaseline é a DÍVIDA do event sourcing: os pedidos que ainda gravam a
// projeção sem o fato. Só encolhe, e a branch entra na `main` com ela vazia.
const journalBaseline = "testdata/journal_baseline.txt"

// reportJournalWatch reprova a suíte com o que gravou a projeção sem fato, pelo mesmo juiz do
// `reportWriteWatch`. A violação já é a chave: ela não leva detalhe que mude de rodada para rodada.
func reportJournalWatch(code int) int {
	journalViolationsM.Lock()
	defer journalViolationsM.Unlock()
	return judgeBaseline(code, journalViolations, func(v string) string { return v }, journalBaseline,
		"TestEveryProjectionWriteCommitsWithItsFact",
		"pedidos gravaram a projeção sem o fato no mesmo commit, e a linha do tempo deixaria de "+
			"refazer a sessão (ver o cabeçalho de journal_watch_test.go)")
}

// O GUARDA acusa o que veio medir: a projeção gravada sem fato, e a gravada com
// o fato em OUTRO commit. Sem esta prova, o verde da suíte podia ser o de um
// gancho que nunca disparou.
func TestEveryProjectionWriteCommitsWithItsFact(t *testing.T) {
	f := newSceneFixture(t)
	watch := watchOf(f.s)
	sessionID := f.sessionID
	project := `UPDATE sessions SET runtimeState = json_set(runtimeState, '$.round', json_extract(runtimeState, '$.round') + 1) WHERE id = ?`
	fact := `INSERT INTO facts (timeline, position, kind, payload, recordedAt, sessionId)
		VALUES ('session/' || ?1, (SELECT COALESCE(MAX(position), 0) + 1 FROM facts WHERE timeline = 'session/' || ?1), 'sonda', '{}', '2026-12-14', ?1)`

	watch.begin()
	if _, err := f.s.db.Exec(project, sessionID); err != nil {
		t.Fatalf("gravar a sessão: %v", err)
	}
	if _, got := watch.check("POST", "/sonda"); len(got) == 0 {
		t.Errorf("a sessão gravada sem fato deu %q; o guarda devia acusá-la", got)
	}

	watch.begin()
	if _, err := f.s.db.Exec(fact, sessionID); err != nil {
		t.Fatalf("gravar o fato: %v", err)
	}
	if _, err := f.s.db.Exec(project, sessionID); err != nil {
		t.Fatalf("gravar a sessão: %v", err)
	}
	if _, got := watch.check("POST", "/sonda"); len(got) == 0 {
		t.Errorf("o fato e a sessão em commits SEPARADOS deram %q; o guarda devia acusar a sessão", got)
	}

	watch.begin()
	if _, err := f.s.db.Exec(`INSERT INTO open_boards (sessionId, boardId, state, openSeq, updatedAt)
		VALUES (?, 'sonda', '{}', 99, '2026-12-14')`, sessionID); err != nil {
		t.Fatalf("abrir a aba: %v", err)
	}
	if _, got := watch.check("POST", "/sonda"); len(got) == 0 {
		t.Errorf("a aba aberta sem fato deu %q; o guarda devia acusá-la", got)
	}
	watch.begin()
	if _, err := f.s.db.Exec(`DELETE FROM open_boards WHERE sessionId = ? AND boardId = 'sonda'`, sessionID); err != nil {
		t.Fatalf("fechar a aba: %v", err)
	}
	if _, got := watch.check("POST", "/sonda"); len(got) == 0 {
		t.Errorf("a aba fechada sem fato deu %q; o guarda devia acusá-la", got)
	}

	watch.begin()
	tx, err := f.s.db.Begin()
	if err != nil {
		t.Fatalf("abrir a transação: %v", err)
	}
	if _, err := tx.Exec(fact, sessionID); err != nil {
		t.Fatalf("gravar o fato: %v", err)
	}
	if _, err := tx.Exec(project, sessionID); err != nil {
		t.Fatalf("gravar a sessão: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("fechar a transação: %v", err)
	}
	if _, got := watch.check("POST", "/sonda"); len(got) != 0 {
		t.Errorf("o fato e a sessão no MESMO commit foram acusados: %q", got)
	}
}

// columnOrRow é o que a violação diz que foi gravado: a coluna da projeção, ou a linha da ficha.
func columnOrRow(table string) string {
	if projection, _ := projectionOf(table); projection.column != "" {
		return projection.column
	}
	return "linha"
}
