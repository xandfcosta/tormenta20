package board

import (
	"encoding/json"
	"fmt"
	"testing"

	"t20engine/domain/engine"
)

func sequentialIDs() func() string {
	n := 0
	return func() string {
		n++
		return fmt.Sprintf("p%d", n)
	}
}

// boardWithEverything é uma aba com peça, terreno, marcador e movimento proposto, para cada caso mexer numa
// parte e as outras ficarem.
func boardWithEverything(t *testing.T) *BoardState {
	t.Helper()
	b := NewBoard("aba", "Taverna do Javali", "taverna")
	b.Seq = 3
	newID := sequentialIDs()
	for _, token := range []BoardToken{{Label: "Ogro", X: 2, Y: 2}, {Label: "Kara", X: 5, Y: 1}} {
		if err := AddToken(b, token, newID); err != nil {
			t.Fatalf("pôr a peça: %v", err)
		}
	}
	PaintTerrain(b, engine.Square{X: 1, Y: 1}, TerrenoDificil, true)
	if err := AddMarker(b, BoardMarker{X: 4, Y: 4, Text: "A"}, newID); err != nil {
		t.Fatalf("pôr o marcador: %v", err)
	}
	b.Pending = &PendingMove{TokenID: "p1", Path: []engine.Square{{X: 3, Y: 2}}, Cost: 1}
	return b
}

func sameBoard(t *testing.T, got, want *BoardState) {
	t.Helper()
	g, _ := json.Marshal(got)
	w, _ := json.Marshal(want)
	if string(g) != string(w) || got.Seq != want.Seq {
		t.Errorf("o fato refez outro tabuleiro\nrefeito:  %s (aba %d)\nesperado: %s (aba %d)", g, got.Seq, w, want.Seq)
	}
}

func TestTheBoardResultTakesTheBoardFromBeforeToAfter(t *testing.T) {
	cases := map[string]func(t *testing.T, b *BoardState){
		"a peça anda": func(t *testing.T, b *BoardState) {
			FindToken(b, "p1").X = 3
			b.Version++
		},
		"a peça entra": func(t *testing.T, b *BoardState) {
			if err := AddToken(b, BoardToken{Label: "Goblin", X: 7, Y: 7}, func() string { return "nova" }); err != nil {
				t.Fatal(err)
			}
		},
		"a peça sai":           func(_ *testing.T, b *BoardState) { RemoveToken(b, "p2") },
		"o terreno é pintado":  func(_ *testing.T, b *BoardState) { PaintTerrain(b, engine.Square{X: 6, Y: 6}, TerrenoCobertura, true) },
		"o terreno é limpo":    func(_ *testing.T, b *BoardState) { ClearSquare(b, engine.Square{X: 1, Y: 1}) },
		"a cortina fecha":      func(_ *testing.T, b *BoardState) { b.Curtained = true },
		"o movimento se acaba": func(_ *testing.T, b *BoardState) { b.Pending = nil },
		"o marcador sai":       func(_ *testing.T, b *BoardState) { RemoveMarker(b, "p3") },
	}
	for name, gesture := range cases {
		t.Run(name, func(t *testing.T) {
			before := boardWithEverything(t)
			after := DetachedBoard(before)
			gesture(t, after)
			fact, changed, err := DiffBoard(name, before, after)
			if err != nil || !changed {
				t.Fatalf("o gesto mudou o tabuleiro e não deu fato (mudou=%v, erro=%v)", changed, err)
			}
			raw, err := json.Marshal(fact)
			if err != nil {
				t.Fatal(err)
			}
			recorded, err := DecodeBoardFact(fact.FactKind(), raw)
			if err != nil {
				t.Fatal(err)
			}
			replayed := DetachedBoard(before)
			if err := ApplyBoardFact(replayed, recorded); err != nil {
				t.Fatalf("o fato gravado não se aplica: %v", err)
			}
			sameBoard(t, replayed, after)
		})
	}
}

// A PEÇA QUE ANDA é o gesto mais comum da mesa, e o fato dela leva só a peça: o tabuleiro inteiro em cada passo
// faria o diário crescer com o terreno e as outras peças, que não mudaram.
func TestAMovedTokenTravelsAlone(t *testing.T) {
	before := boardWithEverything(t)
	after := DetachedBoard(before)
	FindToken(after, "p2").Y = 4
	after.Version++
	fact, _, err := DiffBoard("move", before, after)
	if err != nil {
		t.Fatal(err)
	}
	if len(fact.Parts) != 2 || fact.Parts["version"] == nil || fact.Parts["changedTokens"] == nil {
		t.Errorf("a peça que anda devia levar só a versão e a peça, e levou %v", fact.Parts)
	}
	var moved map[string]BoardToken
	if err := json.Unmarshal(fact.Parts["changedTokens"], &moved); err != nil || len(moved) != 1 || moved["p2"].Y != 4 {
		t.Errorf("as peças mudadas deviam ser só a Kara, e vieram %s", fact.Parts["changedTokens"])
	}
}

func TestABoardGestureThatChangesNothingHasNoFact(t *testing.T) {
	before := boardWithEverything(t)
	if _, changed, err := DiffBoard("nada", before, DetachedBoard(before)); changed || err != nil {
		t.Errorf("a cópia igual deu fato (mudou=%v, erro=%v)", changed, err)
	}
}

// A ABA FECHADA ENCERRA a linha do tempo: refeita, ela diz que a aba não está mais aberta, e um fato depois do
// fechamento é história impossível, que o replay recusa em vez de reabrir a aba em silêncio.
func TestTheClosedTabEndsItsTimeline(t *testing.T) {
	b := boardWithEverything(t)
	moved := DetachedBoard(b)
	FindToken(moved, "p1").X = 9
	result, _, err := DiffBoard("move", b, moved)
	if err != nil {
		t.Fatal(err)
	}
	genesis := BoardGenesis{Board: *b, Seq: b.Seq}
	replayed, open, err := ReplayBoard([]BoardFact{genesis, result, BoardClosed{}})
	if err != nil || open {
		t.Fatalf("a aba fechada voltou aberta=%v (erro=%v)", open, err)
	}
	sameBoard(t, replayed, moved)
	if _, _, err := ReplayBoard([]BoardFact{genesis, BoardClosed{}, result}); err == nil {
		t.Error("um gesto depois da aba fechada foi aceito")
	}
}
