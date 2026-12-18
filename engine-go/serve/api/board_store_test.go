package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"t20engine/app"
	"t20engine/app/boards"
	"t20engine/domain/board"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/infra/events"
)

// O tabuleiro sobrevive ao reinício do servidor: a memória é a verdade da
// sessão, mas o servidor cai, e uma mesa que perde as posições no meio da noite
// perde a cena inteira.

func TestBoardPersistsAndComesBack(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	sid := seedSession(t, s, seedCampaign(t, s, seedUser(t, s, "gm@t.com")))

	opensBoard(t, s, sid, "Taverna do Javali", "tavern")
	if _, err := s.boards.AddToken(ctx, sid, defaultTab, board.BoardToken{Label: "Ogro", X: 3, Y: 4, Footprint: 2}); err != nil {
		t.Fatalf("adicionar peça: %v", err)
	}

	// Um servidor novo sobre o MESMO banco: é o reinício, sem fingir.
	cold := boards.NewStore(s.gestureTx, boards.NewSnapshots, live.NewUUID, &events.Bus{})
	returned := boardRead(cold.Get(ctx, sid, defaultTab))

	if returned == nil {
		t.Fatal("o tabuleiro não voltou do banco")
	}
	if returned.Place != "Taverna do Javali" || returned.Terrain != "tavern" {
		t.Errorf("o lugar ou o cenário se perderam: %+v", returned)
	}
	if len(returned.Tokens) != 1 || returned.Tokens[0].X != 3 || returned.Tokens[0].Y != 4 {
		t.Errorf("a peça voltou fora do lugar: %+v", returned.Tokens)
	}
	// Quadrado é a unidade guardada: um footprint que volta 0 desenharia uma
	// peça sem corpo e o teto de alcance sairia errado.
	if returned.Tokens[0].Footprint != 2 {
		t.Errorf("o tamanho da peça se perdeu: %d", returned.Tokens[0].Footprint)
	}
}

// "Sem tabuleiro" tem de voltar como AUSÊNCIA. Um `board.BoardState{}` de cortesia
// desenharia uma grade de 0×0 e o mestre acharia que abriu alguma coisa.
func TestSessionWithoutBoardStaysWithout(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	sid := seedSession(t, s, seedCampaign(t, s, seedUser(t, s, "gm@t.com")))

	if b := boardRead(s.boards.Get(ctx, sid, defaultTab)); b != nil {
		t.Errorf("sessão nova já veio com tabuleiro: %+v", b)
	}
	if _, err := s.boards.AddToken(ctx, sid, defaultTab, board.BoardToken{Label: "Ninguém"}); err == nil {
		t.Error("pôs peça num tabuleiro que não existe")
	}
}

func TestClosingBoardErasesItFromDiskToo(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	sid := seedSession(t, s, seedCampaign(t, s, seedUser(t, s, "gm@t.com")))
	opensBoard(t, s, sid, "Cripta", "stone")

	if err := s.boards.Close(ctx, sid, defaultTab); err != nil {
		t.Fatalf("encerrar o tabuleiro: %v", err)
	}

	if b := boardRead(s.boards.Get(ctx, sid, defaultTab)); b != nil {
		t.Error("o tabuleiro encerrado continua na memória")
	}
	if b := boardRead(boards.NewStore(s.gestureTx, boards.NewSnapshots, live.NewUUID, &events.Bus{}).Get(ctx, sid, defaultTab)); b != nil {
		t.Error("o tabuleiro encerrado voltou do banco no próximo reinício")
	}
}

