package api

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image/color"
	"net/http"
	"strings"
	"testing"

	"t20engine/domain/board"
	"t20engine/domain/picture"
)

func mapUpload(t *testing.T, file, content string) string {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"name": file, "picture": "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString([]byte(content)),
		"from": map[string]int{"x": 4, "y": -3},
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// mapSurface é um dos dois lugares em que o mestre monta um tabuleiro. Os gestos do mapa são os mesmos nos dois.
type mapSurface struct {
	page  string
	board func() *board.BoardState
}

func (s mapSurface) gesture(path string) string { return s.page + "/tabuleiro/fundo" + path }

func (f sceneFixture) mapSurfaces(t *testing.T) map[string]mapSurface {
	t.Helper()
	f.seedOpenBoard(t, "stone")
	place := f.draftPlace(t, "Cripta de Thwor", "crypt")
	return map[string]mapSurface{
		"mesa": {page: f.tableUrl(), board: func() *board.BoardState {
			b, err := f.s.tableHost().Boards().Get(t.Context(), f.sessionID, defaultTab)
			if err != nil || b == nil {
				t.Fatalf("ler o tabuleiro: %v", err)
			}
			return b
		}},
		"rascunho": {page: f.draftUrl(place), board: func() *board.BoardState { return f.draftScene(t, place) }},
	}
}

// putsTheUploadedMap envia o mapa e devolve o endereço da imagem, lido da página: a mesa se redesenha pelo fluxo.
func (f sceneFixture) putsTheUploadedMap(t *testing.T, on mapSurface, file, content string) string {
	t.Helper()
	f.posts(t, f.gm, on.gesture(""), mapUpload(t, file, content))
	address := pictureAddress.FindString(f.requests(t, f.gm, http.MethodGet, on.page, "").Body.String())
	if address == "" {
		t.Fatal("a página do mestre não mostra o mapa enviado")
	}
	return address
}

func TestTheGmPutsFitsAndRemovesAMap(t *testing.T) {
	f := newSceneFixture(t)
	for name, on := range f.mapSurfaces(t) {
		t.Run(name, func(t *testing.T) {
			address := f.putsTheUploadedMap(t, on, "casa-do-moinho.png", pictureNamed(t, "moinho "+name))
			placed := on.board().Background
			if placed == nil || placed.X != 4 || placed.Y != -3 {
				t.Fatalf("o mapa enviado não foi posto na casa do pedido: %+v", placed)
			}
			if served := f.requests(t, f.gm, http.MethodGet, address, ""); served.Body.String() != pictureNamed(t, "moinho "+name) {
				t.Errorf("a imagem do mapa voltou %d", served.Code)
			}

			f.posts(t, f.gm, on.gesture("/ajustar"), `{"x":-1.5,"y":2.25,"width":17.3,"lines":0}`)
			if got, want := on.board().Background.MapFit, (board.MapFit{X: -1.5, Y: 2.25, Width: 17.3}); got != want {
				t.Errorf("o encaixe ficou %+v, e o esperado é %+v", got, want)
			}
			if refused := f.posts(t, f.gm, on.gesture("/ajustar"), `{"width":0}`); !strings.Contains(refused, "casas de largura") {
				t.Error("a largura zero não foi recusada com o motivo")
			}

			f.posts(t, f.gm, on.gesture("/tirar"), "{}")
			if left := on.board().Background; left != nil {
				t.Errorf("o mapa tirado continua: %+v", left)
			}
			// Tirado do tabuleiro, ele continua na conta, e volta sem enviar o arquivo de novo.
			page := f.requests(t, f.gm, http.MethodGet, on.page, "").Body.String()
			if !strings.Contains(page, "casa-do-moinho") {
				t.Error("a página não oferece de novo o mapa que está na conta")
			}
			f.posts(t, f.gm, on.gesture(""), fmt.Sprintf(`{"kept":%q}`, strings.TrimPrefix(address, "/imagens/")))
			if again := on.board().Background; again == nil || !strings.HasSuffix(address, again.PictureID) {
				t.Errorf("o mapa da conta não voltou ao tabuleiro: %+v", again)
			}
		})
	}
}

func TestTheMapIsRefusedWithTheReason(t *testing.T) {
	f := newSceneFixture(t)
	for name, on := range f.mapSurfaces(t) {
		for body, want := range map[string]string{
			mapUpload(t, "mapa.pdf", "%PDF-1.7"):                                              "não é uma imagem",
			mapUpload(t, "mapa.jpg", "\xff\xd8\xff"+strings.Repeat("x", picture.MaxMapBytes)): "o máximo são",
			mapUpload(t, "imenso.webp", pictureOf(t, picture.MaxSide+2, color.RGBA{A: 255})):  "o máximo são 4096 de lado",
			`{"kept":"` + strings.Repeat("a", 64) + `"}`:                                      "não está na sua conta",
			`{}`: "não chegou",
		} {
			if answer := f.posts(t, f.gm, on.gesture(""), body); !strings.Contains(answer, want) {
				t.Errorf("%s: a recusa não diz %q: %.300s", name, want, answer)
			}
			if on.board().Background != nil {
				t.Errorf("%s: o pedido recusado (%s) pôs um mapa", name, want)
			}
		}
	}
}

// O mapa é do mestre: o jogador o vê e não mexe nele, e a imagem da conta de outro não se usa nem com o id na mão.
func TestTheMapBelongsToTheGm(t *testing.T) {
	f := newSceneFixture(t)
	on := f.mapSurfaces(t)["mesa"]
	address := f.putsTheUploadedMap(t, on, "moinho.png", pictureNamed(t, "moinho"))
	seen := f.requests(t, f.player, http.MethodGet, on.page, "").Body.String()
	if !strings.Contains(seen, address) {
		t.Error("o jogador não vê o mapa de fundo")
	}
	for _, only := range []string{`data-upload-file`, `board-map-frame`, on.gesture("")} {
		if strings.Contains(seen, only) {
			t.Errorf("a página do jogador traz %q, que é do mestre", only)
		}
	}
	for _, path := range []string{"", "/ajustar", "/tirar"} {
		if code := f.requests(t, f.player, http.MethodPost, on.gesture(path), "{}").Code; code != http.StatusForbidden {
			t.Errorf("o jogador mexeu no mapa por %q: %d", path, code)
		}
	}
	if kept, err := f.s.accountReads().Pictures(t.Context(), f.player); err != nil || len(kept) != 0 {
		t.Errorf("a conta do jogador ganhou imagens: %+v (%v)", kept, err)
	}

	f.posts(t, f.gm, f.tableUrl()+"/tabuleiro/cortina/fechar", "{}")
	if hidden := f.requests(t, f.player, http.MethodGet, on.page, "").Body.String(); strings.Contains(hidden, address) {
		t.Error("com a cortina fechada, a página do jogador traz o endereço do mapa")
	}
}

// Trocar a imagem de um personagem limpa as que ninguém mostra, e a da conta do mestre não é uma delas.
func TestTheCleanupKeepsTheAccountPictures(t *testing.T) {
	f := newSceneFixture(t)
	on := f.mapSurfaces(t)["mesa"]
	address := f.putsTheUploadedMap(t, on, "moinho.png", pictureNamed(t, "moinho"))
	f.posts(t, f.gm, on.gesture("/tirar"), "{}")
	if shown := setsThePicture(t, f, f.player, f.charID, pictureNamed(t, "arcanista")); !pictureAddress.MatchString(shown) {
		t.Fatal("a imagem do personagem não entrou; a limpeza não rodou")
	}
	if code := f.requests(t, f.gm, http.MethodGet, address, "").Code; code != http.StatusOK {
		t.Errorf("a imagem da conta sumiu na limpeza: %d", code)
	}
}
