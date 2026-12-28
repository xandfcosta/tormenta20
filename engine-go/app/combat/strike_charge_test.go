package combat

import "testing"

// A INVESTIDA NO GOLPE (p235, p42). O que ESTA camada decide: o +2 no
// teste, a Imprudente com +1d12 no dano, e o provisório dizendo qual investida foi — é dele que a
// confirmação tira a penalidade na Defesa e o custo de ação completa. As recusas estão no
// `TestTheProposalThatCannotHappenIsRefused`.
func TestTheChargeAddsTwoAndTheRecklessOneAddsOneD12(t *testing.T) {
	barbarian := swordsman()
	barbarian.ChargesRecklessly = true
	for _, c := range []struct {
		charge string
		raw    int
	}{
		{ChargePlain, 4 + 3},
		{ChargeReckless, 4 + 3 + 4}, // o +1d12 do dado cravado em 4 (p42)
	} {
		d := newDuel(barbarian, Combatant{Defense: 10})
		req := heroStrike(10)
		req.Charge = c.charge
		out := d.proposes(t, req)
		if out.Total != 10+5+2 || out.Charge != c.charge {
			t.Errorf("%s: total %d como investida %q, want 17 — +2 no teste de ataque (p235)", c.charge, out.Total, out.Charge)
		}
		d.hits(t)
		if rolled := d.rollsDamage(t); rolled.RawDamage != c.raw {
			t.Errorf("%s: dano bruto %d, want %d", c.charge, rolled.RawDamage, c.raw)
		}
	}
}
