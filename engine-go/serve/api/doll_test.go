package api

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"t20engine/infra/events"
)

// drawnPiece é o que o mapa desenha de uma peça: o endereço da imagem, e a altura do boneco, vazia na peça com borda.
type drawnPiece struct{ picture, height string }

func drawnPieceOf(t *testing.T, f sceneFixture, who int64, path, label string) drawnPiece {
	t.Helper()
	page := f.requests(t, who, http.MethodGet, path, "")
	if page.Code != http.StatusOK {
		t.Fatalf("GET %s deu %d", path, page.Code)
	}
	for _, piece := range nodesWithClassToken(parsedPage(t, page), "board-token") {
		if !strings.HasPrefix(attr(piece, "aria-label"), label+" em ") {
			continue
		}
		var drawn drawnPiece
		for _, face := range nodesWithClassToken(piece, "board-face") {
			drawn.picture = pictureAddress.FindString(attr(face, "src"))
		}
		if hasAttr(piece, "data-doll") {
			_, after, _ := strings.Cut(attr(piece, "style"), "--doll:")
			drawn.height, _, _ = strings.Cut(after, ";")
		}
		return drawn
	}
	t.Fatalf("a peça %q não está em %s", label, path)
	return drawnPiece{}
}

// pieceSignal é o que o diálogo manda na aba do mapa. Sem `content`, a imagem fica a que está.
func pieceSignal(content string, borderless bool, height float64) string {
	data := ""
	if content != "" {
		data = "data:image/webp;base64," + base64.StdEncoding.EncodeToString([]byte(content))
	}
	return fmt.Sprintf(`{"picture_data":%q,"piece_borderless":%t,"piece_height":%v}`, data, borderless, height)
}

func (f sceneFixture) sheetPath() string { return fmt.Sprintf("/personagens/%d", f.charID) }

func TestTheOwnerStandsTheCharacterAsADollOnEveryMap(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	onTheMap(t, f)
	f.posts(t, f.player, f.sheetPath()+"/imagem", pictureSignal(pictureNamed(t, "rosto")))
	face := drawnPieceOf(t, f, f.player, f.tableUrl(), "Arcanista")
	if face.picture == "" || face.height != "" {
		t.Fatalf("antes do boneco, a peça é a imagem da ficha com borda: %+v", face)
	}

	f.posts(t, f.player, f.sheetPath()+"/imagem/peca", pieceSignal(pictureNamed(t, "corpo"), true, 0.5))
	for who, path := range map[string]string{"o mestre": f.tableUrl(), "a Tela da mesa": f.tableUrl() + "/tela"} {
		if doll := drawnPieceOf(t, f, f.gm, path, "Arcanista"); doll.height != "0.810" || doll.picture == face.picture || doll.picture == "" {
			t.Errorf("para %s, a peça saiu %+v", who, doll)
		}
	}
	doll := drawnPieceOf(t, f, f.player, f.tableUrl(), "Arcanista")
	if list := f.requests(t, f.player, http.MethodGet, "/personagens", "").Body.String(); !strings.Contains(list, face.picture) || strings.Contains(list, doll.picture) {
		t.Error("o elenco tem de continuar com a imagem da ficha")
	}

	// Mudar só a altura não pede o arquivo de novo.
	f.posts(t, f.player, f.sheetPath()+"/imagem/peca", pieceSignal("", true, 1))
	if taller := drawnPieceOf(t, f, f.player, f.tableUrl(), "Arcanista"); taller != (drawnPiece{doll.picture, "1.000"}) {
		t.Errorf("mais alto, o boneco saiu %+v", taller)
	}
	f.posts(t, f.player, f.sheetPath()+"/imagem/peca", pieceSignal("", false, 1))
	if bordered := drawnPieceOf(t, f, f.player, f.tableUrl(), "Arcanista"); bordered != (drawnPiece{doll.picture, ""}) {
		t.Errorf("com a borda de volta, a peça saiu %+v", bordered)
	}

	f.posts(t, f.player, f.sheetPath()+"/imagem/peca/tira", "{}")
	if back := drawnPieceOf(t, f, f.player, f.tableUrl(), "Arcanista"); back != face {
		t.Errorf("sem imagem própria, a peça saiu %+v, e não a da ficha", back)
	}
	if code := f.requests(t, f.player, http.MethodGet, doll.picture, "").Code; code == http.StatusOK {
		t.Error("os bytes da imagem que ninguém mostra ficaram no banco")
	}
}

