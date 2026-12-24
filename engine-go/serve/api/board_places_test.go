package api

import (
	"t20engine/app"
	"t20engine/domain/board"
	"t20engine/domain/live"

	"context"

	"t20engine/app/boards"

	"strings"
	"testing"

	"t20engine/infra/events"
)

/*
Lugares da crônica: o ciclo que a mesa vive — montar, encerrar, voltar semana que
vem e achar tudo onde estava.
*/

// closesTheTab encerra a aba sem guardar a cena, para o caso que não é sobre o acervo.
func closesTheTab(ctx context.Context, store *boards.Store, sessionID int64, boardID string) error {
	_, err := store.EndScene(ctx, sessionID, boardID,
		func(context.Context, *board.BoardState) (func(context.Context) error, error) {
			return func(context.Context) error { return nil }, nil
		})
	return err
}

// archivesPlace guarda a cena no acervo sem fechar a aba: decide e grava, como o `boards.EndScene` faz ao encerrar.
func archivesPlace(ctx context.Context, s *Server, who app.Caller, campaignID int64, scene *board.BoardState) error {
	record, err := s.campaignCommands().ArchivePlace(ctx, who, campaignID, scene)
	if err != nil {
		return err
	}
	return s.gestureTx.Do(ctx, "guardar o lugar", record)
}

// reopensPlace é o "Reabrir" da Mesa: a cena guardada que o acervo da campanha devolve, numa aba nova.
func reopensPlace(ctx context.Context, s *Server, campaignID, sessionID, placeID int64) (*board.BoardState, error) {
	scene, err := s.campaignReads().StoredScene(ctx, campaignID, placeID)
	if err != nil {
		return nil, err
	}
	return s.boards.OpenPlace(ctx, sessionID, scene)
}

func mesaComTaverna(t *testing.T) (*Server, int64, int64) {
	t.Helper()
	s := newTestServer(t)
	campaign := seedCampaign(t, s, seedUser(t, s, "gm@t.com"))
	session := seedSession(t, s, campaign)
	ctx := context.Background()

	s.boards.Open(ctx, session, "Taverna do Javali", "tavern")
	if _, err := s.boards.AddToken(ctx, session, defaultTab, board.BoardToken{Label: "Ogro", X: 3, Y: 4, Footprint: 2}); err != nil {
		t.Fatalf("adicionar peça: %v", err)
	}
	return s, campaign, session
}

func TestEndingArchivesTheSceneInsteadOfDestroyingIt(t *testing.T) {
	s, campaign, session := mesaComTaverna(t)
	ctx := context.Background()

	if err := archivesPlace(ctx, s, masterOf(t, s, campaign), campaign, boardRead(s.boards.Get(ctx, session, defaultTab))); err != nil {
		t.Fatalf("arquivar: %v", err)
	}
	if err := closesTheTab(ctx, s.boards, session, defaultTab); err != nil {
		t.Fatalf("encerrar o tabuleiro: %v", err)
	}

	places := s.campaignReads().Places(ctx, campaign)
	if len(places) != 1 {
		t.Fatalf("depois de encerrar, a crônica tem %d lugares: %+v", len(places), places)
	}
	if places[0].Name != "Taverna do Javali" {
		t.Errorf("o lugar guardado se chama %q", places[0].Name)
	}
	// A contagem existe para o mestre escolher onde jogar sem baixar o acervo.
	if places[0].Tokens != 1 {
		t.Errorf("a taverna guardada tem %d peças, esperado 1", places[0].Tokens)
	}
	// E a mesa fica MESMO sem tabuleiro: arquivar não é deixar a cena aberta.
	if b := boardRead(s.boards.Get(ctx, session, defaultTab)); b != nil {
		t.Errorf("a sessão continuou com tabuleiro depois de encerrar: %+v", b)
	}
}