// Abrir um tabuleiro com outro aberto ACRESCENTA uma aba.
//
// A regra OPOSTA — abrir SUBSTITUI a cena, e a versão do novo continua a do
// velho para o cliente não descartar o quadro como atrasado — já valeu aqui e
// não vale mais: são dois tabuleiros, com dois contadores. Um teste sobre ela
// ficaria verde afirmando um mundo que não é este.
//
// O que se prende é a garantia que a mesa nota: a taverna continua aberta, com
// as peças onde estavam, e a masmorra nasce vazia.
func TestOpeningASecondBoardKeepsTheFirst(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	sid := seedSession(t, s, seedCampaign(t, s, seedUser(t, s, "gm@t.com")))
	tavern := opensBoard(t, s, sid, "Taverna", "tavern")
	if _, err := s.boards.AddToken(ctx, sid, tavern.ID, board.BoardToken{Label: "Bandido"}); err != nil {
		t.Fatalf("adicionar: %v", err)
	}

	dungeon := opensBoard(t, s, sid, "Masmorra", "stone")

	if dungeon.ID == tavern.ID {
		t.Fatal("a segunda cena nasceu com o id da primeira: elas são a mesma aba")
	}
	if len(dungeon.Tokens) != 0 {
		t.Errorf("a masmorra nasceu com as peças da taverna: %+v", dungeon.Tokens)
	}
	stillThere := boardRead(s.boards.Get(ctx, sid, tavern.ID))
	if stillThere == nil {
		t.Fatal("abrir a masmorra fechou a taverna — é a issue inteira")
	}
	if len(stillThere.Tokens) != 1 {
		t.Errorf("a taverna perdeu as peças dela: %+v", stillThere.Tokens)
	}
	// A PADRÃO continua sendo a mais antiga: quem não escolheu aba nenhuma não
	// pode ser arrastado para a cena que o mestre acabou de abrir — ele pode
	// estar montando a emboscada.
	if standard := boardRead(s.boards.Get(ctx, sid, defaultTab)); standard == nil || standard.ID != tavern.ID {
		t.Errorf("a aba padrão pulou para a cena recém-aberta: %+v", standard)
	}
}

// AS DUAS CENAS voltam do banco, e na ORDEM em que foram abertas.
//
// A ordem não é enfeite: ela é a ordem das abas na tela e a primeira é a PADRÃO
// de quem ainda não escolheu. Se a hidratação embaralhasse, um reinício no meio
// da noite poria a mesa inteira numa cena diferente da que ela estava olhando —
// e a coluna que a segura é o `openSeq`.
//
// O caso NASCEU VERMELHO contra um `openedAt` em milissegundos: as duas cenas
// abrem no MESMO milissegundo, o empate caía no `boardId` (um UUID) e o
// reinício devolvia as abas na ordem do sorteio. O contador não empata.
func TestBothBoardsComeBackFromTheDatabaseInOrder(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	sid := seedSession(t, s, seedCampaign(t, s, seedUser(t, s, "gm@t.com")))
	tavern := opensBoard(t, s, sid, "Taverna", "tavern")
	crypt := opensBoard(t, s, sid, "Cripta", "stone")
	if _, err := s.boards.AddToken(ctx, sid, crypt.ID, board.BoardToken{Label: "Ogro", X: 7, Y: 7}); err != nil {
		t.Fatalf("adicionar: %v", err)
	}

	// Um servidor novo sobre o MESMO banco: é o reinício, sem fingir.
	cold := boards.NewStore(s.gestureTx, boards.NewSnapshots, live.NewUUID, &events.Bus{})
	returned := boardsRead(cold.OpenBoards(ctx, sid))

	if len(returned) != 2 {
		t.Fatalf("voltaram %d cenas do banco, esperado 2", len(returned))
	}
	if returned[0].Place != "Taverna" || returned[1].Place != "Cripta" {
		t.Errorf("a ordem de abertura se perdeu no reinício: %q, %q", returned[0].Place, returned[1].Place)
	}
	// O id atravessa: é por ele que a escolha de aba de cada pessoa continua
	// apontando para a mesma cena depois do reinício.
	if returned[0].ID != tavern.ID {
		t.Errorf("o id da taverna mudou no reinício: %q virou %q", tavern.ID, returned[0].ID)
	}
	if returned[1].ID != crypt.ID {
		t.Errorf("o id da cripta mudou no reinício: %q virou %q", crypt.ID, returned[1].ID)
	}
	if len(returned[1].Tokens) != 1 {
		t.Errorf("a cripta voltou sem as peças dela: %+v", returned[1].Tokens)
	}
	if len(returned[0].Tokens) != 0 {
		t.Errorf("as peças da cripta apareceram na taverna: %+v", returned[0].Tokens)
	}
}

