package board

import (
	"testing"

	"t20engine/domain/live"
)

// A PEÇA GRANDE OCUPA O ESPAÇO DELA AO NASCER (Tabela 1-21, p107): procurar a vaga contando um quadrado só a põe em
// cima da vizinha, e o mapa mostra uma escondendo a outra.

func wantsNoOverlap(t *testing.T, b *BoardState) {
	t.Helper()
	for i, a := range b.Tokens {
		for _, other := range b.Tokens[i+1:] {
			if bodyOf(a).touches(bodyOf(other)) {
				t.Errorf("%s (%d×%d em %d,%d) e %s (%d×%d em %d,%d) dividem casa", a.Label, a.Footprint, a.Footprint, a.X, a.Y,
					other.Label, other.Footprint, other.Footprint, other.X, other.Y)
			}
		}
	}
}

func TestEachPieceIsBornWithItsSizeAndNoOneOnTopOfAnother(t *testing.T) {
	sizes := map[string]string{"Goblin": "Pequeno", "Ogro": "Grande", "Hidra": "Enorme", "Cavaleiro": "Grande", "Paladino": "Médio"}
	st, id := live.EmptyRuntimeState(), ContadorDeIds()
	for _, row := range []live.InitiativeEntry{
		npc("Goblin", 20), npc("Ogro", 18), npc("Hidra", 16),
		combatenteDeFicha("Cavaleiro", 14, 7), combatenteDeFicha("Paladino", 12, 8),
	} {
		if err := live.AddEntry(st, row, id); err != nil {
			t.Fatal(err)
		}
	}
	b := NewBoard("t1", "Cripta", "stone")
	placed := PopulateBoard(b, st, boardCounter(), nil, func(row live.InitiativeEntry) TokenMeasure {
		return TokenMeasure{Size: sizes[row.Label]}
	})
	if placed != 5 {
		t.Fatalf("nasceram %d peças, esperado 5", placed)
	}
	for label, side := range map[string]int{"Goblin": 1, "Ogro": 2, "Hidra": 3, "Cavaleiro": 2, "Paladino": 1} {
		for _, token := range b.Tokens {
			if token.Label == label && token.Footprint != side {
				t.Errorf("%s nasceu %d×%d, esperado %d×%d", label, token.Footprint, token.Footprint, side, side)
			}
		}
	}
	wantsNoOverlap(t, b)
}

func TestTheBigPieceLandsOnlyWhereAllOfItFits(t *testing.T) {
	ogre := BoardToken{ID: "ogro", Label: "Ogro", Size: "Grande", Footprint: 2, X: 4, Y: 4}
	goblin := BoardToken{ID: "goblin", Label: "Goblin", Footprint: 1, X: 5, Y: 5}
	for name, act := range map[string]func(b *BoardState) error{
		"solta com a quina livre e o resto ocupado": func(b *BoardState) error {
			b.Tokens = []BoardToken{goblin}
			return PlaceToken(b, BoardToken{Label: "Ogro", Size: "Grande", X: 4, Y: 4}, boardCounter())
		},
		"colada em cima de outra": func(b *BoardState) error {
			b.Tokens = []BoardToken{goblin}
			return PasteToken(b, ogre, nil, 4, 4, boardCounter())
		},
		"duplicada ao lado da original": func(b *BoardState) error {
			b.Tokens = []BoardToken{ogre}
			return DuplicateToken(b, "ogro", nil, boardCounter())
		},
	} {
		t.Run(name, func(t *testing.T) {
			b := NewBoard("t1", "Cripta", "stone")
			if err := act(b); err != nil {
				t.Fatal(err)
			}
			if len(b.Tokens) != 2 {
				t.Fatalf("o mapa ficou com %d peças, esperado 2", len(b.Tokens))
			}
			wantsNoOverlap(t, b)
		})
	}
}