func TestReopeningBringsTheTokensBackWhereTheyWere(t *testing.T) {
	s, campaign, session := mesaComTaverna(t)
	ctx := context.Background()
	if err := archivesPlace(ctx, s, masterOf(t, s, campaign), campaign, boardRead(s.boards.Get(ctx, session, defaultTab))); err != nil {
		t.Fatalf("arquivar: %v", err)
	}
	if err := closesTheTab(ctx, s.boards, session, defaultTab); err != nil {
		t.Fatalf("encerrar o tabuleiro: %v", err)
	}
	saved := s.campaignReads().Places(ctx, campaign)[0]

	back, err := reopensPlace(ctx, s, campaign, session, saved.ID)
	if err != nil {
		t.Fatalf("reabrir: %v", err)
	}

	if back.Place != "Taverna do Javali" {
		t.Errorf("reabriu como %q", back.Place)
	}
	if len(back.Tokens) != 1 || back.Tokens[0].X != 3 || back.Tokens[0].Y != 4 {
		t.Fatalf("as peças não voltaram onde estavam: %+v", back.Tokens)
	}
	if back.Tokens[0].Footprint != 2 {
		t.Errorf("o tamanho da peça se perdeu: %d", back.Tokens[0].Footprint)
	}
}

// Encerrar a MESMA taverna de novo sobrescreve: quem reabre, move duas peças e
// encerra espera UMA taverna, não uma pilha de tavernas quase iguais.
func TestArchivingTwiceDoesNotStackTheSamePlace(t *testing.T) {
	s, campaign, session := mesaComTaverna(t)
	ctx := context.Background()

	if err := archivesPlace(ctx, s, masterOf(t, s, campaign), campaign, boardRead(s.boards.Get(ctx, session, defaultTab))); err != nil {
		t.Fatalf("arquivar: %v", err)
	}
	if _, err := s.boards.AddToken(ctx, session, defaultTab, board.BoardToken{Label: "Bandido", X: 9, Y: 9}); err != nil {
		t.Fatalf("segunda peça: %v", err)
	}
	if err := archivesPlace(ctx, s, masterOf(t, s, campaign), campaign, boardRead(s.boards.Get(ctx, session, defaultTab))); err != nil {
		t.Fatalf("arquivar de novo: %v", err)
	}

	places := s.campaignReads().Places(ctx, campaign)
	if len(places) != 1 {
		t.Fatalf("a crônica ficou com %d tavernas: %+v", len(places), places)
	}
	if places[0].Tokens != 2 {
		t.Errorf("o lugar guardou %d peças, esperado 2 (a versão mais recente)", places[0].Tokens)
	}
}

// O provisório é de uma cena que já acabou: a mesa que reabre a taverna não
// deve nada a um movimento proposto na semana passada.
func TestThePendingMoveDoesNotComeBackWithThePlace(t *testing.T) {
	s, campaign, session := mesaComTaverna(t)
	ctx := context.Background()
	opened := boardRead(s.boards.Get(ctx, session, defaultTab))
	opened.Pending = &board.PendingMove{TokenID: "t1", Cost: 3, Budget: 6}

	if err := archivesPlace(ctx, s, masterOf(t, s, campaign), campaign, opened); err != nil {
		t.Fatalf("arquivar: %v", err)
	}
	if err := closesTheTab(ctx, s.boards, session, defaultTab); err != nil {
		t.Fatalf("encerrar o tabuleiro: %v", err)
	}
	back, err := reopensPlace(ctx, s, campaign, session, s.campaignReads().Places(ctx, campaign)[0].ID)
	if err != nil {
		t.Fatalf("reabrir: %v", err)
	}

	if back.Pending != nil {
		t.Errorf("o provisório voltou junto com o lugar: %+v", back.Pending)
	}
}

// O id do lugar vem do cliente: sem conferir a crônica, um mestre apagaria a
// cena de OUTRA mesa mandando um id que não é dele.
func TestAPlaceFromAnotherCampaignCannotBeDeleted(t *testing.T) {
	s, campaign, session := mesaComTaverna(t)
	ctx := context.Background()
	if err := archivesPlace(ctx, s, masterOf(t, s, campaign), campaign, boardRead(s.boards.Get(ctx, session, defaultTab))); err != nil {
		t.Fatalf("arquivar: %v", err)
	}
	saved := s.campaignReads().Places(ctx, campaign)[0]
	other := seedCampaign(t, s, seedUser(t, s, "outro@t.com"))

	if err := s.campaignCommands().RemovePlace(ctx, masterOf(t, s, other), other, saved.ID); err == nil {
		t.Fatal("apagou o lugar de outra crônica")
	}
	if len(s.campaignReads().Places(ctx, campaign)) != 1 {
		t.Error("o lugar sumiu mesmo com a recusa")
	}
}

