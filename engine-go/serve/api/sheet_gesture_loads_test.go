package api

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"modernc.org/sqlite"

	"t20engine/infra/db"
)

// QUANTAS VEZES O GESTO MONTA A FICHA. Montar a ficha é o que há de caro num toque, e uma carga repetida não quebra tela
// nenhuma: o gesto só fica mais lento, com a suíte verde. O teste conta, e não cronometra, porque o tempo varia de máquina
// para máquina.
//
// Cobre os gestos mais usados, e não todos. Não vê a carga que continua sendo uma e ficou mais lenta.
func TestTheSheetGesturesDoNotLoadTheSheetMoreTimes(t *testing.T) {
	f := newSceneFixture(t)
	sword := itemSemeia(t, f, f.charID, "adaga", "Adaga", "")
	learned := f.requests(t, f.player, http.MethodPost, fmt.Sprintf("/personagens/%d/magias/aprende/luz", f.charID), "")
	if refusal := sceneRefusal(learned.Body.String()); refusal != "" {
		t.Fatalf("aprender a magia foi recusado: %s", refusal)
	}
	counted, loads := countingSheetLoads(t, f)

	for _, gesture := range []struct{ name, path string }{
		{"mudar os PV", "/vitais/pv/-1"},
		{"mudar os PM", "/vitais/pm/-1"},
		{"ligar uma condição", "/efeitos/condicao/caido"},
		{"desligar uma condição", "/efeitos/condicao/caido"},
		{"equipar um item", fmt.Sprintf("/itens/%d/equipa/wielded", sword)},
		{"guardar um item", fmt.Sprintf("/itens/%d/guarda", sword)},
		{"remover um item", fmt.Sprintf("/itens/%d/remover", sword)},
		{"conjurar uma magia", "/magias/conjura/luz"},
	} {
		before := factsOf(t, f)
		loads.Store(0)
		rec := counted.requests(t, f.player, http.MethodPost, fmt.Sprintf("/personagens/%d%s", f.charID, gesture.path), "")
		got := loads.Load()
		if rec.Code != http.StatusOK || factsOf(t, f) == before {
			t.Fatalf("%s não aconteceu (status %d), e a contagem dele não vale", gesture.name, rec.Code)
		}
		if got == 0 {
			t.Fatalf("%s não montou a ficha nenhuma vez: a consulta que conta as cargas (%s) mudou de nome ou de lugar",
				gesture.name, sheetLoadQuery)
		}
		if got > mostSheetLoads {
			t.Errorf("%s monta a ficha %d vezes, e o máximo é %d: passe adiante a ficha já montada em vez de carregar outra",
				gesture.name, got, mostSheetLoads)
		}
	}
}

// mostSheetLoads é uma montagem para DECIDIR o comando, dentro da transação, e outra para DESENHAR a tela com o que ficou
// gravado.
const mostSheetLoads = 2

// sheetLoadQuery é a consulta que toda montagem faz uma vez, pelas tabelas ou pela linha do tempo (`campaignOfTheSheet`).
const sheetLoadQuery = "-- name: ListIgnoredRulesForCharacter "

// countingSheetLoads é a mesma mesa por um segundo servidor, cujas conexões contam as montagens da ficha. O contador mora
// na conexão, e não na produção, e por isso vê também a carga de dentro da transação do comando.
func countingSheetLoads(t *testing.T, f sceneFixture) (sceneFixture, *atomic.Int64) {
	t.Helper()
	loads := &atomic.Int64{}
	open := func(pragmas string) *sql.DB {
		connector, err := sqlite.NewConnector("file:" + f.s.cfg.DatabasePath + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)" + pragmas)
		if err != nil {
			t.Fatalf("abrir o banco que conta as cargas: %v", err)
		}
		pool := sql.OpenDB(loadCountingConnector{connector, loads})
		t.Cleanup(func() { _ = pool.Close() })
		return pool
	}
	pools := db.Pools{Writes: open("&_pragma=synchronous(0)&_txlock=immediate"), Reads: open("&_pragma=query_only(1)")}
	f.s = NewServer(f.s.cfg, pools, primedCatalogs(t))
	return f, loads
}

type loadCountingConnector struct {
	driver.Connector
	loads *atomic.Int64
}

func (c loadCountingConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return loadCountingConn{conn.(sqliteConn), c.loads}, nil
}

// sqliteConn é o que o `database/sql` pede da conexão do SQLite, para o invólucro não esconder nada dele.
type sqliteConn interface {
	driver.Conn
	driver.ConnBeginTx
	driver.ConnPrepareContext
	driver.ExecerContext
	driver.QueryerContext
	driver.SessionResetter
	driver.Validator
}

type loadCountingConn struct {
	sqliteConn
	loads *atomic.Int64
}

func (c loadCountingConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if strings.HasPrefix(query, sheetLoadQuery) {
		c.loads.Add(1)
	}
	return c.sqliteConn.QueryContext(ctx, query, args)
}

// factsOf conta os fatos gravados: gesto recusado responde 200 e não grava nenhum.
func factsOf(t *testing.T, f sceneFixture) (facts int) {
	t.Helper()
	if err := f.s.pools.Reads.QueryRow("SELECT COUNT(*) FROM facts").Scan(&facts); err != nil {
		t.Fatalf("contar os fatos: %v", err)
	}
	return facts
}
