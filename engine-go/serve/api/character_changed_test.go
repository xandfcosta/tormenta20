package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// A MESA AO VIVO PRECISA SABER QUE A FICHA MUDOU.
//
// O mestre aplica "Caído" num PC pela ficha do combatente, e o motor deriva
// Defesa e perícias da condição: sem o aviso, os dois veem números diferentes
// do mesmo personagem, sem nada na tela dizendo que discordam.
//
// O que se prende é O QUE A MESA RECEBE, e não um GANCHO opcional. Um caso
// afirmando que "nulo não derruba" não distingue desligado de QUEBRADO — foi
// assim que o gancho ficou sem quem o preenchesse com o Go inteiro VERDE, e
// quem acusou foi o e2e de dois clientes.

// O caminho inteiro contra o hub de verdade, o mesmo que o handler usa.
func TestTheSheetThatChangedReachesTheTable(t *testing.T) {
	s := newTestServer(t)
	hero, _ := twoHeroes(t, s)
	table := sessionWithQueue(t, s, 1, true, live.InitiativeEntry{ID: "a", CharacterID: &hero})
	conn := s.sse.Add(table, "c1", "player")

	s.sheetRules().characterChanged(context.Background(), hero)

	select {
	case frame := <-conn.Frames:
		if !strings.Contains(string(frame), "character-changed") ||
			!strings.Contains(string(frame), fmt.Sprintf(`"characterId":%d`, hero)) {
			t.Fatalf("quadro = %q", frame)
		}
	default:
		t.Fatal("a mesa não recebeu aviso nenhum — é a ALE-245 desligada de novo")
	}
}

// Mesa que NÃO tem o personagem não recebe nada. O recorte é o que impede uma
// ficha salva de mandar toda a casa refazer busca.
func TestATableWithoutTheCharacterDoesNotReceiveIt(t *testing.T) {
	s := newTestServer(t)
	hero, other := twoHeroes(t, s)
	table := sessionWithQueue(t, s, 1, true, live.InitiativeEntry{ID: "a", CharacterID: &other})
	conn := s.sse.Add(table, "c1", "player")

	s.sheetRules().characterChanged(context.Background(), hero)

	select {
	case frame := <-conn.Frames:
		t.Fatalf("mesa sem o personagem recebeu %q", frame)
	default:
	}
}

// A busca é por SESSÃO VIVA, e só as que têm o personagem na fila.
//
// Avisar mesa que não tem aquele combatente seria mandar todo cliente da casa
// refazer busca a cada ficha salva — e a sala é o recorte natural de quem pode
// estar olhando.
func TestOnlyTheLiveSessionsHoldingTheCharacter(t *testing.T) {
	s := newTestServer(t)
	hero, other := twoHeroes(t, s)
	holding := sessionWithQueue(t, s, 1, true, live.InitiativeEntry{ID: "a", CharacterID: &hero})
	sessionWithQueue(t, s, 2, true, live.InitiativeEntry{ID: "b", CharacterID: &other})
	// NPC na fila: `CharacterID` nulo não pode ser confundido com o herói.
	withNPC := sessionWithQueue(t, s, 3, true, live.InitiativeEntry{ID: "c"}, live.InitiativeEntry{ID: "d", CharacterID: &hero})
	// A PLANEJADA conta: o mestre monta a fila e roda a cena nela antes de "começar".
	planned := sessionWithQueue(t, s, 4, false, live.InitiativeEntry{ID: "e", CharacterID: &hero})
	// A ENCERRADA não: ninguém mais está jogando nela.
	ended := sessionWithQueue(t, s, 5, true, live.InitiativeEntry{ID: "f", CharacterID: &hero})
	if _, err := s.fixtureWrites().EndSession(context.Background(), sqlcgen.EndSessionParams{
		EndedAt: sql.NullString{String: dbvalue.NowISO(), Valid: true}, UpdatedAt: dbvalue.NowISO(), ID: ended,
	}); err != nil {
		t.Fatalf("encerrar a sessão: %v", err)
	}

	found := s.sessions.LiveSessionsWithCharacter(context.Background(), hero)
	if len(found) != 3 {
		t.Fatalf("sessões = %v, queria as três não encerradas que têm o herói", found)
	}
	for _, id := range found {
		if id != holding && id != withNPC && id != planned {
			t.Fatalf("sessões = %v — a %d não tem o herói, ou foi encerrada", found, id)
		}
	}
}

// O mesmo personagem DUAS vezes na fila (o mestre pôs a ficha e o jogador
// entrou sozinho) avisa a sessão UMA vez. Avisar duas faria o cliente refazer a
// mesma busca duas vezes por escrita.
func TestARepeatedSessionIsAnnouncedOnce(t *testing.T) {
	s := newTestServer(t)
	hero, _ := twoHeroes(t, s)
	sessionWithQueue(t, s, 1, true,
		live.InitiativeEntry{ID: "a", CharacterID: &hero},
		live.InitiativeEntry{ID: "b", CharacterID: &hero})
	if found := s.sessions.LiveSessionsWithCharacter(context.Background(), hero); len(found) != 1 {
		t.Fatalf("sessões = %v, queria uma só", found)
	}
}

