package convention

import (
	"strings"
	"testing"
)

// NINGUÉM ESCUTA TUDO EM PRODUÇÃO (ALE-639). O `events.EverythingForTests` existe para o detector da
// bancada, que confere se cada gravação que a Mesa mostra publicou o evento dela. Fora de teste, escutar
// tudo é o ouvinte que acorda a cada tecla em qualquer mesa da casa — o que o `Bus.Subscribe` existe para
// não deixar fácil.
func TestNoProductionCodeListensToEverything(t *testing.T) {
	t.Parallel()
	for _, source := range productionTexts(t, "engine-go/*.go") {
		if source.path == "engine-go/infra/events/bus.go" {
			continue
		}
		if strings.Contains(source.text, "EverythingForTests(") {
			t.Errorf("%s chama o events.EverythingForTests fora de teste: assine o interesse da mesa, da "+
				"campanha ou da ficha que a tela mostra", source.path)
		}
	}
}
