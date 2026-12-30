package api

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"t20engine/domain/picture"
)

// jpegNamed é uma imagem de bancada: os bytes que dizem JPEG, e um miolo que a distingue de outra.
func jpegNamed(name string) string { return "\xff\xd8\xff\xe0" + name }

func pictureSignal(content string) string {
	return fmt.Sprintf(`{"picture_data":"data:image/webp;base64,%s"}`, base64.StdEncoding.EncodeToString([]byte(content)))
}

func setsThePicture(t *testing.T, f sceneFixture, who, character int64, content string) string {
	t.Helper()
	return f.posts(t, who, fmt.Sprintf("/personagens/%d/imagem?tab=expertises", character), pictureSignal(content))
}

var pictureAddress = regexp.MustCompile(`/imagens/[0-9a-f]{64}`)

func TestTheOwnerSetsAndRemovesTheCharacterPicture(t *testing.T) {
	f, id := classCharacterWithMpSpent(t, "Bárbaro", 6, 0)
	address := pictureAddress.FindString(setsThePicture(t, f, f.player, id, jpegNamed("um")))
	if address == "" {
		t.Fatal("a ficha não mostra a imagem que o dono pôs")
	}
	served := f.requests(t, f.gm, http.MethodGet, address, "")
	if served.Code != http.StatusOK || served.Body.String() != jpegNamed("um") {
		t.Fatalf("a imagem voltou %d, com %d bytes", served.Code, served.Body.Len())
	}
	for header, want := range map[string]string{
		"Content-Type": "image/jpeg", "X-Content-Type-Options": "nosniff", "Cache-Control": "private, max-age=31536000, immutable",
	} {
		if got := served.Header().Get(header); got != want {
			t.Errorf("%s da imagem é %q, e o esperado é %q", header, got, want)
		}
	}
	if other := pictureAddress.FindString(setsThePicture(t, f, f.player, id, jpegNamed("dois"))); other == address || other == "" {
		t.Errorf("trocar a imagem deixou o endereço em %q", other)
	}
	if list := f.requests(t, f.player, http.MethodGet, "/personagens", "").Body.String(); !pictureAddress.MatchString(list) {
		t.Error("o cartão do elenco não mostra a imagem")
	}
	if removed := f.posts(t, f.player, fmt.Sprintf("/personagens/%d/imagem/tira?tab=expertises", id), "{}"); pictureAddress.MatchString(removed) {
		t.Error("a ficha ainda mostra a imagem que o dono tirou")
	}
}

// O mestre mexe no resto da ficha do jogador, e não na imagem: nem a tela oferece, nem o servidor aceita.
func TestTheMasterDoesNotChangeThePlayersPicture(t *testing.T) {
	f, id := classCharacterWithMpSpent(t, "Bárbaro", 6, 0)
	setsThePicture(t, f, f.player, id, jpegNamed("do jogador"))
	sheet := fmt.Sprintf("/personagens/%d", id)
	before := f.requests(t, f.gm, http.MethodGet, sheet, "").Body.String()
	if strings.Contains(before, `id="sheet-picture"`) {
		t.Error("a ficha oferece ao mestre trocar a imagem do jogador")
	}
	answer := setsThePicture(t, f, f.gm, id, jpegNamed("do mestre"))
	if !strings.Contains(sceneRefusal(answer), "só quem é dono") {
		t.Errorf("o mestre trocou a imagem, ou a recusa não diz por quê: %q", sceneRefusal(answer))
	}
	f.posts(t, f.gm, sheet+"/imagem/tira", "{}")
	after := f.requests(t, f.gm, http.MethodGet, sheet, "").Body.String()
	if pictureAddress.FindString(after) != pictureAddress.FindString(before) {
		t.Error("o gesto do mestre mudou a imagem do jogador")
	}
}

func TestWhatIsNotAPictureIsRefusedWithTheReason(t *testing.T) {
	f, id := classCharacterWithMpSpent(t, "Bárbaro", 6, 0)
	for content, want := range map[string]string{
		"<html><script>alert(1)</script>":                           "não é uma imagem",
		jpegNamed(strings.Repeat("x", picture.MaxCharacterBytes)):   "o máximo são",
		jpegNamed(strings.Repeat("x", 2*picture.MaxCharacterBytes)): "não chegou",
	} {
		answer := setsThePicture(t, f, f.player, id, content)
		if !strings.Contains(sceneRefusal(answer), want) || pictureAddress.MatchString(answer) {
			t.Errorf("os %d bytes deram a recusa %q, e ela devia dizer %q", len(content), sceneRefusal(answer), want)
		}
	}
}

// Cada ficha do personagem tem a sua imagem, e a cópia nasce com a do rascunho. A que ninguém mais mostra sai do banco, e a
// que ainda está em outra ficha fica.
func TestEachCopyKeepsItsPictureAndTheUnusedOneIsDropped(t *testing.T) {
	f, draft := classCharacterWithMpSpent(t, "Bárbaro", 6, 0)
	first := pictureAddress.FindString(setsThePicture(t, f, f.player, draft, jpegNamed("primeira")))
	campaignID := seedCampaign(t, f.s, f.gm)
	ctx := context.Background()
	if err := f.s.campaignCommands().Seat(ctx, f.player, campaignID, draft, inviteOf(t, f.s, campaignID)); err != nil {
		t.Fatalf("sentar na campanha: %v", err)
	}
	mine, err := f.s.gestureTx.Queries(ctx).ListCampaignCopiesOfOwner(ctx, f.player)
	if err != nil || len(mine) == 0 {
		t.Fatalf("a cópia da campanha não existe (%v)", err)
	}
	inCampaign := mine[len(mine)-1].ID
	get := func(path string) (int, string) {
		answer := f.requests(t, f.player, http.MethodGet, path, "")
		return answer.Code, answer.Body.String()
	}

	second := pictureAddress.FindString(setsThePicture(t, f, f.player, draft, jpegNamed("segunda")))
	if _, page := get(fmt.Sprintf("/personagens/%d", inCampaign)); first == "" || pictureAddress.FindString(page) != first {
		t.Error("trocar a imagem no rascunho mexeu na da campanha")
	}
	if code, _ := get(first); code != http.StatusOK {
		t.Errorf("a imagem que a campanha ainda mostra respondeu %d", code)
	}
	setsThePicture(t, f, f.player, inCampaign, jpegNamed("terceira"))
	if code, _ := get(first); code != http.StatusNotFound {
		t.Errorf("a imagem trocada em toda ficha ficou no banco: respondeu %d", code)
	}
	f.posts(t, f.player, fmt.Sprintf("/personagens/%d/imagem/tira", draft), "{}")
	if code, _ := get(second); second == "" || code != http.StatusNotFound {
		t.Errorf("a imagem tirada ficou no banco: respondeu %d", code)
	}
}

func TestAPictureThatDoesNotExistIsNotFound(t *testing.T) {
	f := newSceneFixture(t)
	if got := f.requests(t, f.player, http.MethodGet, "/imagens/"+strings.Repeat("a", 64), "").Code; got != http.StatusNotFound {
		t.Errorf("a imagem que não existe respondeu %d", got)
	}
}
