package api

import (
	"regexp"
	"strconv"
	"testing"
)

// O SELO DO ESCOLHER E O CABEÇALHO DO DIÁLOGO CONTAM A MESMA COISA: os passos que faltam. O humano sem atributos
// distribuídos tem DUAS pendências de raça — os atributos e o Versátil — num passo só, e o selo as contava em
// separado: dizia uma escolha a mais do que o diálogo que ele abre.
func TestTheChooseBadgeCountsWhatTheDialogSaysIsMissing(t *testing.T) {
	f, id := classCharacterWithMpSpent(t, "Cavaleiro", 6, 0)
	seedRaca(t, f.s, id, "humano")
	page := powerScreen(t, f, id)
	badge := regexp.MustCompile(`(\d+) escolhas? pendentes?`).FindStringSubmatch(page)
	header := regexp.MustCompile(`Falta(?:m)? (\d+) escolhas?`).FindStringSubmatch(page)
	if badge == nil || header == nil {
		t.Fatalf("a aba Poderes não tem o selo (%v) ou o cabeçalho (%v) do Escolher", badge, header)
	}
	inBadge, _ := strconv.Atoi(badge[1])
	inHeader, _ := strconv.Atoi(header[1])
	if inBadge != inHeader {
		t.Errorf("o selo do Escolher diz %d e o diálogo diz que faltam %d; os dois contam os passos que faltam", inBadge, inHeader)
	}
}
