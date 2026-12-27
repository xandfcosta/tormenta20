package api

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// O desligamento ABORTA o fluxo da mesa e o da ficha solta. Fechá-los limpo faria o
// `Shutdown` terminar do mesmo jeito, mas para o Datastar é uma resposta completa: ele não
// reconecta, e a tela de quem estava jogando ficaria parada depois do deploy, sem aviso nenhum.
func TestClosingLiveStreamsAbortsTheConnectionSoTheBrowserRetries(t *testing.T) {
	for _, stream := range []struct {
		name string
		open func(f sceneFixture) (path string, who int64)
	}{
		{"a mesa", func(f sceneFixture) (string, int64) { return f.tableUrl() + "/fluxo", f.gm }},
		{"a ficha solta", func(f sceneFixture) (string, int64) {
			return fmt.Sprintf("/personagens/%d/ao-vivo", f.charID), f.player
		}},
	} {
		t.Run(stream.name, func(t *testing.T) {
			f := newSceneFixture(t)
			path, who := stream.open(f)
			abortsWhenTheServerCloses(t, f, path, who)
		})
	}
}

// abortsWhenTheServerCloses abre o fluxo, espera o primeiro quadro, desliga e confere que a conexão cai com erro.
func abortsWhenTheServerCloses(t *testing.T, f sceneFixture, path string, who int64) {
	t.Helper()
	srv := httptest.NewServer(f.s.WebRouter())
	defer srv.Close()

	req, err := http.NewRequest(http.MethodGet, srv.URL+path, nil)
	if err != nil {
		t.Fatalf("montar pedido: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+f.token(t, who))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("abrir o fluxo: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	reader := bufio.NewReader(resp.Body)
	if frame := readsFrame(t, reader); frame == "" {
		t.Fatal("o fluxo não mandou o primeiro quadro: o caso mediria uma conexão morta")
	}

	f.s.CloseLiveStreams()

	ended := make(chan error, 1)
	go func() {
		_, readErr := io.Copy(io.Discard, reader)
		ended <- readErr
	}()
	select {
	case readErr := <-ended:
		if readErr == nil {
			t.Error("o fluxo fechou limpo: o Datastar não reconectaria depois do deploy")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("o fluxo continuou aberto depois de CloseLiveStreams: o desligamento gastaria o prazo inteiro")
	}
}
