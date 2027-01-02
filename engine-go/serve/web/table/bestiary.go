package table

import (
	"fmt"
	"math/rand/v2"
	"net/http"

	"t20engine/app"
	"t20engine/app/initiative"
	"t20engine/domain/board"
	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/serve/web/master"
	"t20engine/serve/web/routes"
	"t20engine/serve/web/ui"

	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"
	"github.com/starfederation/datastar-go/datastar"

	"t20engine/domain/live"
)

// O BESTIÁRIO DENTRO DA MESA.
//
// A cena do bestiário já existe em `/mestre/bestiario`, e o caminho mais barato
// teria sido mandar o mestre até lá. Não é o que a mesa quer: uma emboscada é
// UMA viagem, não seis — ele abre, escolhe o ogro, manda dois, vê que faltou um
// goblin e manda mais. Sair da fila a cada bicho paga o custo justamente no
// momento em que a mesa está esperando.
//
// O DESENHO é o mesmo, e é isso que a `bestiarioView.Base` comprou: a lista, os
// filtros e o bloco são os mesmos componentes da cena do mestre, apontando para
// as rotas daqui.
//
// O painel mora FORA do `<main id="table">`, e essa é a diferença que faz ele
// funcionar. A cena é remendada inteira a cada mudança de qualquer um na mesa; o
// que o painel guarda — a busca digitada, o filtro aceso, a criatura aberta — é
// estado de TELA e não da sessão, e um remendo da mesa o apagaria a cada turno
// que alguém avançasse.

// tableBestiaryRoute é a base das rotas do painel, montada por mesa.
func tableBestiaryRoute(campaignID, sessionID int64) string {
	return routes.Session(campaignID, sessionID) + "/" + string(pageBestiary)
}

func (s Scene) TableBestiaryRoutes(r chi.Router) {
	base := sessionPattern + "/" + string(pageBestiary)
	r.Get(base, s.handleBestiaryTable)
	r.Post(base+"/tipo/{tipo}", s.handleKindBestiaryTable)
	r.Post(base+"/enviar", s.gmCommand(sendsForTable))
}

// forTableBestiary monta a view do painel para esta mesa.
func (s Scene) forTableBestiary(r *http.Request, campaignID, sessionID int64) master.BestiaryView {
	c := master.BestiaryCriteriaFromRequest(r)
	v := master.LoadBestiaryFrom(tableBestiaryRoute(campaignID, sessionID), s.deps.BookAddress(), c.Term, c.Types, c.CRMin, c.CRMax, c.Chosen)
	v.Open = c.Open
	return v
}

// handleBestiaryTable redesenha o PAINEL e mais nada.
//
// Remendar o `#table` junto seria redesenhar a fila inteira a cada tecla da
// busca — e pior, apagaria o que o mestre está digitando, porque o campo vive
// dentro do painel.
func (s Scene) handleBestiaryTable(w http.ResponseWriter, r *http.Request) {
	// O NAVEGADOR que abre o endereço recebe a PÁGINA do Bestiário; o Datastar,
	// que põe o cabeçalho, recebe o remendo do painel. É a mesma divisão da
	// cena do mestre (`/mestre/bestiario`).
	if r.Header.Get("datastar-request") == "" {
		s.handleSidePage(gmModulesNamed([]string{bestiaryModule})[0])(w, r)
		return
	}
	campaignID, sessionID, ok := s.tableGmOrRefusal(w, r)
	if !ok {
		return
	}
	// LER OS SINAIS ANTES do `NewSSE`, que assume a resposta. Aqui é GET, então
	// eles vêm da query string e reler é barato — mas a ordem continua sendo a
	// regra, e ela já custou um defeito que só apareceu no navegador (ver o
	// comentário do `action.go`).
	draft := signalsDraft(r)
	v := s.forTableBestiary(r, campaignID, sessionID)

	sse := datastar.NewSSE(w, r)
	if fragment, err := ui.RenderFragment(r.Context(), gmBestiary(v)); err == nil {
		_ = sse.PatchElements(fragment)
	}
	// O PAINEL É O DONO DO RASCUNHO: os campos de PV, iniciativa e quantas
	// nascem do bloco do livro a cada criatura ABERTA. Sem isto, o PV que o
	// mestre baixou para um ogro reapareceria no próximo bicho e ele não teria
	// como saber que carregou.
	//
	// A comparação com o `rascunhode` é o que separa "abriu outra criatura" de
	// "digitou na busca": só a primeira semeia. Sem ela, filtrar apagaria o PV
	// que o mestre acabou de ajustar.
	if v.Chosen != nil && draft != v.Chosen.ID {
		_ = sse.MarshalAndPatchSignals(entryDraft(*v.Chosen))
	}
}

