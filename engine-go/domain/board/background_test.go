package board

import (
	"encoding/json"
	"testing"
)

func boardWithMap(t *testing.T) *BoardState {
	t.Helper()
	b := NewBoard("aba-1", "Moinho", "stone")
	PutMapBackground(b, "imagem-1", 3, -2)
	return b
}

func TestTheMapIsPlacedAndFittedToTheGrid(t *testing.T) {
	b := boardWithMap(t)
	if b.Background == nil || b.Background.PictureID != "imagem-1" || b.Background.X != 3 || b.Background.Y != -2 {
		t.Fatalf("o mapa posto ficou %+v", b.Background)
	}
	if err := FitMapBackground(b, MapFit{X: 1.2345, Y: -0.5, Width: 17.3, Lines: 60}); err != nil {
		t.Fatal(err)
	}
	if got, want := b.Background.MapFit, (MapFit{X: 1.23, Y: -0.5, Width: 17.3, Lines: 60}); got != want {
		t.Errorf("o encaixe ficou %+v, e o esperado é %+v", got, want)
	}
	RemoveMapBackground(b)
	if b.Background != nil {
		t.Errorf("o mapa tirado continua no tabuleiro: %+v", b.Background)
	}
	if err := FitMapBackground(b, MapFit{Width: 10}); err == nil {
		t.Error("encaixar sem mapa foi aceito")
	}
}

// Trocar de mapa começa um encaixe novo, e a força das linhas, que é gosto de quem olha, fica.
func TestAnotherMapStartsANewFitAndKeepsTheLines(t *testing.T) {
	b := boardWithMap(t)
	if err := FitMapBackground(b, MapFit{X: 9, Y: 9, Width: 40, Lines: 15}); err != nil {
		t.Fatal(err)
	}
	PutMapBackground(b, "imagem-2", 0, 0)
	if got, want := *b.Background, (MapBackground{PictureID: "imagem-2", MapFit: MapFit{Width: newMapWidth, Lines: 15}}); got != want {
		t.Errorf("o mapa trocado ficou %+v, e o esperado é %+v", got, want)
	}
}

func TestAFitOutsideTheLimitsIsRefusedAndChangesNothing(t *testing.T) {
	for name, fit := range map[string]MapFit{
		"estreito demais": {Width: 0.5}, "largo demais": {Width: MapWidthLimit + 1},
		"longe demais": {X: boardCoordLimit + 1, Width: 10}, "linhas negativas": {Width: 10, Lines: -1}, "linhas demais": {Width: 10, Lines: 101},
	} {
		b := boardWithMap(t)
		before, version := *b.Background, b.Version
		if err := FitMapBackground(b, fit); err == nil {
			t.Errorf("%s: foi aceito", name)
		}
		if *b.Background != before || b.Version != version {
			t.Errorf("%s: a recusa mudou o tabuleiro", name)
		}
	}
}

// A cortina esconde o mapa: a planta da cripta conta tanto quanto o nome dela.
func TestTheCurtainHidesTheMap(t *testing.T) {
	b := boardWithMap(t)
	if seen := BoardForRole("player", b); seen.Background == nil {
		t.Error("com a cortina aberta, o jogador não recebe o mapa")
	}
	b.Curtained = true
	seen, err := json.Marshal(BoardForRole("player", b))
	if err != nil {
		t.Fatal(err)
	}
	if string(seen) == "" || BoardForRole("player", b).Background != nil {
		t.Errorf("com a cortina fechada, o jogador recebe %s", seen)
	}
}
