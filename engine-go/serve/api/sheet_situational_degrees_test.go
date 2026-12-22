package api

import (
	"context"
	"fmt"
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// OS DEGRAUS DO SITUACIONAL (p53): o Baluarte do cavaleiro vende degrau pelo interruptor, e o bônus pago mora num
// efeito ativo com a chave do poder. Escolher menos degraus reescreve esse efeito; escolher ZERO não escreve nada, e
// por isso o de antes tem de sair primeiro.
func TestChoosingZeroDegreesTakesThePaidBonusAway(t *testing.T) {
	f := newSceneFixture(t)
	id := seedCharacterAtLevel(t, f.s, f.player, "Sir Baluarte", "Cavaleiro", 9, 0, 0)
	offer, sold := book.DegreesByFlag()["baluarte"]
	if !sold {
		t.Fatal("o Baluarte devia vender degrau (p53)")
	}
	degrees := func(steps int) {
		t.Helper()
		body := fmt.Sprintf(`{"conditional":%q,"conditional_degrees":%d}`, engine.FlagGroupID("baluarte"), steps)
		if refusal := sheetPost(t, f, id, "/efeitos/situacao/degraus", body); refusal != "" {
			t.Fatalf("pagar %d degraus no Baluarte foi recusado: %q", steps, refusal)
		}
	}
	paidBonus := func() int {
		t.Helper()
		effects, err := f.s.fixtureWrites().ListActiveEffectsByCharacter(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		lines := 0
		for _, e := range effects {
			if e.Catalogid == offer.PowerID {
				lines++
			}
		}
		return lines
	}

	degrees(2)
	if got := paidBonus(); got != 1 {
		t.Fatalf("com 2 degraus pagos, o bônus deles devia estar numa linha de efeito, e está em %d", got)
	}
	degrees(0)
	if got := paidBonus(); got != 0 {
		t.Errorf("com zero degraus, o bônus pago antes devia sair da ficha, e ficou em %d linha(s)", got)
	}
}
