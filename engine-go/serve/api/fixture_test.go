package api

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"t20engine/app/character"
	"t20engine/app/session"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
	"t20engine/infra/events"
	"t20engine/infra/journal"

	"t20engine/infra/db/sqlcgen"
)

// A BANCADA HTTP do `api`, lida por dezenas de arquivos de teste.
//
// Ela fica no pacote e não num `testdb` irmão porque o tipo `api.Server` a
// prende aqui: um pacote de bancada que o importasse seria importado de volta
// pelos testes dele, que é o ciclo que a divisão existe para evitar.

// fixtureWrites é o caderno do pool de ESCRITA, para a bancada montar o cenário e conferir o que ficou gravado:
// montar o cenário não é comando, e o servidor só guarda o caderno do pool de leitura, que recusa gravar.
func (s *Server) fixtureWrites() *sqlcgen.Queries { return sqlcgen.New(s.pools.Writes) }

type sceneFixture struct {
	s          *Server
	gm         int64
	player     int64
	campaignID int64
	sessionID  int64
	charID     int64
}

// A mesa do app: mestre, um jogador com PC de nível 8 COM a perícia Iniciativa
// (sem ela o bônus cai em zero e o teste do d20 nasce vácuo), e um NPC para o
// mestre esconder.
func newSceneFixture(t *testing.T) sceneFixture {
	t.Helper()
	s := newTestServer(t)
	gm := seedUser(t, s, "mestre@t.com")
	player := seedUser(t, s, "jogador@t.com")
	campaignID := seedCampaign(t, s, gm)
	sessionID := seedSession(t, s, campaignID)
	charID := seedCharacterAtLevel(t, s, player, "Arcanista", "Arcanista", 8, 10, 5)
	seedMember(t, s, campaignID, charID)
	if _, err := s.fixtureWrites().CreateExpertise(context.Background(), sqlcgen.CreateExpertiseParams{
		Characterid: charID, Name: "Iniciativa", Attribute: "dexterity", Trained: 0, Custom: 0,
	}); err != nil {
		t.Fatalf("semear perícia: %v", err)
	}
	restartTimelineOf(t, s, charID)
	return sceneFixture{s: s, gm: gm, player: player, campaignID: campaignID, sessionID: sessionID, charID: charID}
}

// token assina um JWT do usuário — o mesmo caminho do `authed` da casa.
func (f sceneFixture) token(t *testing.T, userID int64) string {
	t.Helper()
	user, err := f.s.fixtureWrites().ActiveUserByID(context.Background(), userID)
	if err != nil {
		t.Fatalf("usuário %d não existe: %v", userID, err)
	}
	tok, err := f.s.accountReads().SignSession(user)
	if err != nil {
		t.Fatalf("assinar token: %v", err)
	}
	return tok
}

// pede manda uma requisição autenticada pelo MesaRouter — que é outro roteador
// que o `Router()` da API, e por isso o `authed` da casa não serve.
func (f sceneFixture) requests(t *testing.T, userID int64, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+f.token(t, userID))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	f.s.WebRouter().ServeHTTP(rec, req)
	return rec
}

func (f sceneFixture) tableUrl() string {
	return "/campanhas/" + strconv.FormatInt(f.campaignID, 10) +
		"/sessoes/" + strconv.FormatInt(f.sessionID, 10)
}