/*
NÃO existe aqui um caso "trocar de cena arquiva a que estava na mesa". Ele
existiu e afirmava o OPOSTO do produto — reabrir acrescenta uma ABA, e a cena da
mesa continua onde estava —, e ficava verde porque dirigia uma porta morta
(`ShowPlace`) que ainda respondia. Quem for recriá-lo está recriando a mentira.
*/
// O id do lugar vem do cliente, e o `OpenPlace` é a porta VIVA: sem conferir a
// crônica, um mestre puxaria para a própria mesa a cena de OUTRA campanha.
//
// A regra já esteve presa só no `ShowPlace`, que rota nenhuma chama: o verde era
// sobre a porta MORTA, e apagá-la como código morto levaria junto a única prova.
func TestASceneFromAnotherCampaignCannotReachTheTableThroughOpenPlace(t *testing.T) {
	s, campaign, session := mesaComTaverna(t)
	ctx := context.Background()
	neighbourCampaign := seedCampaign(t, s, seedUser(t, s, "vizinho-openplace@t.com"))
	if err := archivesPlace(ctx, s, masterOf(t, s, neighbourCampaign), neighbourCampaign, &board.BoardState{Version: 1, Place: "Cripta alheia"}); err != nil {
		t.Fatalf("guardar a cena da outra mesa: %v", err)
	}
	theirPlace := s.campaignReads().Places(ctx, neighbourCampaign)[0]

	if _, err := reopensPlace(ctx, s, campaign, session, theirPlace.ID); err == nil {
		t.Fatal("abriu na mesa a cena de outra crônica")
	}
	if onTable := boardRead(s.boards.Get(ctx, session, defaultTab)); onTable == nil || onTable.Place != "Taverna do Javali" {
		t.Errorf("a recusa mexeu na cena que estava na mesa: %+v", onTable)
	}

	// O CONTROLE, e sem ele o guarda não vale nada: um `OpenPlace` que recusasse
	// TODO lugar passaria nas asserções acima. O da própria crônica tem de abrir.
	if err := archivesPlace(ctx, s, masterOf(t, s, campaign), campaign, boardRead(s.boards.Get(ctx, session, defaultTab))); err != nil {
		t.Fatalf("arquivar a taverna: %v", err)
	}
	myPlace := placeNamed(t, s.campaignReads().Places(ctx, campaign), "Taverna do Javali")
	if _, err := reopensPlace(ctx, s, campaign, session, myPlace.ID); err != nil {
		t.Fatalf("o lugar da PRÓPRIA crônica foi recusado: %v", err)
	}
}

func placeNamed(t *testing.T, places []board.Place, name string) board.Place {
	t.Helper()
	for _, place := range places {
		if place.Name == name {
			return place
		}
	}
	t.Fatalf("%q não está no acervo: %+v", name, places)
	return board.Place{}
}

/*
Montar o lugar sem pôr nada na mesa. A porta é o `EditPlace`: ele lê a cena
guardada, aplica um gesto do rascunho e a grava, num comando só.
*/

// A cena montada volta inteira na próxima vez que o mestre a abrir — e a peça
// nova, que nasceu sem id no cliente, ganha um.
func TestBuildingThePlaceStoresTheSceneWithAnIdForTheNewToken(t *testing.T) {
	s, campaign, session := mesaComTaverna(t)
	ctx := context.Background()
	crypt, err := s.campaignCommands().CreatePlace(ctx, masterOf(t, s, campaign), campaign, "Cripta de Thwor", "crypt")
	if err != nil {
		t.Fatalf("criar a cripta: %v", err)
	}

	if _, err := s.campaignCommands().EditPlace(ctx, masterOf(t, s, campaign), campaign, crypt.ID, func(b *board.BoardState) error {
		b.Place = "nome que o cliente inventou"
		b.Tokens = []board.BoardToken{{Label: "Necromante", X: 4, Y: 4, Footprint: 2}}
		return nil
	}); err != nil {
		t.Fatalf("guardar a cena montada: %v", err)
	}

	back, err := s.campaignReads().PlaceScene(ctx, campaign, crypt.ID)
	if err != nil {
		t.Fatalf("reabrir para montar: %v", err)
	}
	if len(back.Tokens) != 1 || back.Tokens[0].Label != "Necromante" {
		t.Fatalf("a cena montada não voltou: %+v", back.Tokens)
	}
	if back.Tokens[0].ID == "" {
		t.Error("a peça nova voltou sem id: nada consegue selecioná-la depois")
	}
	// O NOME é da coluna: o rascunho não renomeia o lugar por baixo do pano.
	if back.Place != "Cripta de Thwor" {
		t.Errorf("o lugar passou a se chamar %q", back.Place)
	}
	// E a MESA não foi tocada: montar é preparação.
	if onTable := boardRead(s.boards.Get(ctx, session, defaultTab)); onTable == nil || len(onTable.Tokens) != 1 {
		t.Errorf("montar o lugar mexeu na cena que está na mesa: %+v", onTable)
	}
}

