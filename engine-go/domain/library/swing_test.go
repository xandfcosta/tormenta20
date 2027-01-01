package library

import "testing"

// Cada imagem que abre aponta uma que existe, e a volta leva à mesma: um par quebrado deixaria o baú aberto para sempre.
func TestEveryReadyPictureThatOpensAlsoCloses(t *testing.T) {
	pairs := 0
	for _, closed := range everyEntry(t) {
		if closed.OpensInto == "" {
			continue
		}
		pairs++
		open := closed.OtherSide()
		if open == nil || open.OtherSide() == nil || open.OtherSide().ID != closed.ID {
			t.Errorf("a imagem %q abre em %q, que não volta para ela", closed.ID, closed.OpensInto)
		}
	}
	if pairs == 0 {
		t.Fatal("nenhuma imagem abre: o guarda não mediu nada")
	}
	if barrel := Find("barril"); barrel.OtherSide() != nil {
		t.Errorf("o barril ganhou outro lado: %q", barrel.OtherSide().ID)
	}
}