// FECHAR A DO MEIO não pode fazer a próxima nascer empatada.
//
// É o caso que separa `max(openSeq) + 1` de `len + 1`, e ele acontece numa
// noite normal: o mestre encerra a ponte e abre a cripta. Por `len`, a cripta
// nasceria com o número que a taverna já tem, e a ordem cairia no desempate do
// SQLite.
func TestClosingATabDoesNotMakeTheNextOneTie(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	sid := seedSession(t, s, seedCampaign(t, s, seedUser(t, s, "gm@t.com")))
	bridge := opensBoard(t, s, sid, "Ponte", "stone")
	tavern := opensBoard(t, s, sid, "Taverna", "tavern")
	if err := s.boards.Close(ctx, sid, bridge.ID); err != nil {
		t.Fatalf("encerrar o tabuleiro: %v", err)
	}

	crypt := opensBoard(t, s, sid, "Cripta", "stone")

	if crypt.Seq == tavern.Seq {
		t.Fatalf("a cripta nasceu com o número da taverna (%d): a ordem das abas passou a depender do desempate do banco", crypt.Seq)
	}
	if crypt.Seq <= tavern.Seq {
		t.Errorf("a cripta (%d) nasceu ANTES da taverna (%d) na barra", crypt.Seq, tavern.Seq)
	}
}

// O TETO de abertos (oito, decisão do dono).
//
// Sem ele o estado cresce sem limite e toda hidratação e toda gravação o
// carregam — o mesmo argumento do teto de peças que já estava no código.
func TestOpeningRefusesPastTheCeiling(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	sid := seedSession(t, s, seedCampaign(t, s, seedUser(t, s, "gm@t.com")))
	for i := 0; i < 8; i++ {
		if _, err := s.boards.Open(ctx, sid, "Cena", "stone"); err != nil {
			t.Fatalf("a %da cena foi recusada antes do teto: %v", i+1, err)
		}
	}

	_, err := s.boards.Open(ctx, sid, "A nona", "stone")

	if err == nil {
		t.Fatal("a nona cena abriu: o teto não existe")
	}
	// A recusa carrega o valor ofensor e o teto — "não deu" mandaria o mestre
	// adivinhar quantas ele pode ter no meio da sessão.
	if !strings.Contains(err.Error(), "8") {
		t.Errorf("a recusa não diz quantas cabem: %v", err)
	}
	if n := len(boardsRead(s.boards.OpenBoards(ctx, sid))); n != 8 {
		t.Errorf("a sessão ficou com %d cenas abertas depois da recusa", n)
	}
}

// abre é o `Open` dos testes: eles não medem o teto, e um `if err` por chamada
// esconderia o que cada caso está afirmando.
func opensBoard(t *testing.T, s *Server, sid int64, place, chao string) *board.BoardState {
	t.Helper()
	b, err := s.boards.Open(context.Background(), sid, place, chao)
	if err != nil {
		t.Fatalf("abrir %q: %v", place, err)
	}
	return b
}

// A GRAVAÇÃO QUE FALHA RECUSA A MUTAÇÃO E NÃO DEIXA RASTRO NO MAPA.
//
// Aqui morava o `TestBoardPersistFailureIsReported`, que prendia a TRANSIÇÃO da
// marca `Dirty`: avisa quando começa a falhar, avisa quando volta, e não a cada
// gravação. A marca saiu com a ALE-375, e com ela a pergunta que ela respondia.
//
// O que se prende agora é o ramo em volta da gravação, que é a garantia mais
// forte: com a gravação saindo depois, a peça andava na tela e o disco ficava
// sem ela — e a única saída era avisar. Agora a peça não anda.
func TestABoardWriteRefusedLeavesTheMapUntouched(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	sid := seedSession(t, s, seedCampaign(t, s, seedUser(t, s, "gm@t.com")))
	opensBoard(t, s, sid, "Cripta", "stone")

	// O CONTROLE: com o disco saudável a peça entra. Sem ele, "não entrou" não
	// distingue a recusa de um caminho que nunca funcionou.
	if _, err := s.boards.AddToken(ctx, sid, defaultTab,
		board.BoardToken{Label: "Ogro", X: 3, Y: 4}); err != nil {
		t.Fatalf("o controle falhou: %v", err)
	}
	before := boardRead(s.boards.Get(ctx, sid, defaultTab))

	refusesBoardWrites(t, s.pools.Writes)

	_, err := s.boards.AddToken(ctx, sid, defaultTab, board.BoardToken{Label: "Goblin", X: 9, Y: 9})

	if err == nil {
		t.Fatal("a tabela sumiu e a gravação passou — o gesto mudou a mesa sobre um disco que não recebeu nada")
	}
	// E O MAPA NÃO MUDOU. É a metade que o `Dirty` não dava: ele avisava DEPOIS
	// de a peça já estar na tela.
	after := boardRead(s.boards.Get(ctx, sid, defaultTab))
	if len(after.Tokens) != len(before.Tokens) {
		t.Errorf("o mapa foi de %d para %d peças sobre uma gravação recusada",
			len(before.Tokens), len(after.Tokens))
	}
	if after.Version != before.Version {
		t.Errorf("a versão do tabuleiro subiu de %d para %d sobre uma gravação recusada",
			before.Version, after.Version)
	}
}

