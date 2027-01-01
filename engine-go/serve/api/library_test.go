package api

import (
	"net/http"
	"strings"
	"testing"

	"t20engine/app"
	"t20engine/domain/board"
)

// keptIn envia uma imagem à conta do mestre pela Biblioteca e devolve o id dela.
func (f sceneFixture) keptIn(t *testing.T, name string) string {
	t.Helper()
	f.posts(t, f.gm, f.tableUrl()+"/biblioteca/imagens", mapUpload(t, name+".png", pictureNamed(t, name)))
	kept, err := f.s.accountReads().Pictures(t.Context(), f.gm)
	if err != nil {
		t.Fatal(err)
	}
	for _, picture := range kept {
		if picture.Name == name {
			return picture.ID
		}
	}
	t.Fatalf("a imagem %q não ficou na conta: %+v", name, kept)
	return ""
}

func TestTheLibraryOffersReadyPicturesOnlyToTheGm(t *testing.T) {
	f := newSceneFixture(t)
	f.seedOpenBoard(t, "grass")
	page := f.requests(t, f.gm, http.MethodGet, f.tableUrl()+"/biblioteca", "").Body.String()
	for _, want := range []string{"/static/library/goblin.svg", "background-image: url(/static/grounds/grass.webp?v=", "quem as fez", "Toby Allen", "CC BY-NC 4.0", "game-icons.net", "Nenhuma imagem sua ainda"} {
		if !strings.Contains(page, want) {
			t.Errorf("a Biblioteca não traz %q", want)
		}
	}
	if code := f.requests(t, f.player, http.MethodGet, f.tableUrl()+"/biblioteca", "").Code; code == http.StatusOK {
		t.Error("o jogador abriu a Biblioteca do mestre")
	}
	if code := f.requests(t, f.player, http.MethodPost, f.tableUrl()+"/biblioteca/imagens", "{}").Code; code != http.StatusForbidden {
		t.Errorf("o jogador enviou imagem pela Biblioteca: %d", code)
	}
}

func TestTheLibraryKeepsWhatTheGmSendsAndSaysWhyNot(t *testing.T) {
	f := newSceneFixture(t)
	f.seedOpenBoard(t, "stone")
	id := f.keptIn(t, "moinho")
	if page := f.requests(t, f.gm, http.MethodGet, f.tableUrl()+"/biblioteca", "").Body.String(); !strings.Contains(page, id) {
		t.Error("a imagem enviada não aparece em Minhas")
	}
	if refused := f.posts(t, f.gm, f.tableUrl()+"/biblioteca/imagens", mapUpload(t, "notas.txt", "isto não é imagem")); !strings.Contains(refused, "notas.txt") {
		t.Errorf("a recusa não diz qual arquivo: %.300s", refused)
	}
}

// Apagar diz antes onde a imagem está em uso, e depois ela sai da conta, da mesa e do lugar guardado — e só ela.
func TestErasingAPictureTakesItOffTheTablesAndPlaces(t *testing.T) {
	f := newSceneFixture(t)
	surfaces := f.mapSurfaces(t)
	table, draft := surfaces["mesa"], surfaces["rascunho"]
	id := f.keptIn(t, "moinho")
	other := f.keptIn(t, "ponte")
	f.posts(t, f.gm, table.gesture(""), `{"kept":"`+id+`","from":{"x":0,"y":0}}`)
	f.posts(t, f.gm, table.page+"/tabuleiro/pecas/nova", newPiece("Moleiro", "npc", "picture:"+id))
	f.posts(t, f.gm, table.page+"/tabuleiro/pecas/nova", newPiece("Barqueiro", "npc", "picture:"+other))
	f.posts(t, f.gm, draft.gesture(""), `{"kept":"`+id+`","from":{"x":0,"y":0}}`)

	gestures := f.tableUrl() + "/biblioteca/imagens/" + id
	warned := f.posts(t, f.gm, gestures+"/usos", "{}")
	for _, want := range []string{"Em uso em", "Cripta de Thwor (lugar", "mesa da sessão"} {
		if !strings.Contains(warned, want) {
			t.Errorf("o aviso não diz %q: %.400s", want, warned)
		}
	}
	if !board.ShowsPicture(table.board(), id) || !board.ShowsPicture(draft.board(), id) {
		t.Fatal("o primeiro toque já tirou a imagem")
	}

	f.posts(t, f.gm, gestures+"/apagar", "{}")
	if board.ShowsPicture(table.board(), id) || board.ShowsPicture(draft.board(), id) {
		t.Error("a imagem apagada continua na mesa ou no lugar")
	}
	if !board.ShowsPicture(table.board(), other) || len(table.board().Tokens) != 2 {
		t.Error("apagar uma imagem mexeu no que não era dela")
	}
	if kept, err := f.s.accountReads().Pictures(t.Context(), f.gm); err != nil || len(kept) != 1 || kept[0].ID != other {
		t.Errorf("a conta ficou com %+v (%v)", kept, err)
	}
	if code := f.requests(t, f.gm, http.MethodGet, "/imagens/"+id, "").Code; code == http.StatusOK {
		t.Error("os bytes da imagem que ninguém mostra ficaram no banco")
	}
}

