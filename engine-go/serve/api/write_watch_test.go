package api

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// TODA GRAVAÇÃO QUE A MESA MOSTRA PUBLICA O EVENTO DELA (ALE-639).
//
// O fluxo da Mesa só se redesenha quando um evento avisa (CQRS, decisão do dono): uma gravação sem evento
// deixa a tela de todo mundo parada, sem erro em lugar nenhum. Este detector é o guarda disso, e ele vê o
// que o código FAZ, e não o que ele diz: o gancho de escrita do SQLite (`db.OpenObserved`) anota cada
// linha gravada durante um pedido da bancada (`everyRequest`, em todo pedido aos roteadores), um espião anota cada evento
// publicado, e no fim do pedido toda gravação numa tabela que a Mesa mostra precisa ter o evento do ALVO
// dela — a ficha, a sessão ou a campanha. As violações juntam-se e reprovam a suíte no fim, no `TestMain`,
// com a rota e a tabela.
//
// O TERRENO é a suíte inteira: os pedidos dos testes de cena são os gestos de verdade. Rota que nenhum
// teste exercita não é medida — e é por isso que gesto novo pede teste.
//
// O gancho existe SÓ aqui. O vocabulário da produção continua por ATO (o `infra.md`): o gancho é o
// detector, e não o despertador.

// tableWrite é uma linha gravada, com o alvo que ela toca.
type tableWrite struct {
	table                        string
	character, session, campaign int64
	// anyCharacter: a tabela é da ficha mas não carrega o id dela (os encantos, as doses e as escolhas
	// do item moram pelo `itemId`); qualquer evento de ficha satisfaz.
	anyCharacter bool
}

// writeWatch é o detector de um servidor de teste.
type writeWatch struct {
	mu      sync.Mutex
	columns map[string][]string
	writes  []tableWrite
	unknown map[string]bool
	events  events.Subscription
	// inFlight são os pedidos com a janela aberta, e overlapped diz que houve mais de um ao mesmo tempo
	// desde que o primeiro abriu: aí a gravação e o evento não dizem de quem são, e a janela não é julgada.
	inFlight   int
	overlapped bool
	// unjournaled são as tabelas de projeção que um commit da janela gravou sem fato
	// (ver journal_watch_test.go).
	unjournaled []string
}

var (
	watches          sync.Map // *Server → *writeWatch
	watchViolationsM sync.Mutex
	watchViolations  = map[string]bool{}
)

// unseenTables são as tabelas que a Mesa NÃO mostra, cada uma com o porquê. Tabela nova cai fora desta
// lista e das famílias de `targetOf`, e reprova como "sem classificação" até alguém decidir.
var unseenTables = map[string]string{
	"users":                "a conta: a Mesa mostra o nome do personagem, e não o da conta",
	"password_resets":      "a troca de senha",
	"account_invite_links": "o convite de cadastro",
	"account_invite_uses":  "o convite de cadastro",
	"deleted_accounts":     "a marca da conta apagada",
	"desk_presets":         "os presets da mesa, que só o mestre dono vê e a resposta do gesto já redesenha",
	"pictures":             "os bytes da imagem: o que a Mesa mostra é a de quem a usa, e a ficha publica o evento dela",
	"account_dolls":        "a borda e a altura de uma imagem da conta: quem avisa as mesas que a mostram é o `library.Shelf`",
	"account_pictures":     "as imagens da conta do mestre, que só ele vê e a resposta do gesto já redesenha",
	"goose_db_version":     "as migrações",
	"sqlite_sequence":      "o contador interno do SQLite",
	"facts":                "o diário: quem acorda a Mesa é o evento do gesto, e o fato só se grava junto",
}

// newWriteWatch lê as colunas de cada tabela no banco de `path` antes de o servidor abrir: dentro do
// gancho não se pode consultar o banco.
func newWriteWatch(t *testing.T, path string) *writeWatch {
	t.Helper()
	plain, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatalf("abrir %s para ler as colunas: %v", path, err)
	}
	defer func() { _ = plain.Close() }()
	rows, err := plain.Query(`SELECT m.name, p.name FROM sqlite_master m, pragma_table_info(m.name) p
		WHERE m.type = 'table' ORDER BY m.name, p.cid`)
	if err != nil {
		t.Fatalf("ler as colunas de %s: %v", path, err)
	}
	defer func() { _ = rows.Close() }()
	w := &writeWatch{columns: map[string][]string{}, unknown: map[string]bool{}}
	for rows.Next() {
		var table, column string
		if err := rows.Scan(&table, &column); err != nil {
			t.Fatalf("ler uma coluna: %v", err)
		}
		w.columns[table] = append(w.columns[table], column)
	}
	return w
}