// A mesma posse do apagar e do mostrar à mesa: o id vem do cliente.
func TestAPlaceFromAnotherCampaignCannotBeBuilt(t *testing.T) {
	s, campaign, _ := mesaComTaverna(t)
	ctx := context.Background()
	other := seedCampaign(t, s, seedUser(t, s, "vizinha@t.com"))
	if err := archivesPlace(ctx, s, masterOf(t, s, other), other, &board.BoardState{Version: 1, Place: "Cripta alheia"}); err != nil {
		t.Fatalf("guardar a cena da outra mesa: %v", err)
	}
	foreign := s.campaignReads().Places(ctx, other)[0]

	if _, err := s.campaignReads().PlaceScene(ctx, campaign, foreign.ID); err == nil {
		t.Error("leu a cena de outra crônica")
	}
	if _, err := s.campaignCommands().EditPlace(ctx, masterOf(t, s, campaign), campaign, foreign.ID, func(*board.BoardState) error { return nil }); err == nil {
		t.Error("escreveu na cena de outra crônica")
	}
}

/*
O RASCUNHO DE LUGAR: montar a próxima cena FORA da sessão. Ele convive com a
CORTINA e não a substitui — a cortina é durante a sessão, com a mesa presente; o
rascunho é na quinta-feira, sem ninguém conectado.

O gesto do rascunho é o MESMO gesto do tabuleiro vivo, apontado para o acervo em
vez de para a mesa. Por isso ele não ganhou protocolo próprio: cada gesto lê a
cena guardada, aplica a MESMA função pura que a mesa aplica, e grava de volta.
*/

// O gesto do rascunho muda o acervo e NÃO toca na mesa — que é a issue inteira.
//
// A taverna fica ABERTA na mesa durante o caso todo, e o que se monta é a
// cripta: é o cenário da issue, não um arranjo. O mestre prepara sábado enquanto
// a mesa de hoje continua onde está.
func TestEditingThePlaceDraftChangesTheArchiveAndNotTheTable(t *testing.T) {
	s, campaign, session := mesaComTaverna(t)
	ctx := context.Background()
	crypt, err := s.campaignCommands().CreatePlace(ctx, masterOf(t, s, campaign), campaign, "Cripta de Thwor", "crypt")
	if err != nil {
		t.Fatalf("criar a cripta: %v", err)
	}

	scene, err := s.campaignCommands().EditPlace(ctx, masterOf(t, s, campaign), campaign, crypt.ID, func(b *board.BoardState) error {
		return board.AddToken(b, board.BoardToken{
			Label: "Necromante", X: 4, Y: 4, Footprint: 2,
		}, s.boards.NewID)
	})
	if err != nil {
		t.Fatalf("montar o rascunho: %v", err)
	}
	if len(scene.Tokens) != 1 {
		t.Fatalf("o rascunho voltou com %d peças, esperado 1: %+v", len(scene.Tokens), scene.Tokens)
	}

	// GRAVOU: a próxima abertura acha a peça, e não só a resposta deste gesto.
	back, err := s.campaignReads().PlaceScene(ctx, campaign, crypt.ID)
	if err != nil {
		t.Fatalf("reabrir o rascunho: %v", err)
	}
	if len(back.Tokens) != 1 || back.Tokens[0].Label != "Necromante" {
		t.Errorf("o gesto não ficou gravado: %+v", back.Tokens)
	}
	// E a MESA continua com a peça que ela tinha: preparar não é jogar.
	if onTable := boardRead(s.boards.Get(ctx, session, defaultTab)); onTable == nil || len(onTable.Tokens) != 1 {
		t.Errorf("montar o rascunho mexeu na cena que está na mesa: %+v", onTable)
	}
	if onTable := boardRead(s.boards.Get(ctx, session, defaultTab)); onTable != nil && onTable.Place != "Taverna do Javali" {
		t.Errorf("a cena da mesa virou outra: %q", onTable.Place)
	}
}