// entryDraft são os três campos do ajuste, nascidos do livro.
//
// A INICIATIVA é um d20 ROLADO e não o bônus da criatura: o mestre quer a linha
// entrando com uma rolagem, e ajusta se rolou nos dados de verdade em cima da
// mesa. Rolar no SERVIDOR e não na página é o mesmo princípio do d20 do jogador
// — a página não faz conta que vale.
func entryDraft(m book.Entry) ui.SignalPatch {
	return ui.SignalPatch{}.
		Number("entry_hp", m.HP).
		Number("entry_initiative", rollsInitiative()).
		Number("entry_copies", 1).
		Text("draft_of", m.ID)
}

func rollsInitiative() int { return rand.IntN(20) + 1 }

// signalsDraft lê de QUAL criatura o rascunho na tela é.
func signalsDraft(r *http.Request) string {
	var signals struct {
		De string `json:"draft_of"`
	}
	if err := datastar.ReadSignals(r, &signals); err != nil {
		return ""
	}
	return signals.De
}

// handleKindBestiaryTable liga ou desliga um crachá de tipo.
//
// Espelha o `handleBestiaryType` da cena do mestre; o que muda é o que ele
// remenda. Não dá para reusar aquele porque ele responde com a cena inteira.
func (s Scene) handleKindBestiaryTable(w http.ResponseWriter, r *http.Request) {
	campaignID, sessionID, ok := s.tableGmOrRefusal(w, r)
	if !ok {
		return
	}
	criteria := master.BestiaryCriteriaFromRequest(r)
	kinds, err := master.ToggleType(criteria.Types, chi.URLParam(r, "tipo"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	criteria.Types = kinds
	v := master.LoadBestiaryFrom(
		tableBestiaryRoute(campaignID, sessionID), s.deps.BookAddress(),
		criteria.Term, criteria.Types, criteria.CRMin, criteria.CRMax, criteria.Chosen,
	)

	sse := datastar.NewSSE(w, r)
	if fragment, err := ui.RenderFragment(r.Context(), gmBestiary(v)); err == nil {
		_ = sse.PatchElements(fragment)
	}
	// O sinal volta porque o crachá é a ÚNICA coisa que muda a lista sem passar
	// por um campo ligado: sem isto, a próxima busca mandaria os tipos velhos.
	_ = sse.MarshalAndPatchSignals(ui.SignalPatch{}.List("tipos", criteria.Types))
}

// sendsForTable põe N cópias do verbete na fila, todas ou nenhuma (`initiative.Queue.JoinCreature`).
//
// O `monsterId` viaja junto porque é ele que liga a linha ao verbete do livro, e
// é o que faz o painel do combatente mostrar o bloco depois.
func sendsForTable(st Scene, c commandCtx) (*live.SessionRuntimeState, error) {
	// A frase do acerto anterior sai já — ver o `putNpcTracker`.
	c.Signals.Text("entry_sent", "")
	send, err := sendFromSignals(c.R)
	if err != nil {
		return nil, err
	}
	m := book.EntryByID(send.Creature)
	if m == nil {
		return nil, fmt.Errorf("criatura %q não está no bestiário", send.Creature)
	}
	rolled := int64(send.Initiative)
	state, err := st.queue.JoinCreature(c.R.Context(), c.SessionID, initiative.EntryRequest{
		Label: m.Name, Initiative: &rolled, Kind: "npc", MonsterID: m.ID, HpCurrent: &send.PV, HpMax: &send.PV,
	}, send.Copies)
	if err != nil {
		return nil, err
	}
	c.Signals.Text("entry_sent", entrySentPhrase(send.Copies, m.Name))
	return state, nil
}

// entrySentPhrase é o que a página do Bestiário diz depois do Pôr na fila.
func entrySentPhrase(copies int, name string) string {
	if copies == 1 {
		return name + " entrou na fila."
	}
	return fmt.Sprintf("%d × %s entraram na fila.", copies, name)
}

type entrySend struct {
	Creature   string
	PV         int64
	Initiative int
	Copies     int
}

func sendFromSignals(r *http.Request) (entrySend, error) {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	var signals struct {
		Creature   string `json:"creature"`
		PV         int64  `json:"entry_hp"`
		Initiative int    `json:"entry_initiative"`
		Copies     int    `json:"entry_copies"`
	}
	if err := datastar.ReadSignals(r, &signals); err != nil {
		return entrySend{}, fmt.Errorf("não entendi o envio: %v", err)
	}
	return entrySend{
		Creature: signals.Creature, PV: signals.PV,
		Initiative: signals.Initiative, Copies: signals.Copies,
	}, nil
}

// tableGmOrRefusal resolve a mesa e exige o papel, para as rotas do painel
// que NÃO passam pelo `gmCommand` — as que só leem.
func (s Scene) tableGmOrRefusal(w http.ResponseWriter, r *http.Request) (int64, int64, bool) {
	campaignID, sessionID, ok := tableParams(w, r)
	if !ok {
		return 0, 0, false
	}
	_, role, err := s.access.Session(r.Context(), app.Caller{ID: s.deps.CurrentUserID(r)}, campaignID, sessionID)
	status := statusOf(err)
	if err != nil {
		http.Error(w, err.Error(), status)
		return 0, 0, false
	}
	// O bestiário é do mestre INTEIRO, não só o mandar para a mesa: a lista diz
	// o PV e a defesa de cada bicho, e é isso que o mestre esconde quando aperta
	// o olho numa linha.
	if role != "gm" {
		http.Error(w, "o bestiário da mesa é do mestre", http.StatusForbidden)
		return 0, 0, false
	}
	return campaignID, sessionID, true
}

// creatureDropAttr leva à rota a criatura que a ilha recebeu no mapa. A casa vem medida dela (`lib/map-drop.ts`): o
// arrasto nativo do navegador não passa pelas camadas de clique do tabuleiro.
func creatureDropAttr(v View) templ.Attributes {
	return templ.Attributes{"data-on:creature-dropped": fmt.Sprintf(
		"@post('%s/tabuleiro/criatura', {payload: {dropped_creature: evt.detail.creature, from: evt.detail.square}})", v.SessionBase())}
}

// dropsCreature põe na fila e no mapa a criatura que o mestre soltou numa casa, com o PV do livro e um d20 rolado de
// iniciativa: os mesmos números com que o ajuste do Pôr na fila nasce.
func dropsCreature(st Scene, c commandCtx) (*board.BoardState, error) {
	c.R.Body = http.MaxBytesReader(nil, c.R.Body, 1<<20)
	var signals struct {
		Creature string        `json:"dropped_creature"`
		Square   engine.Square `json:"from"`
	}
	if err := datastar.ReadSignals(c.R, &signals); err != nil {
		return nil, fmt.Errorf("não entendi a criatura solta no mapa: %v", err)
	}
	m := book.EntryByID(signals.Creature)
	if m == nil {
		return nil, fmt.Errorf("criatura %q não está no bestiário", signals.Creature)
	}
	rolled, hp := int64(rollsInitiative()), int64(m.HP)
	row, err := st.queue.CreatureRow(initiative.EntryRequest{
		Label: m.Name, Initiative: &rolled, Kind: "npc", MonsterID: m.ID, HpCurrent: &hp, HpMax: &hp,
	})
	if err != nil {
		return nil, err
	}
	return st.gestures.JoinOnMap(c.R.Context(), c.SessionID, c.BoardID, row, book.SizeName(m.Size), signals.Square)
}