func TestErasingAnUnusedPictureSaysOnlyThatItIsGone(t *testing.T) {
	f := newSceneFixture(t)
	f.seedOpenBoard(t, "stone")
	id := f.keptIn(t, "moinho")
	if warned := f.posts(t, f.gm, f.tableUrl()+"/biblioteca/imagens/"+id+"/usos", "{}"); strings.Contains(warned, "Em uso") || !strings.Contains(warned, "sai da sua conta") {
		t.Errorf("o aviso da imagem sem uso: %.300s", warned)
	}
	if refused := f.posts(t, f.gm, f.tableUrl()+"/biblioteca/imagens/"+strings.Repeat("a", 64)+"/apagar", "{}"); !strings.Contains(refused, "não está na sua conta") {
		t.Errorf("apagou a imagem que não é da conta: %.300s", refused)
	}
}

// Numa tela sem módulos, o menu da peça leva à página da Biblioteca, que já nasce à espera da imagem dela.
func TestTheLibraryPageOpensWaitingForThePiece(t *testing.T) {
	f := newSceneFixture(t)
	on := f.mapSurfaces(t)["mesa"]
	f.posts(t, f.gm, on.page+"/tabuleiro/pecas/nova", newPiece("Vulto", "npc", "ready:golem"))
	piece := pieceNamed(t, on.board(), "Vulto").ID
	address := on.page + "/biblioteca?peca=" + piece
	if page := f.requests(t, f.gm, http.MethodGet, on.page, "").Body.String(); !strings.Contains(page, address) {
		t.Error("o menu da peça não leva à Biblioteca")
	}
	waiting := f.requests(t, f.gm, http.MethodGet, address, "").Body.String()
	for _, want := range []string{"piece_for: &#34;" + piece, "piece_for_name: &#34;Vulto", "piece_image: &#34;ready:golem"} {
		if !strings.Contains(waiting, want) {
			t.Errorf("a página não espera a peça: falta %q", want)
		}
	}
}

// A campanha que mudou de dono continua com o mapa que o antigo pôs, mesmo depois de ele o apagar da conta.
func TestErasingAPictureSparesTheCampaignOfAnotherGm(t *testing.T) {
	f := newSceneFixture(t)
	on := f.mapSurfaces(t)["mesa"]
	id := f.keptIn(t, "moinho")
	f.posts(t, f.gm, on.gesture(""), `{"kept":"`+id+`","from":{"x":0,"y":0}}`)
	if _, err := f.s.pools.Writes.ExecContext(t.Context(), `UPDATE campaigns SET ownerId = ? WHERE id = ?`, f.player, f.campaignID); err != nil {
		t.Fatal(err)
	}
	if err := f.s.libraryShelf().Erase(t.Context(), app.Caller{ID: f.gm}, id); err != nil {
		t.Fatal(err)
	}
	if !board.ShowsPicture(on.board(), id) {
		t.Error("apagar da conta mexeu no tabuleiro de outro mestre")
	}
	if code := f.requests(t, f.gm, http.MethodGet, "/imagens/"+id, "").Code; code != http.StatusOK {
		t.Errorf("os bytes que o tabuleiro de outro mestre mostra sumiram: %d", code)
	}
}

// O rascunho tem a mesma estante. A resposta dele já traz o que mudou, porque ali não há fluxo.
func TestTheDraftHasTheSameLibrary(t *testing.T) {
	f := newSceneFixture(t)
	on := f.mapSurfaces(t)["rascunho"]
	if page := f.requests(t, f.gm, http.MethodGet, on.page, "").Body.String(); !strings.Contains(page, "/static/library/goblin.svg") {
		t.Error("a página do rascunho não traz a Biblioteca")
	}
	id := f.keptIn(t, "moinho")
	if answer := f.posts(t, f.gm, on.page+"/biblioteca/imagens", mapUpload(t, "ponte.png", pictureNamed(t, "ponte"))); !strings.Contains(answer, `id="table-library-kept"`) || !strings.Contains(answer, "ponte") {
		t.Errorf("a resposta não traz a imagem enviada em Minhas: %.300s", answer)
	}
	if answer := f.posts(t, f.gm, on.page+"/tabuleiro/chao", `{"ground":"sand"}`); !strings.Contains(answer, `id="table-library-grounds"`) {
		t.Error("a resposta não marca o chão novo")
	}
	f.posts(t, f.gm, on.gesture(""), `{"kept":"`+id+`","from":{"x":0,"y":0}}`)
	if warned := f.posts(t, f.gm, on.page+"/biblioteca/imagens/"+id+"/usos", "{}"); !strings.Contains(warned, "Cripta de Thwor (lugar") {
		t.Errorf("o aviso não cita o lugar: %.300s", warned)
	}
	if f.posts(t, f.gm, on.page+"/biblioteca/imagens/"+id+"/apagar", "{}"); on.board().Background != nil {
		t.Error("apagar pela Biblioteca do rascunho deixou o mapa no lugar")
	}
	if code := f.requests(t, f.player, http.MethodPost, on.page+"/biblioteca/imagens", "{}").Code; code != http.StatusForbidden {
		t.Errorf("o jogador enviou imagem pelo rascunho: %d", code)
	}
}