// A conferência da gravação do acervo vale pelo caminho do gesto: uma
// mutação que produzisse coordenada absurda é recusada, e o acervo não muda.
func TestAPlaceDraftGestureThatProducesAnAbsurdCoordinateIsRefused(t *testing.T) {
	s, campaign, _ := mesaComTaverna(t)
	ctx := context.Background()
	crypt, err := s.campaignCommands().CreatePlace(ctx, masterOf(t, s, campaign), campaign, "Cripta de Thwor", "crypt")
	if err != nil {
		t.Fatalf("criar a cripta: %v", err)
	}
	if _, err := s.campaignCommands().EditPlace(ctx, masterOf(t, s, campaign), campaign, crypt.ID, func(b *board.BoardState) error {
		return board.AddToken(b, board.BoardToken{Label: "Porta", X: 3, Y: 3}, s.boards.NewID)
	}); err != nil {
		t.Fatalf("semear a peça: %v", err)
	}

	_, err = s.campaignCommands().EditPlace(ctx, masterOf(t, s, campaign), campaign, crypt.ID, func(b *board.BoardState) error {
		b.Tokens[0].X = 9_000_000
		return nil
	})

	if err == nil {
		t.Fatal("o gesto do rascunho gravou uma peça fora do limite de sanidade")
	}
	if !strings.Contains(err.Error(), "9000000") {
		t.Errorf("o erro não diz o valor ofensor: %v", err)
	}
	if back, _ := s.campaignReads().PlaceScene(ctx, campaign, crypt.ID); back.Tokens[0].X != 3 {
		t.Errorf("a recusa deixou o acervo mexido: a peça está em x=%d", back.Tokens[0].X)
	}
}

// O lugar ABERTO numa mesa NÃO se monta: seriam duas verdades sobre onde as
// peças estão, e o `Archive` da aba que encerrasse apagaria o rascunho em
// silêncio. Mesma decisão que o acervo já toma com o apagar.
func TestThePlaceOpenOnALiveTableRefusesTheDraft(t *testing.T) {
	s, campaign, session := mesaComTaverna(t)
	ctx := context.Background()
	// A taverna vai para o acervo E CONTINUA na mesa — que é o estado normal de
	// uma sessão em andamento, não um arranjo do teste.
	if err := archivesPlace(ctx, s, masterOf(t, s, campaign), campaign, boardRead(s.boards.Get(ctx, session, defaultTab))); err != nil {
		t.Fatalf("guardar a taverna: %v", err)
	}
	place := s.campaignReads().Places(ctx, campaign)[0]

	_, err := s.campaignCommands().EditPlace(ctx, masterOf(t, s, campaign), campaign, place.ID, func(b *board.BoardState) error {
		b.Tokens = nil
		return nil
	})

	if err == nil {
		t.Fatal("montou o rascunho de um lugar que está numa mesa")
	}
	if !strings.Contains(err.Error(), "Taverna do Javali") {
		t.Errorf("o erro não diz QUAL lugar está na mesa: %v", err)
	}
	// CONTROLE: outro lugar, na mesma campanha, é montado sem reclamação. Sem
	// ele, uma recusa por qualquer outro motivo — id errado, campanha errada —
	// passaria por "o guarda funcionou".
	crypt, err := s.campaignCommands().CreatePlace(ctx, masterOf(t, s, campaign), campaign, "Cripta de Thwor", "crypt")
	if err != nil {
		t.Fatalf("criar a cripta: %v", err)
	}
	if _, err := s.campaignCommands().EditPlace(ctx, masterOf(t, s, campaign), campaign, crypt.ID, func(b *board.BoardState) error {
		return nil
	}); err != nil {
		t.Fatalf("o lugar que NÃO está na mesa foi recusado: %v", err)
	}
}