// observe pendura os ganchos numa conexão do pool. A linha gravada fica PENDENTE na conexão até a
// transação dela fechar: o commit a conta, e o rollback a esquece — o ritual que falha e desfaz a cobrança
// gravou e voltou atrás, e não mudou nada que a Mesa mostre. O ponto de retorno desfeito esquece o que se
// gravou depois dele, pela mesma razão (ver savepoint_watch_test.go).
func (w *writeWatch) observe(conn sqlite.HookRegisterer) {
	var txLog connectionLog
	conn.RegisterPreUpdateHook(func(data sqlite.SQLitePreUpdateData) {
		// A TABELA TEMPORÁRIA não é do app: é por ela que chega o aviso do ponto de retorno (ver
		// savepoint_watch_test.go).
		if data.DatabaseName == "temp" {
			// O `New` escreve no próprio elemento da fatia, e não através de um ponteiro passado nele.
			step := make([]any, 1)
			if data.TableName == savepointMarks && data.Op == sqlite3.SQLITE_INSERT && data.New(step...) == nil {
				if value, ok := step[0].(int64); ok {
					txLog.step(journal.SavepointStep(value))
				}
			}
			return
		}
		columns := w.columns[data.TableName]
		values := make([]any, len(columns))
		if data.Op == sqlite3.SQLITE_DELETE {
			_ = data.Old(values...)
		} else {
			_ = data.New(values...)
		}
		// A REGRAVAÇÃO IGUAL não é mudança: o `UPDATE` que põe na linha o que ela já tinha não muda nada que
		// a Mesa mostre, e não deve evento a ninguém.
		var before []any
		if data.Op == sqlite3.SQLITE_UPDATE {
			before = make([]any, len(columns))
			_ = data.Old(before...)
			if reflect.DeepEqual(before, values) {
				return
			}
		}
		txLog.rows = append(txLog.rows, observedRow{
			table: data.TableName, columns: columns, before: before, values: values,
			died: data.Op == sqlite3.SQLITE_DELETE,
		})
	})
	conn.RegisterCommitHook(func() int32 {
		var pending []tableWrite
		var commit unjournaledCommit
		unknown := map[string]bool{}
		for _, row := range txLog.rows {
			commit.see(row.table, row.columns, row.before, row.values, row.died)
			ids := map[string]int64{}
			for i, column := range row.columns {
				if id, ok := row.values[i].(int64); ok {
					ids[column] = id
				}
			}
			write, seen := targetOf(row.table, ids, row.columns)
			switch {
			case !seen:
			case write.table == "":
				unknown[row.table] = true
			default:
				pending = append(pending, write)
			}
		}
		txLog = connectionLog{}
		w.mu.Lock()
		defer w.mu.Unlock()
		if w.inFlight > 0 {
			w.writes = append(w.writes, pending...)
			w.unjournaled = append(w.unjournaled, commit.unjournaled()...)
			for table := range unknown {
				w.unknown[table] = true
			}
		}
		return 0
	})
	conn.RegisterRollbackHook(func() { txLog = connectionLog{} })
}

