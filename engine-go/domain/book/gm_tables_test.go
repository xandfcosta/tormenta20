package book

import (
	"testing"

	"t20engine/domain/engine"
)

// A porta que o mestre põe no mapa é a da Tabela 6-3 (p265) que ele consulta: o PV da peça e a RD que sai do material são os
// da linha. Divergindo, a tabela diria um número e a peça apanharia com outro.
func TestEveryDoorOfTheBookIsAMapObjectWithTheSameNumbers(t *testing.T) {
	pieceOf := map[string]string{
		"Madeira": "Porta de madeira", "Madeira reforçada": "Porta de madeira reforçada",
		"Pedra": "Porta de pedra", "Ferro": "Porta de ferro", "Grade": "Grade",
	}
	pieces := map[string]engine.ObjectExample{}
	for _, piece := range engine.ObjectExamplesOfTheBook() {
		pieces[piece.Name] = piece
	}
	tables, _ := ImprovTables()
	if len(tables.Doors) != len(pieceOf) {
		t.Fatalf("a Tabela 6-3 tem %d portas aqui, e %d no livro", len(tables.Doors), len(pieceOf))
	}
	for _, door := range tables.Doors {
		piece, ok := pieces[pieceOf[door.Name]]
		if !ok {
			t.Errorf("a porta de %s não está entre os objetos que o mestre põe no mapa", door.Name)
			continue
		}
		reduction, err := engine.ObjectDamageReduction(piece.Material)
		if err != nil {
			t.Fatal(err)
		}
		if piece.HitPoints != door.HitPoints || reduction != door.DamageReduction {
			t.Errorf("%s: a peça tem %d PV e RD %d, e a Tabela 6-3 diz %d e %d", piece.Name, piece.HitPoints, reduction, door.HitPoints, door.DamageReduction)
		}
	}
}