// Um erro TRANSIENTE de leitura não pode virar "esta sessão não tem tabuleiro"
// até o processo reiniciar.
//
// Marcar a sessão como já consultada ANTES da query deixa a falha de banco da
// primeira leitura cacheada: a mesa vê um tabuleiro vazio, o mestre reabre, e o
// de verdade continua no disco.
func TestATransientReadFailureIsRetried(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	sid := seedSession(t, s, seedCampaign(t, s, seedUser(t, s, "gm@t.com")))

	opensBoard(t, s, sid, "Cripta", "stone")
	if _, err := s.boards.AddToken(ctx, sid, defaultTab, board.BoardToken{Label: "Ogro", X: 1, Y: 1}); err != nil {
		t.Fatalf("adicionar peça: %v", err)
	}

	// Um servidor frio sobre o mesmo banco, e a leitura falha: é o disco
	// piscando no primeiro acesso à sessão.
	cold := boards.NewStore(s.gestureTx, boards.NewSnapshots, live.NewUUID, &events.Bus{})
	if _, err := s.pools.Writes.Exec("ALTER TABLE open_boards RENAME TO open_boards_escondida"); err != nil {
		t.Fatalf("esconder a tabela: %v", err)
	}
	// A LEITURA QUE FALHA DIZ QUE FALHOU (ALE-375), e aqui ela devolvia um `nil`
	// calado — indistinguível de "esta sessão não tem tabuleiro". Esta metade do
	// caso ficou mais forte com a fatia: o `nil` mudo passou a ser erro.
	broken, err := cold.Get(ctx, sid, defaultTab)
	if err == nil {
		t.Fatalf("a tabela sumiu e a leitura respondeu sem erro: %+v", broken)
	}
	if broken != nil {
		t.Fatalf("leitura falhou e mesmo assim devolveu tabuleiro: %+v", broken)
	}

	// O disco volta. A próxima leitura tem de ACHAR o tabuleiro — se a falha
	// tivesse sido cacheada, esta sessão ficaria sem tabuleiro para sempre.
	if _, err := s.pools.Writes.Exec("ALTER TABLE open_boards_escondida RENAME TO open_boards"); err != nil {
		t.Fatalf("devolver a tabela: %v", err)
	}
	returned := boardRead(cold.Get(ctx, sid, defaultTab))

	if returned == nil {
		t.Fatal("a falha transiente ficou cacheada: a sessão perdeu o tabuleiro até o próximo reinício")
	}
	if len(returned.Tokens) != 1 {
		t.Errorf("o tabuleiro voltou incompleto: %+v", returned.Tokens)
	}
}