// A trava pega o tabuleiro opened num processo ANTERIOR, pelo disco.
//
// O caso de cima passa pela MEMÓRIA — a taverna está no mapa deste store. Este
// prova a outra fonte, e ela não é redundância: depois de um reinício o mapa
// nasce vazio, e uma trava que só olhasse a memória deixaria montar tudo. A
// segunda `boards.Store` sobre as MESMAS consultas é literalmente o processo que
// subiu de novo e não sabe de nada.
func TestThePlaceOpenBeforeARestartStillRefusesTheDraft(t *testing.T) {
	s, campaign, session := mesaComTaverna(t)
	ctx := context.Background()
	if err := archivesPlace(ctx, s, masterOf(t, s, campaign), campaign, boardRead(s.boards.Get(ctx, session, defaultTab))); err != nil {
		t.Fatalf("guardar a taverna: %v", err)
	}
	place := s.campaignReads().Places(ctx, campaign)[0]
	// A GRAVAÇÃO acontece DENTRO do gesto desde a ALE-375: chegar aqui sem erro
	// já quer dizer que o disco sabe da taverna.

	afterRestart := boards.NewStore(s.gestureTx, boards.NewSnapshots(s.gestureTx), s.boards.NewID, &events.Bus{})
	_, err := s.campaignCommands().EditPlace(ctx, masterOf(t, s, campaign), campaign, place.ID, func(b *board.BoardState) error {
		b.Tokens = nil
		return nil
	})

	if err == nil {
		t.Fatal("depois do reinício, montou o rascunho de um lugar que está numa mesa")
	}
	if !strings.Contains(err.Error(), "Taverna do Javali") {
		t.Errorf("o erro não diz QUAL lugar está na mesa: %v", err)
	}
	// O CONTROLE do controle: o store novo está mesmo vazio de memória, então
	// quem pegou só pode ter sido o disco.
	if len(boardsRead(afterRestart.OpenBoards(ctx, session))) == 0 {
		t.Fatal("o store novo não hidratou nada — o caso mediu outra coisa")
	}
}

// O lugar NOVO nasce vazio, com o chão escolhido, e já aparece no acervo — é o
// caso da issue: preparar a cripta sem ter jogado ela antes.
func TestANewPlaceIsBornEmptyWithTheChosenGround(t *testing.T) {
	s, campaign, _ := mesaComTaverna(t)
	ctx := context.Background()

	place, err := s.campaignCommands().CreatePlace(ctx, masterOf(t, s, campaign), campaign, "Cripta de Thwor", "crypt")
	if err != nil {
		t.Fatalf("criar o lugar: %v", err)
	}
	if place.Tokens != 0 {
		t.Errorf("o lugar novo nasceu com %d peças", place.Tokens)
	}
	scene, err := s.campaignReads().PlaceScene(ctx, campaign, place.ID)
	if err != nil {
		t.Fatalf("abrir o lugar novo: %v", err)
	}
	if scene.Terrain != "crypt" {
		t.Errorf("o chão escolhido não ficou: %q", scene.Terrain)
	}
	if len(s.campaignReads().Places(ctx, campaign)) != 1 {
		t.Errorf("o lugar novo não entrou no acervo: %+v", s.campaignReads().Places(ctx, campaign))
	}
}

// O NOME é a identidade do lugar na campanha (ver o `Archive`): pedir um lugar
// novo com o nome de um que já existe leva ÀQUELE, e não cria um segundo quase
// igual. É a mesma conta que encerrar a taverna duas vezes faz.
func TestANewPlaceWithAnExistingNameOpensThatOne(t *testing.T) {
	s, campaign, session := mesaComTaverna(t)
	ctx := context.Background()
	if err := archivesPlace(ctx, s, masterOf(t, s, campaign), campaign, boardRead(s.boards.Get(ctx, session, defaultTab))); err != nil {
		t.Fatalf("guardar a taverna: %v", err)
	}
	saved := s.campaignReads().Places(ctx, campaign)[0]

	place, err := s.campaignCommands().CreatePlace(ctx, masterOf(t, s, campaign), campaign, "Taverna do Javali", "crypt")
	if err != nil {
		t.Fatalf("pedir o lugar de nome repetido: %v", err)
	}
	if place.ID != saved.ID {
		t.Errorf("nasceu um segundo lugar (%d) com o nome do primeiro (%d)", place.ID, saved.ID)
	}
	if len(s.campaignReads().Places(ctx, campaign)) != 1 {
		t.Errorf("o acervo ficou com dois lugares de mesmo nome: %+v", s.campaignReads().Places(ctx, campaign))
	}
	// E a cena guardada NÃO foi zerada pelo pedido: a peça continua lá.
	scene, _ := s.campaignReads().PlaceScene(ctx, campaign, place.ID)
	if len(scene.Tokens) != 1 {
		t.Errorf("pedir o nome repetido apagou a cena guardada: %+v", scene.Tokens)
	}
}