// targetOf diz que alvo a linha gravada toca. `seen` falso é a tabela que a Mesa não mostra; `seen`
// verdadeiro com tabela vazia é a tabela que ninguém classificou.
func targetOf(table string, row map[string]int64, columns []string) (tableWrite, bool) {
	if _, unseen := unseenTables[table]; unseen {
		return tableWrite{}, false
	}
	has := func(c string) bool {
		for _, column := range columns {
			if column == c {
				return true
			}
		}
		return false
	}
	switch {
	case table == "characters":
		return tableWrite{table: table, character: row["id"]}, true
	// Os aprimoramentos e o catalisador da conjuração e as cargas da magia pendem do efeito ativo, e mudam com a ficha dele.
	case strings.HasPrefix(table, "character_") || table == "active_effects" ||
		table == "effect_cast_augments" || table == "effect_cast_catalysts" ||
		table == "effect_charges" || table == "effect_partners":
		if has("characterId") {
			return tableWrite{table: table, character: row["characterId"]}, true
		}
		return tableWrite{table: table, anyCharacter: true}, true
	case table == "sessions":
		return tableWrite{table: table, session: row["id"]}, true
	case table == "open_boards":
		return tableWrite{table: table, session: row["sessionId"]}, true
	case table == "campaigns":
		return tableWrite{table: table, campaign: row["id"]}, true
	case strings.HasPrefix(table, "campaign_"):
		return tableWrite{table: table, campaign: row["campaignId"]}, true
	}
	return tableWrite{}, true
}

// everyRequest é o middleware que os roteadores da bancada penduram (`Server.watchRequests`): cada
// pedido abre a janela e a fecha, venha ele do `f.requests`, do `f.posts` ou de um teste que chama o
// roteador direto. Ficar no ROTEADOR, e não num helper da bancada, é o que o impede de ficar cego para o
// próximo teste que chamar o roteador por fora — foi assim que o `Seat` gravou sem evento (ALE-645).
//
// O FLUXO LONGO fica de fora: ele fica aberto enquanto a tela estiver, e a janela dele engoliria o que os
// pedidos de outros gestos gravam ao mesmo tempo. Ele só lê.
//
// A janela é UMA por servidor. Dois pedidos ao mesmo tempo (o `TestSimultaneousJoinsCreateOneMember`) se atropelam: o
// segundo `begin` esquece o que o primeiro gravou, e o detector deixa de ver, sem acusar à toa.
func (w *writeWatch) everyRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if liveStreamPath(r.URL.Path) {
			next.ServeHTTP(rw, r)
			return
		}
		w.begin()
		next.ServeHTTP(rw, r.WithContext(journal.WithSavepointObserver(r.Context(), w.markSavepoint)))
		unannounced, unjournaled := w.check(r.Method, r.URL.Path)
		for _, violation := range unannounced {
			recordViolation(violation)
		}
		for _, violation := range unjournaled {
			recordJournalViolation(violation)
		}
	})
}

// liveStreamPath diz se o endereço é de um fluxo que fica aberto: o da Mesa, o da tela da mesa e o da
// ficha solta.
func liveStreamPath(path string) bool {
	return strings.HasSuffix(path, "/fluxo") || strings.HasSuffix(path, "/ao-vivo")
}

// begin abre a janela de um pedido. O primeiro em voo esquece o que veio antes, de outro pedido ou de
// trabalho de fundo; o segundo marca a sobreposição, e nenhum dos dois será julgado.
func (w *writeWatch) begin() {
	w.mu.Lock()
	w.inFlight++
	alone := w.inFlight == 1
	if alone {
		w.writes, w.unjournaled, w.overlapped = nil, nil, false
	} else {
		w.overlapped = true
	}
	w.mu.Unlock()
	if alone {
		w.drain()
	}
}

func (w *writeWatch) drain() []events.Target {
	var targets []events.Target
	for {
		select {
		case ev := <-w.events.C:
			targets = append(targets, ev.Target())
		default:
			return targets
		}
	}
}

// numberInPath troca os ids do endereço por `{n}`, para a mesma rota contar uma vez. Os ids da regra e da
// melhoria da mesa são o RELÓGIO em base 36 depois do prefixo, e casam pelo prefixo: casar pelo começo do
// relógio (já foi `dmv`) deixava de casar quando ele virava, e a mesma rota passava a contar uma vez por id.
var numberInPath = regexp.MustCompile(`/(\d+|[0-9a-f]{8}-[0-9a-f-]{27}|(?:regra|melhoria-da-mesa)-[0-9a-z]+)(/|$)`)