// ENCERRAR QUE NÃO PODE APAGAR NÃO ENCERRA.
//
// Aqui o `Close` AVISAVA — a memória dizia "fechado", o banco mantinha a linha,
// e no próximo boot o tabuleiro fantasma voltava com as peças de uma cena que a
// mesa já encerrou. Com a ALE-375 o DELETE vem ANTES e o erro RECUSA: a aba
// continua aberta, que é o estado em que mestre e banco concordam.
func TestClosingABoardTheDiskRefusesKeepsItOpen(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	sid := seedSession(t, s, seedCampaign(t, s, seedUser(t, s, "gm@t.com")))
	opensBoard(t, s, sid, "Cripta", "stone")

	refusesBoardWrites(t, s.pools.Writes)
	err := s.boards.Close(ctx, sid, defaultTab)

	if err == nil {
		t.Fatal("o encerramento passou sobre um DELETE que não podia acontecer")
	}
	// E A ABA CONTINUA ABERTA: um "fechado" que o banco não aceitou é
	// exatamente o tabuleiro fantasma que este caso existe para impedir.
	if b := boardRead(s.boards.Get(ctx, sid, defaultTab)); b == nil {
		t.Error("a aba sumiu sobre um encerramento recusado")
	}
}

// O `/health` conta a degradação em vez de dizer "ok" sempre.
//
// O boot é best-effort de propósito — sem catálogo, autenticação, leitura e
// vitais continuam de pé —, mas sem o anúncio a degradação vira uma linha de
// log enquanto os handlers do catálogo devolvem 503 no meio de uma jogada.
func TestHealthReportsADegradedBoot(t *testing.T) {
	// O catálogo é DESLIGADO de propósito, e a bancada já não faz isso sozinha.
	//
	// Em produção este estado deixou de existir: o `primeCatalogs` derruba o
	// processo desde que o PV máximo passou a ser derivado (ALE-355), e o
	// `newTestServer` passou a primar como produção pela mesma razão. O que
	// sobra aqui é o RELATÓRIO saber descrever um estado do meio — e arranjá-lo
	// virou um ato explícito, que é como deve ser.
	s := newTestServer(t)
	s.primeCatalogs(nil)

	degraded := healthBody(t, s)

	if degraded["status"] != "degraded" {
		t.Fatalf("sem catálogo o health disse %v", degraded)
	}
	list, _ := degraded["degraded"].([]any)
	if len(list) == 0 || list[0] != "catalogs" {
		t.Errorf("o health não disse O QUE está degradado: %v", degraded)
	}

	// Com catálogo, volta a "ok". Isto prova o ANÚNCIO, não que o catálogo
	// esteja correto — quem prova isso é a validação de schema do `catalog`.
	s.primeCatalogs(&engine.Catalogs{})
	if healthy := healthBody(t, s); healthy["status"] != "ok" {
		t.Fatalf("servidor inteiro respondeu %v", healthy)
	}
}

func healthBody(t *testing.T, s *Server) map[string]any {
	t.Helper()
	rec := httptest.NewRecorder()
	s.Router().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health respondeu %d — reiniciar não conserta arquivo faltando", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("corpo do health: %v", err)
	}
	return body
}

// O descanso do grupo CONTA quem não descansou.
//
// Best-effort por personagem continua certo — uma ficha que falha não pode
// impedir o descanso das outras quatro. O que não pode é o silêncio: engolir o
// erro faz o mestre ler "descansou" com duas de cinco fichas de fora.
func TestPartyRestCountsWhoActuallyRested(t *testing.T) {
	s := newTestServer(t)
	gm := seedUser(t, s, "gm@t.com")
	campaignID := seedCampaign(t, s, gm)
	sid := seedSession(t, s, campaignID)
	hero := seedCharacter(t, s, gm, "Tanque")
	seedMember(t, s, campaignID, hero)
	who := app.Caller{ID: gm}
	ctx := context.Background()

	done, total, err := s.restParty().ExpireScene(ctx, who, campaignID, sid)
	if err != nil || total != 1 || done != 1 {
		t.Fatalf("descanso saudável deu done=%d total=%d err=%v", done, total, err)
	}

	// A linha do tempo da ficha fica ilegível no meio do descanso do grupo: o decisor refaz a ficha dela, e não
	// das tabelas, então é ali que a falha tem de estar para a ficha falhar.
	if _, err := s.pools.Writes.Exec("UPDATE facts SET payload = 'ilegível' WHERE characterId = ?", hero); err != nil {
		t.Fatalf("estragar a linha do tempo: %v", err)
	}
	done, total, err = s.restParty().ExpireScene(ctx, who, campaignID, sid)

	if err != nil {
		t.Fatalf("uma ficha que falha não pode derrubar o descanso inteiro: %v", err)
	}
	if total != 1 {
		t.Errorf("o total deixou de contar o grupo: %d", total)
	}
	if done != 0 {
		t.Errorf("contou %d como descansados, e nenhum descansou — é o mestre lendo uma verdade pela metade", done)
	}
}