// Este caso nasceu VERMELHO: o `CreatePlace` gravava o `terrain` que chegasse do
// formulário sem passar pelo catálogo, e a cena — que filtra — só corrigia o
// que ELA desenhava. Um cliente velho postando `pedra` gravava `pedra`, e a
// classe `ground-pedra` não existe na folha: o mapa abre sem textura, sem erro
// em lugar nenhum.
func TestAPlaceRefusesAGroundTheStylesheetCannotPaint(t *testing.T) {
	s, campaign, _ := mesaComTaverna(t)
	ctx := context.Background()

	place, err := s.campaignCommands().CreatePlace(ctx, masterOf(t, s, campaign), campaign, "Cripta do guarda", "pedra")
	if err != nil {
		t.Fatalf("criar o lugar: %v", err)
	}
	scene, err := s.campaignReads().PlaceScene(ctx, campaign, place.ID)
	if err != nil {
		t.Fatalf("abrir o lugar: %v", err)
	}
	if scene.Terrain != board.DefaultGround() {
		t.Errorf("o chão gravado foi %q, e a folha não sabe pintá-lo", scene.Terrain)
	}
}

// O VÍNCULO COM A FILA NÃO ATRAVESSA O ACERVO DA CAMPANHA (ALE-377).
//
// O `EntryID` é um id de LINHA DA FILA, e fila é da SESSÃO. O acervo é da
// CAMPANHA e não tem fila nenhuma — um id de sessão ali não quer dizer nada.
//
// Sem o corte, ele era gravado no blob e voltava intacto: MEDIDO numa sonda,
// uma peça reabria na sessão B apontando para uma linha da sessão A, numa fila
// com ZERO linhas. É o achado que mostrou que a fronteira quebrada é
// sessão × campanha, e não fila × tabuleiro.
func TestTheQueueLinkDoesNotCrossIntoTheCampaignArchive(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	gm := seedUser(t, s, "gm@t.com")
	campanha := seedCampaign(t, s, gm)
	sessaoA := seedSession(t, s, campanha)
	sessaoB := seedSession(t, s, campanha)

	fila, err := s.sessions.AddInitiativeEntry(ctx, sessaoA,
		live.InitiativeEntry{Label: "Ogro", Initiative: 15, Type: "npc"})
	if err != nil {
		t.Fatalf("pôr na fila da sessão A: %v", err)
	}
	linhaA := fila.Initiative[0].ID
	if _, err := s.boards.Open(ctx, sessaoA, "Taverna do Javali", "tavern"); err != nil {
		t.Fatalf("abrir o tabuleiro: %v", err)
	}
	if _, err := s.boards.AddToken(ctx, sessaoA, defaultTab,
		board.BoardToken{Label: "Ogro", X: 2, Y: 2, Kind: "npc", EntryID: &linhaA}); err != nil {
		t.Fatalf("pôr a peça: %v", err)
	}

	// O CONTROLE: na sessão A, com a fila dela, o vínculo VALE e fica.
	viva := boardRead(s.boards.Get(ctx, sessaoA, defaultTab))
	if viva.Tokens[0].EntryID == nil {
		t.Fatal("o controle falhou: a peça perdeu o vínculo na própria sessão")
	}

	if err := archivesPlace(ctx, s, masterOf(t, s, campanha), campanha, viva); err != nil {
		t.Fatalf("arquivar: %v", err)
	}
	// E O TABULEIRO VIVO NÃO PODE TER SIDO TOCADO pelo arquivamento: o mestre
	// arquiva no meio da cena, e a barra de PV das peças some se o vínculo sair.
	if depois := boardRead(s.boards.Get(ctx, sessaoA, defaultTab)); depois.Tokens[0].EntryID == nil {
		t.Error("arquivar desamarrou a peça da mesa VIVA")
	}

	lugares := s.campaignReads().Places(ctx, campanha)
	if len(lugares) == 0 {
		t.Fatal("o acervo ficou vazio: o caso não mediria nada")
	}
	reaberto, err := reopensPlace(ctx, s, campanha, sessaoB, lugares[0].ID)
	if err != nil {
		t.Fatalf("reabrir na sessão B: %v", err)
	}

	for _, tk := range reaberto.Tokens {
		if tk.EntryID != nil {
			t.Errorf("a peça %q voltou na sessão B apontando para %q — um id de linha "+
				"da sessão A, numa fila que tem %d linhas", tk.Label, *tk.EntryID,
				len(stateOf(t, s.sessions, sessaoB).Initiative))
		}
	}
}