// O LIMITE do aviso, prendido de propósito: quem acha a mesa é a FILA DA
// INICIATIVA, então um personagem que não está nela não propaga.
//
// No caso comum isso é o que se quer — a ficha editada fora de sessão é a
// maioria das escritas, e ela não pode custar transmissão nenhuma. Mas há um
// caso descoberto e vale saber qual é: o jogador está na sala com a ficha
// aberta, o personagem dele NÃO está na fila (fora de combate), e o mestre
// aplica uma condição. Esse aviso não chega, e a tela dele só se corrige no
// próximo desenho da ficha.
//
// Cobrir esse caso é tirar o filtro da fila do `LiveSessionsWithCharacter`: a
// leitura já acha a mesa pela CAMPANHA (`session.Store.TablesOf`), e o custo que
// segurava a troca — uma leitura de banco a cada escrita de ficha — já se paga.
// O que fica é a sala inteira acordando a cada ficha salva fora de combate.
func TestOffTableNobodyIsAnnouncedTo(t *testing.T) {
	s := newTestServer(t)
	hero, _ := twoHeroes(t, s)
	sessionWithQueue(t, s, 1, true, live.InitiativeEntry{ID: "a"})
	if found := s.sessions.LiveSessionsWithCharacter(context.Background(), hero); len(found) != 0 {
		t.Fatalf("sessões = %v, queria nenhuma", found)
	}
}

// twoHeroes semeia dois personagens: o que muda e um outro, que não pode receber o aviso dele.
func twoHeroes(t *testing.T, s *Server) (int64, int64) {
	t.Helper()
	owner := seedUser(t, s, "jogador@t.com")
	return seedCharacterAtLevel(t, s, owner, "Heroi", "Guerreiro", 1, 12, 10),
		seedCharacterAtLevel(t, s, owner, "Outro", "Guerreiro", 1, 12, 10)
}

// sessionWithQueue grava uma sessão com esta fila no retrato — em andamento, ou só planejada — numa campanha
// nova, com quem está na fila no elenco dela: na mesa de verdade, só entra na fila o personagem da campanha, e
// é pela campanha que a busca das sessões vivas acha a mesa (`session.Store.TablesOf`).
func sessionWithQueue(t *testing.T, s *Server, number int64, active bool, queue ...live.InitiativeEntry) int64 {
	t.Helper()
	ctx := context.Background()
	campaign := seedCampaign(t, s, seedUser(t, s, fmt.Sprintf("mestre%d@t.com", number)))
	sess, err := s.fixtureWrites().CreateSession(ctx, sqlcgen.CreateSessionParams{
		Campaignid: campaign, Sessionnumber: number, Createdat: dbvalue.NowISO(), Updatedat: dbvalue.NowISO(),
	})
	if err != nil {
		t.Fatalf("criar a sessão %d: %v", number, err)
	}
	restartSessionTimelineOf(t, s, sess.ID)
	if active {
		if _, err := s.fixtureWrites().StartSessionFresh(ctx, sqlcgen.StartSessionFreshParams{
			StartedAt: sql.NullString{String: dbvalue.NowISO(), Valid: true}, UpdatedAt: dbvalue.NowISO(), ID: sess.ID,
		}); err != nil {
			t.Fatalf("começar a sessão %d: %v", number, err)
		}
	}
	inCast := map[int64]bool{}
	for _, entry := range queue {
		if entry.CharacterID != nil && !inCast[*entry.CharacterID] {
			inCast[*entry.CharacterID] = true
			if _, err := s.fixtureWrites().CreateMember(ctx, sqlcgen.CreateMemberParams{
				Campaignid: campaign, Characterid: *entry.CharacterID, Addedat: dbvalue.NowISO(),
			}); err != nil {
				t.Fatalf("pôr o personagem %d no elenco da campanha %d: %v", *entry.CharacterID, campaign, err)
			}
		}
	}
	state := live.EmptyRuntimeState()
	state.Initiative = queue
	blob, err := json.Marshal(state)
	if err != nil {
		t.Fatalf("serializar a fila: %v", err)
	}
	if err := s.fixtureWrites().ResetSessionTracker(ctx, sqlcgen.ResetSessionTrackerParams{
		RuntimeState: string(blob), UpdatedAt: dbvalue.NowISO(), ID: sess.ID,
	}); err != nil {
		t.Fatalf("gravar a fila da sessão %d: %v", number, err)
	}
	restartSessionTimelineOf(t, s, sess.ID)
	return sess.ID
}
