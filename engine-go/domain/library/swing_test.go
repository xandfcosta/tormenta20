package library

import "testing"

// Cada silhueta que abre aponta uma que existe, e a volta leva à mesma: um par quebrado deixaria o baú aberto para sempre.
func TestEverySilhouetteThatOpensAlsoCloses(t *testing.T) {
	pairs := 0
	for i := range Entries {
		closed := &Entries[i]
		if closed.OpensInto == "" {
			continue
		}
		pairs++
		open := closed.OtherSide()
		if open == nil || open.OtherSide() == nil || open.OtherSide().ID != closed.ID {
			t.Errorf("a silhueta %q abre em %q, que não volta para ela", closed.ID, closed.OpensInto)
		}
	}
	if pairs == 0 {
		t.Fatal("nenhuma silhueta abre: o guarda não mediu nada")
	}
	if barrel := Find("barril"); barrel.OtherSide() != nil {
		t.Errorf("o barril ganhou outro lado: %q", barrel.OtherSide().ID)
	}
}