// O backup automático guarda os N últimos e apaga o resto.
//
// A retenção é parte do recurso: sem ela, backup diário enche o disco do dono
// em silêncio, o que é uma forma nova de perder a mesa.
func TestBackupPruningKeepsTheNewest(t *testing.T) {
	s := newTestServer(t)
	s.cfg.BackupDir = t.TempDir()
	s.cfg.BackupKeep = 2
	ctx := context.Background()

	// Três snapshots com carimbo de hora distinto — o nome do arquivo carrega a
	// data, então precisam ser horas diferentes para não colidir.
	base := time.Date(2026, 8, 18, 3, 0, 0, 0, time.UTC)
	names := []string{}
	for i := 0; i < 3; i++ {
		name, err := s.adminHost().backupDatabase(ctx, base.Add(time.Duration(i)*time.Hour))
		if err != nil {
			t.Fatalf("backup %d: %v", i, err)
		}
		names = append(names, name)
	}

	s.pruneBackups()

	remaining := s.adminHost().listBackups()
	if len(remaining) != 2 {
		t.Fatalf("sobraram %d backups, esperava 2: %+v", len(remaining), remaining)
	}
	// O mais ANTIGO é quem sai.
	for _, b := range remaining {
		if b.Name == names[0] {
			t.Errorf("o backup mais antigo sobreviveu à poda: %s", b.Name)
		}
	}
}

// Um arquivo que não é backup não vira candidato a ser apagado: a poda só
// alcança o que a própria listagem reconhece.
func TestBackupPruningIgnoresStrangers(t *testing.T) {
	s := newTestServer(t)
	s.cfg.BackupDir = t.TempDir()
	s.cfg.BackupKeep = 1
	intruder := filepath.Join(s.cfg.BackupDir, "anotacoes-do-mestre.txt")
	if err := os.WriteFile(intruder, []byte("a taverna pega fogo"), 0o644); err != nil {
		t.Fatalf("escrever intruso: %v", err)
	}

	base := time.Date(2026, 8, 18, 3, 0, 0, 0, time.UTC)
	for i := 0; i < 2; i++ {
		if _, err := s.adminHost().backupDatabase(context.Background(), base.Add(time.Duration(i)*time.Hour)); err != nil {
			t.Fatalf("backup %d: %v", i, err)
		}
	}
	s.pruneBackups()

	if _, err := os.Stat(intruder); err != nil {
		t.Errorf("a poda apagou um arquivo que não é backup: %v", err)
	}
}

// Intervalo (ou teto) zero DESLIGA o automático, sem laço nenhum girando: a
// mesa é do dono, e ele pode não querer backup automático.
func TestBackupSchedulerStaysOffWhenDisabled(t *testing.T) {
	s := newTestServer(t)
	s.cfg.BackupDir = t.TempDir()
	s.cfg.BackupEvery = 0

	pronto := make(chan struct{})
	go func() { s.ScheduleBackups(context.Background()); close(pronto) }()

	select {
	case <-pronto:
	case <-time.After(2 * time.Second):
		t.Fatal("o agendador ficou girando com o backup desligado")
	}
	if n := len(s.adminHost().listBackups()); n != 0 {
		t.Errorf("fez %d backups com o automático desligado", n)
	}
}