// check fecha a janela e devolve o que gravou sem avisar e, à parte, a projeção gravada sem fato (ver
// journal_watch_test.go): cada guarda tem a própria linha de base.
func (w *writeWatch) check(method, path string) (unannounced, unjournaled []string) {
	published := w.drain()
	w.mu.Lock()
	w.inFlight--
	// A JANELA SOBREPOSTA NÃO SE JULGA: com dois pedidos em voo, o `begin` e o `check` de um consomem a
	// gravação e o evento do outro, e acusar seria pôr a gravação de um na rota do outro. A rota não
	// perde cobertura por isso: os mesmos gestos passam em série pelos outros testes.
	if w.overlapped {
		if w.inFlight == 0 {
			w.writes, w.unknown, w.unjournaled = nil, map[string]bool{}, nil
		}
		w.mu.Unlock()
		return nil, nil
	}
	writes, unknown, projections := w.writes, w.unknown, w.unjournaled
	w.writes, w.unknown, w.unjournaled = nil, map[string]bool{}, nil
	w.mu.Unlock()
	var violations []string
	route := method + " " + numberInPath.ReplaceAllString(numberInPath.ReplaceAllString(strings.SplitN(path, "?", 2)[0], "/{id}$2"), "/{id}$2")
	for table := range unknown {
		violations = append(violations, fmt.Sprintf("%s grava em %s, que ninguém classificou: ponha-a em `unseenTables` "+
			"(com o porquê) ou numa família de `targetOf`", route, table))
	}
	for _, write := range writes {
		if announced(write, published) {
			continue
		}
		violations = append(violations, fmt.Sprintf("%s grava em %s sem publicar o evento do alvo dela (%s; publicou %s)",
			route, write.table, write.describe(), describeTargets(published)))
	}
	return violations, unjournaledViolations(route, projections)
}

func (w tableWrite) describe() string {
	switch {
	case w.character != 0:
		return fmt.Sprintf("ficha %d", w.character)
	case w.anyCharacter:
		return "alguma ficha"
	case w.session != 0:
		return fmt.Sprintf("sessão %d", w.session)
	default:
		return fmt.Sprintf("campanha %d", w.campaign)
	}
}

func announced(write tableWrite, published []events.Target) bool {
	for _, target := range published {
		switch {
		case write.anyCharacter && target.CharacterID != 0:
			return true
		case write.character != 0 && target.CharacterID == write.character:
			return true
		case write.session != 0 && target.SessionID == write.session:
			return true
		case write.campaign != 0 && target.CampaignID == write.campaign:
			return true
		}
	}
	return false
}

func recordViolation(v string) {
	watchViolationsM.Lock()
	watchViolations[v] = true
	watchViolationsM.Unlock()
}

// writeWatchBaseline é a DÍVIDA: os pares "rota grava em tabela" que ainda gravam sem evento. A linha de
// base só encolhe — par novo reprova, e par da lista que deixou de violar também, para sair dela.
const writeWatchBaseline = "testdata/write_watch_baseline.txt"

// violationKey é a violação sem o detalhe entre parênteses: a rota e a tabela.
func violationKey(v string) string {
	key := strings.SplitN(v, " sem publicar", 2)[0]
	return strings.SplitN(key, ", que ninguém classificou", 2)[0]
}

// reportWriteWatch reprova a suíte com a lista das gravações sem evento. Chamada pelo `TestMain`, depois
// de todos os testes: um teste no meio da fila não veria os que vêm depois dele.
func reportWriteWatch(code int) int {
	watchViolationsM.Lock()
	defer watchViolationsM.Unlock()
	return judgeBaseline(code, watchViolations, violationKey, writeWatchBaseline,
		"TestEveryWriteTheTableShowsPublishesItsEvent",
		"gravações que a Mesa mostra não publicaram o evento delas, e a tela de quem está "+
			"na Mesa ficaria parada (ver o cabeçalho de write_watch_test.go)")
}