// posta manda a escrita por um servidor HTTP DE VERDADE, e não pelo par
// `httptest.NewRequest` + recorder.
//
// Isso não é preciosismo: o SDK do Datastar fecha o corpo do pedido ao criar o
// gerador SSE, então `ReadSignals` depois do `NewSSE` falha com "body already
// closed" — e o par de teste NÃO reproduz esse ciclo de vida. A ordem trocada
// passou verde na suíte inteira e quebrou toda escrita no servidor real; o
// defeito apareceu com um curl, não com um teste. Este helper existe para que
// não apareça assim de novo.
func (f sceneFixture) posts(t *testing.T, userID int64, path, body string) string {
	t.Helper()
	srv := httptest.NewServer(f.s.WebRouter())
	defer srv.Close()

	req, err := http.NewRequest(http.MethodPost, srv.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatalf("montar pedido: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+f.token(t, userID))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("postar: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	read, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("ler resposta: %v", err)
	}
	return string(read)
}

// cena põe a sessão em cena com um ogro de PV OCULTOS e o PC do jogador.
func (f sceneFixture) scene(t *testing.T) {
	t.Helper()
	hidden := true
	pv, pvMax := int64(12), int64(130)
	if _, err := opensTheSceneIn(context.Background(), f.s.sessions, f.sessionID, live.SceneAction); err != nil {
		t.Fatalf("iniciar cena: %v", err)
	}
	if _, err := f.s.sessions.JoinQueue(context.Background(), f.sessionID, live.InitiativeEntry{
		Label: "Ogro cansado", Initiative: 19, Type: "npc",
		HpHidden: &hidden, HpCurrent: &pv, HpMax: &pvMax,
	}); err != nil {
		t.Fatalf("semear ogro: %v", err)
	}
	if _, err := f.s.sessions.JoinQueue(context.Background(), f.sessionID, live.InitiativeEntry{
		Label: "Arcanista", Initiative: 12, Type: "character", CharacterID: &f.charID,
	}); err != nil {
		t.Fatalf("semear PC: %v", err)
	}
}

// seedClasse põe uma classe na ficha, e ela é a bancada de SEIS arquivos — por
// isso mora aqui. Ajudante compartilhado hospedado no arquivo de UM caso só
// aparece quando esse caso morre.
// seedPowerChoices grava os poderes e as escolhas pela escrita das escolhas da decisão, sem a conferência do
// gesto: a bancada monta fichas que um gesto sozinho não monta.
func seedPowerChoices(t *testing.T, s *Server, id int64, powers, choices string) {
	t.Helper()
	if err := s.gestureTx.Do(context.Background(), "semear os poderes", choicesWritten(s, id, sheet.ChoiceWrite{
		ClassPowers: &powers, PowerChoices: &choices,
	})); err != nil {
		t.Fatalf("semear os poderes da ficha %d: %v", id, err)
	}
}

// choicesWritten escreve as escolhas `write` na ficha, dentro da transação do gesto que a bancada abriu
// (`sheet.Decision.WriteChoices`).
func choicesWritten(s *Server, id int64, write sheet.ChoiceWrite) func(context.Context) error {
	return sheetDecided(s, id, func(d *sheet.Decision, _ *sheet.CharacterDTO) error { return d.WriteChoices(write) })
}

// sheetDecided decide sobre a ficha `id` refeita e grava a decisão, dentro da transação do gesto que a bancada
// abriu: é o caminho do comando sem a conferência de quem pede, para a bancada que mede a linha do tempo, e não
// o gesto. A regra é a mesma `sheet.Decision` que o comando chama.
//
//	inGesture("receber dinheiro", sheetDecided(f.s, id, func(d *sheet.Decision, _ *sheet.CharacterDTO) error {
//		return d.ChangeMoney("corrigir", 250)
//	}))
func sheetDecided(s *Server, id int64, decide func(*sheet.Decision, *sheet.CharacterDTO) error) func(context.Context) error {
	return func(ctx context.Context) error {
		q := s.gestureTx.Queries(ctx)
		opened, dto, err := character.DecideOnSheet(ctx, q, s.catalogs, id)
		if err != nil {
			return err
		}
		if err := decide(opened.Decision, &dto); err != nil {
			return err
		}
		return character.RecordDecision(ctx, q, opened)
	}
}

// endsTheSceneOf e endsTheDayOf encerram a cena e o dia de UMA ficha, pela decisão dela: é o que o gesto do grupo faz com
// cada uma, sem montar a mesa em volta.
func endsTheSceneOf(t *testing.T, s *Server, id int64) {
	t.Helper()
	endsTheScopeOf(t, s, id, (*sheet.Decision).EndScene)
}

func endsTheDayOf(t *testing.T, s *Server, id int64) {
	t.Helper()
	endsTheScopeOf(t, s, id, (*sheet.Decision).EndDay)
}

func endsTheScopeOf(t *testing.T, s *Server, id int64, ends func(*sheet.Decision, *engine.Catalogs) error) {
	t.Helper()
	if err := s.gestureTx.Do(t.Context(), "encerrar a duração", sheetDecided(s, id,
		func(d *sheet.Decision, _ *sheet.CharacterDTO) error { return ends(d, s.catalogs) })); err != nil {
		t.Fatalf("encerrar a duração da ficha %d: %v", id, err)
	}
}

// tibarCorrected é a decisão de corrigir o dinheiro da ficha para `tibar`, como o gesto do dinheiro a toma.
func tibarCorrected(tibar float64) func(*sheet.Decision, *sheet.CharacterDTO) error {
	return func(d *sheet.Decision, _ *sheet.CharacterDTO) error { return d.ChangeMoney("corrigir", tibar) }
}

// levelChoicesFrom são as escolhas de nível como o domínio as lê.
func levelChoicesFrom(rows []sqlcgen.CharacterLevelChoice) []sheet.LevelChoiceDTO {
	choices := make([]sheet.LevelChoiceDTO, len(rows))
	for i, row := range rows {
		choices[i] = sheet.LevelChoiceDTO{
			ID: row.ID, Level: row.Level.Int64, Kind: row.Kind, Ref: row.Ref, Pick: row.Pick, Estimated: row.Estimated != 0,
		}
	}
	return choices
}

// tempHpPoolsOf são as poças de PV temporário que a ficha tem nas tabelas.
func tempHpPoolsOf(t *testing.T, s *Server, id int64) []sheet.TempPool {
	t.Helper()
	rows, err := s.fixtureWrites().ListActiveEffectsByCharacter(t.Context(), id)
	if err != nil {
		t.Fatalf("ler as poças da ficha %d: %v", id, err)
	}
	effects := make([]sheet.ActiveEffect, len(rows))
	for i, row := range rows {
		effects[i] = sheet.ActiveEffect{EffectRow: sheet.EffectRow{ID: row.ID, CatalogID: row.Catalogid, Modifiers: row.Modifiers}}
	}
	return sheet.ParseTempHpPools(effects)
}

// storedChoices devolve os poderes e as escolhas como a ficha os lê.
func storedChoices(t *testing.T, s *Server, id int64) (string, string) {
	t.Helper()
	rows, err := s.fixtureWrites().ListLevelChoicesByCharacter(context.Background(), id)
	if err != nil {
		t.Fatalf("ler as escolhas da ficha %d: %v", id, err)
	}
	dto := sheet.WithLevelChoices(sheet.CharacterDTO{}, levelChoicesFrom(rows))
	return dto.ClassPowers, dto.PowerChoices
}

func seedClasse(t *testing.T, s *Server, characterID int64, name string, level int64) {
	t.Helper()
	for range level {
		if err := s.fixtureWrites().AddClassLevel(context.Background(), sqlcgen.AddClassLevelParams{
			Characterid: characterID, Ref: name,
		}); err != nil {
			t.Fatalf("seed classe %q: %v", name, err)
		}
	}
	restartStartedTimelineOf(t, s, characterID)
}

// recordGenesisOf grava a gênese da ficha semeada crua, como o boot grava a da ficha de antes do diário: a semente
// escreve as tabelas direto, e o primeiro fato dela só se grava depois. Quem semeia chama depois da última escrita
// crua, para a linha do tempo refazer a ficha inteira.
func recordGenesisOf(t *testing.T, s *Server, characterID int64) {
	t.Helper()
	err := s.gestureTx.Do(context.Background(), "gravar a gênese", func(ctx context.Context) error {
		return character.RecordGenesis(ctx, s.gestureTx.Queries(ctx), characterID)
	})
	if err != nil {
		t.Fatalf("gravar a gênese da ficha %d: %v", characterID, err)
	}
}

// restartStartedTimelineOf é o fim de toda bancada que grava a ficha crua: depois da gênese, a linha do tempo
// recomeça pela ficha arranjada, porque o decisor decide pela ficha refeita, e não pelas tabelas; antes dela, não há
// o que recomeçar, e a gênese que o caso gravar depois já leva o arranjo.
func restartStartedTimelineOf(t *testing.T, s *Server, characterID int64) {
	t.Helper()
	started, err := journal.FactsIn(context.Background(), s.fixtureWrites(), journal.CharacterTimeline(characterID))
	if err != nil {
		t.Fatalf("ler a linha do tempo da ficha %d: %v", characterID, err)
	}
	if started > 0 {
		restartTimelineOf(t, s, characterID)
	}
}

// restartTimelineOf recomeça a linha do tempo da ficha pela gênese dela como está agora: a montagem do caso, crua
// ou por gesto, fica antes do diário. Quem arranja a ficha por fora DEPOIS da gênese chama isto antes de agir, senão
// a ficha refeita da linha do tempo não teria o que foi arranjado.
func restartTimelineOf(t *testing.T, s *Server, characterID int64) {
	t.Helper()
	if _, err := s.pools.Writes.Exec(`DELETE FROM facts WHERE characterId = ?`, characterID); err != nil {
		t.Fatalf("tirar do diário a montagem da ficha %d: %v", characterID, err)
	}
	recordGenesisOf(t, s, characterID)
}

// stateOf lê a mesa e FALHA ALTO quando o banco recusa: um teste que seguisse
// com uma fila vazia afirmaria sobre nada (ALE-373).
func stateOf(t *testing.T, store *session.Store, sessionID int64) *live.SessionRuntimeState {
	t.Helper()
	state, err := store.State(context.Background(), sessionID)
	if err != nil {
		t.Fatalf("ler a mesa da sessão %d: %v", sessionID, err)
	}
	return state
}

// drawnQueueOf é a fila como a tela a desenha, com o PV e o PM lidos da ficha de quem tem uma.
func drawnQueueOf(t *testing.T, store *session.Store, sessionID int64) []live.InitiativeEntry {
	t.Helper()
	state, err := store.RefreshCharacterVitals(context.Background(), sessionID)
	if err != nil {
		t.Fatalf("ler a fila da sessão %d com os vitais das fichas: %v", sessionID, err)
	}
	return state.Initiative
}

// opensTheSceneIn e closesTheSceneIn mudam só a sessão, sem o que a cena faz com as fichas do grupo: é o cenário do teste, e
// não o gesto do mestre, que é do `rest.Party`.
func opensTheSceneIn(ctx context.Context, store *session.Store, sessionID int64, kind live.SceneKind) (*live.SessionRuntimeState, error) {
	return store.DecideWith(ctx, sessionID, events.SceneStarted{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, session.Beside, error) {
			facts, err := live.StartScene(s, kind)
			return facts, nil, err
		})
}

func closesTheSceneIn(ctx context.Context, store *session.Store, sessionID int64) (*live.SessionRuntimeState, error) {
	return store.DecideWith(ctx, sessionID, events.SceneEnded{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, session.Beside, error) {
			facts, err := live.EndScene(s)
			return facts, nil, err
		})
}