// UMA FICHA CUJO ESPELHO NÃO ATUALIZOU NÃO CONTA COMO DESCANSADA (ALE-372).
//
// O descanso de uma ficha são TRÊS gravações: encerrar o dia, curar, e espelhar
// os vitais na linha da fila. As duas primeiras já reprovavam a ficha ao
// falhar; a terceira ia para o chão — sem nem um `_ =` para um `grep` achar.
//
// A tentação é tratá-la como menos grave, porque a ficha já foi gravada e a
// linha da fila é só o espelho dela. É o contrário: o que a mesa OLHA para
// decidir quem cura e quem apanha é a FILA, então um espelho parado é a mentira
// chegando exatamente onde ela custa — e o ack dizia "1 de 1" por cima dela.
//
// # A sabotagem precisa ser CIRÚRGICA, e as óbvias não servem
//
// Derrubar uma tabela da ficha faz o `EndDay` falhar primeiro, e o caso mediria
// o passo errado. Derrubar a `sessions` mata a AUTORIZAÇÃO, que lê a mesma
// linha antes do laço começar — o gesto volta erro e nunca chega ao espelho.
//
// O que isola o terceiro passo é um GATILHO: a leitura da sessão continua
// funcionando (a autorização passa, o estado é lido), e só o UPDATE aborta. É
// exatamente o disco recusando a gravação do retrato, sem tocar em mais nada.
func TestAPartyRestWithAStaleMirrorDoesNotCount(t *testing.T) {
	s := newTestServer(t)
	gm := seedUser(t, s, "gm@t.com")
	campaignID := seedCampaign(t, s, gm)
	sid := seedSession(t, s, campaignID)
	hero := seedCharacter(t, s, gm, "Tanque")
	seedMember(t, s, campaignID, hero)
	who := app.Caller{ID: gm}
	ctx := context.Background()

	// O espelho só EXISTE se o personagem estiver na fila — sem linha não há o
	// que espelhar, e o `mirrorToTracker` devolve nil sem tocar no banco. Sem
	// esta montagem o caso passaria verde medindo o caminho que não falha.
	if _, err := s.sessions.AddInitiativeEntry(ctx, sid, sheetCombatant("Tanque", 12, hero)); err != nil {
		t.Fatalf("pôr o herói na fila: %v", err)
	}

	// O CONTROLE: com o disco saudável a ficha conta.
	done, total, err := s.restParty().RestForTheDay(ctx, who, campaignID, sid, "normal")
	if err != nil || total != 1 || done != 1 {
		t.Fatalf("o controle falhou: done=%d total=%d err=%v", done, total, err)
	}
	// O segundo descanso tem de MUDAR a fila: descansado de novo sem ter perdido nada, o espelho não muda,
	// a sessão não se grava, e o gatilho abaixo nunca dispararia.
	hurt := int64(-3)
	if _, err := s.sessions.DeltaCharacterVitals(ctx, sid, hero, &hurt, nil, 0); err != nil {
		t.Fatalf("ferir o herói: %v", err)
	}

	if _, err := s.pools.Writes.Exec(`CREATE TRIGGER o_disco_recusa BEFORE UPDATE ON sessions
		BEGIN SELECT RAISE(ABORT, 'o disco recusou a gravação do retrato'); END;`); err != nil {
		t.Fatalf("armar o gatilho: %v", err)
	}

	done, total, err = s.restParty().RestForTheDay(ctx, who, campaignID, sid, "normal")

	if err != nil {
		t.Fatalf("uma ficha que falha não pode derrubar o descanso inteiro: %v", err)
	}
	if total != 1 {
		t.Errorf("o total deixou de contar o grupo: %d", total)
	}
	if done != 0 {
		t.Errorf("contou %d de %d como descansados com o espelho parado — o mestre lê "+
			"que a mesa está em dia e escolhe alvo pelo PV de antes", done, total)
	}
}

// refusesBoardWrites faz a gravação de tabuleiro FALHAR com a leitura de pé: um gatilho que recusa o
// INSERT e o UPDATE em `open_boards`. Derrubar a tabela matava a leitura junto, e o tabuleiro se lê
// sempre do banco — a sabotagem tem de ser a escrita, que é como o defeito fica invisível.
func refusesBoardWrites(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, verb := range []string{"INSERT", "UPDATE", "DELETE"} {
		if _, err := db.Exec("CREATE TRIGGER refuse_open_boards_" + strings.ToLower(verb) + " BEFORE " + verb +
			" ON open_boards BEGIN SELECT RAISE(ABORT, 'open_boards recusou a gravação'); END"); err != nil {
			t.Fatalf("armar a recusa da gravação: %v", err)
		}
	}
}