// judgeBaseline confronta as violações de uma rodada com a linha de base de um guarda: reprova a violação
// NOVA e a linha da base que deixou de violar, porque a base só encolhe. A função da chave tira da violação
// o detalhe que muda de rodada para rodada, e a chave é o que a base guarda.
//
// A suíte FILTRADA (`-run`) não exercita tudo: ela não pode dizer que um par da base saiu. Só a rodada
// inteira julga a linha de base.
func judgeBaseline(code int, violations map[string]bool, keyOf func(string) string, path, test, freshMeaning string) int {
	if filtered() {
		return code
	}
	baseline := map[string]bool{}
	if raw, err := os.ReadFile(path); err == nil {
		for _, line := range strings.Split(string(raw), "\n") {
			if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
				baseline[line] = true
			}
		}
	}
	var fresh, stale []string
	violated := map[string]bool{}
	for v := range violations {
		key := keyOf(v)
		violated[key] = true
		if !baseline[key] {
			fresh = append(fresh, v)
		}
	}
	for key := range baseline {
		if !violated[key] {
			stale = append(stale, key)
		}
	}
	if len(fresh) == 0 && len(stale) == 0 {
		return code
	}
	sort.Strings(fresh)
	sort.Strings(stale)
	fmt.Fprintf(os.Stderr, "\n--- FAIL: %s\n", test)
	if len(fresh) > 0 {
		fmt.Fprintf(os.Stderr, "    %d %s:\n", len(fresh), freshMeaning)
		for _, v := range fresh {
			fmt.Fprintf(os.Stderr, "    %s\n", v)
		}
	}
	if len(stale) > 0 {
		fmt.Fprintf(os.Stderr, "    %d linhas de %s deixaram de violar: tire-as de lá (a base só encolhe):\n",
			len(stale), path)
		for _, v := range stale {
			fmt.Fprintf(os.Stderr, "    %s\n", v)
		}
	}
	return 1
}

// filtered diz se a suíte rodou com `-run`: aí ela não exercita o terreno inteiro.
func filtered() bool {
	for _, arg := range os.Args {
		if strings.HasPrefix(arg, "-test.run") {
			return true
		}
	}
	return false
}

// watchOf é o detector do servidor de teste, ou nil para o servidor montado sem ele.
func watchOf(s *Server) *writeWatch {
	if w, ok := watches.Load(s); ok {
		return w.(*writeWatch)
	}
	return nil
}

func describeTargets(targets []events.Target) string {
	if len(targets) == 0 {
		return "nada"
	}
	parts := make([]string, 0, len(targets))
	for _, t := range targets {
		parts = append(parts, fmt.Sprintf("{sessão %d ficha %d campanha %d}", t.SessionID, t.CharacterID, t.CampaignID))
	}
	return strings.Join(parts, " ")
}

// O DETECTOR acusa o que veio medir: a gravação na ficha sem o evento dela, e só ela. Sem esta prova, o
// verde da suíte inteira podia ser o de um gancho que nunca disparou.
func TestEveryWriteTheTableShowsPublishesItsEvent(t *testing.T) {
	f := newSceneFixture(t)
	watch := watchOf(f.s)
	write := func() {
		t.Helper()
		if _, err := f.s.pools.Writes.Exec("UPDATE characters SET name = name || '!' WHERE id = ?", f.charID); err != nil {
			t.Fatalf("gravar a ficha %d: %v", f.charID, err)
		}
	}

	watch.begin()
	write()
	if got, _ := watch.check("POST", "/sonda"); len(got) != 1 || !strings.Contains(got[0], "grava em characters") {
		t.Errorf("a ficha gravada sem evento deu %q; o detector devia acusá-la", got)
	}

	watch.begin()
	write()
	f.s.bus.Publish(events.CharacterChanged{CharacterID: f.charID})
	if got, _ := watch.check("POST", "/sonda"); len(got) != 0 {
		t.Errorf("a ficha gravada COM o evento dela foi acusada: %q", got)
	}

	// Dois pedidos ao mesmo tempo: a gravação pode ser do outro, que ainda vai publicar.
	watch.begin()
	watch.begin()
	write()
	if got, _ := watch.check("POST", "/sonda"); len(got) != 0 {
		t.Errorf("a janela que se sobrepôs a outra foi julgada, e a gravação pode ser da outra: %q", got)
	}
	if got, _ := watch.check("POST", "/sonda"); len(got) != 0 {
		t.Errorf("a última janela de uma sobreposição foi julgada: %q", got)
	}

	// Acabada a sobreposição, o pedido sozinho volta a ser julgado.
	watch.begin()
	write()
	if got, _ := watch.check("POST", "/sonda"); len(got) != 1 {
		t.Errorf("depois da sobreposição, a ficha gravada sem evento deu %q; o detector devia acusá-la", got)
	}
}