func TestThePiecePictureIsRefusedWithTheReason(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	onTheMap(t, f)
	for name, c := range map[string]struct {
		who        int64
		sent, want string
	}{
		"sem imagem nenhuma":   {f.player, pieceSignal("", true, 0.5), "escolha um arquivo"},
		"altura fora da faixa": {f.player, pieceSignal(pictureNamed(t, "corpo"), true, 1.5), "altura"},
		"pelo mestre":          {f.gm, pieceSignal(pictureNamed(t, "corpo"), true, 0.5), "só quem é dono"},
	} {
		if refusal := sceneRefusal(f.posts(t, c.who, f.sheetPath()+"/imagem/peca", c.sent)); !strings.Contains(refusal, c.want) {
			t.Errorf("%s: a recusa é %q, e devia dizer %q", name, refusal, c.want)
		}
	}
	if piece := drawnPieceOf(t, f, f.player, f.tableUrl(), "Arcanista"); piece != (drawnPiece{}) {
		t.Errorf("uma imagem recusada chegou ao mapa: %+v", piece)
	}
}

func TestTheCampaignCopyKeepsTheDoll(t *testing.T) {
	f, draft := classCharacterWithMpSpent(t, "Bárbaro", 6, 0)
	f.posts(t, f.player, fmt.Sprintf("/personagens/%d/imagem/peca", draft), pieceSignal(pictureNamed(t, "corpo"), true, 0.25))
	campaignID := seedCampaign(t, f.s, f.gm)
	ctx := context.Background()
	if err := f.s.campaignCommands().Seat(ctx, f.player, campaignID, draft, inviteOf(t, f.s, campaignID)); err != nil {
		t.Fatalf("sentar na campanha: %v", err)
	}
	var height float64
	err := f.s.pools.Writes.QueryRowContext(ctx, `SELECT p.height FROM character_piece_pictures p
		JOIN characters c ON c.id = p.characterId WHERE c.campaignId = ?`, campaignID).Scan(&height)
	if err != nil || height != 0.25 {
		t.Errorf("a cópia ficou com a altura %v (%v)", height, err)
	}
}

// O boneco do mestre é da imagem da conta: toda peça que a mostra fica em pé, na mesa e no rascunho.
func TestTheGmStandsAKeptPictureAsADoll(t *testing.T) {
	f := newSceneFixture(t)
	surfaces := f.mapSurfaces(t)
	id := f.keptIn(t, "ogro")
	for _, on := range surfaces {
		f.posts(t, f.gm, on.page+"/tabuleiro/pecas/nova", newPiece("Ogro", "npc", "picture:"+id))
	}
	for name, on := range surfaces {
		f.posts(t, f.gm, on.page+"/biblioteca/imagens/"+id+"/boneco", `{"borderless":true,"height":1}`)
		for shown, surface := range surfaces {
			if doll := drawnPieceOf(t, f, f.gm, surface.page, "Ogro"); doll != (drawnPiece{"/imagens/" + id, "1.000"}) {
				t.Errorf("posto em pé pela %s, na %s a peça saiu %+v", name, shown, doll)
			}
		}
		f.posts(t, f.gm, on.page+"/biblioteca/imagens/"+id+"/boneco", `{"borderless":false,"height":1}`)
		if bordered := drawnPieceOf(t, f, f.gm, on.page, "Ogro"); bordered.height != "" {
			t.Errorf("com a borda de volta, na %s a peça saiu %+v", name, bordered)
		}
	}
}

// Quem está na mesa vê a mudança sem recarregar, e o jogador vê o boneco do mestre.
func TestStandingAKeptPictureWakesTheTablesThatShowIt(t *testing.T) {
	f := newSceneFixture(t)
	on := f.mapSurfaces(t)["mesa"]
	id := f.keptIn(t, "ogro")
	f.posts(t, f.gm, on.page+"/tabuleiro/pecas/nova", newPiece("Ogro", "npc", "picture:"+id))
	heard, stop := f.s.bus.Subscribe(events.OfSession(f.sessionID))
	defer stop()
	f.posts(t, f.gm, on.page+"/biblioteca/imagens/"+id+"/boneco", `{"borderless":true,"height":0}`)
	if !heardBoardOf(heard, f.sessionID) {
		t.Error("a mesa que mostra a imagem não foi avisada")
	}
	if doll := drawnPieceOf(t, f, f.player, on.page, "Ogro"); doll.height != "0.619" {
		t.Errorf("para o jogador, a peça saiu %+v", doll)
	}
	foreign := f.posts(t, f.gm, on.page+"/biblioteca/imagens/"+strings.Repeat("a", 64)+"/boneco", `{"borderless":true,"height":0}`)
	if !strings.Contains(foreign, "não está na sua conta") {
		t.Errorf("a imagem de outra conta foi aceita: %.300s", foreign)
	}
}

func heardBoardOf(heard events.Subscription, sessionID int64) bool {
	for {
		select {
		case event := <-heard.C:
			if changed, ok := event.(events.BoardChanged); ok && changed.SessionID == sessionID {
				return true
			}
		default:
			return false
		}
	}
}
