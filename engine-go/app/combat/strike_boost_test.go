package combat

import (
	"slices"
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/live"
)

// O IMPULSO DE PM NO GOLPE. O que o motor soma é do `BoostedWeaponCards` e tem os casos do livro lá; aqui se prende o
// que ESTA camada decide: a carta do golpe é a impulsionada, e o provisório leva o PM que o
// `session.Store.ProposeAttack` cobra. As recusas estão no `TestTheProposalThatCannotHappenIsRefused`.

// boostTo é a ficha que devolve sempre estas cartas, para qualquer impulso pedido.
func boostTo(cards ...engine.WeaponCard) func(engine.BoostChoice) ([]engine.WeaponCard, error) {
	return func(engine.BoostChoice) ([]engine.WeaponCard, error) { return cards, nil }
}

// harmonizedAndPlain são duas espadas com +3 no ataque: a arma Harmonizada corta o custo do poder dela (p165), e a
// outra mão paga o cheio.
func harmonizedAndPlain(engine.BoostChoice) ([]engine.WeaponCard, error) {
	harmonized := aLongsword()
	harmonized.Attack += 3
	plain := harmonized
	harmonized.BoostPM, plain.BoostPM = 1, 2
	return []engine.WeaponCard{harmonized, plain}, nil
}

// O GOLPE ROLA COM A CARTA IMPULSIONADA E COBRA O PREÇO DELA, e não o de outra arma. Quem calcula o corte é o motor.
func TestTheBoostedCardRollsAndChargesItsOwnPrice(t *testing.T) {
	hero := swordsman()
	hero.Boost, hero.ManaAvailable = harmonizedAndPlain, 5
	for weapon, wantPM := range []int{1, 2} {
		req := heroStrike(10)
		req.Weapon, req.Boost.PowerID = weapon, "class.paladino.golpe-divino-1d8"
		out := newDuel(hero, Combatant{Defense: 10}).proposes(t, req)
		if out.Total != 10+5+3 {
			t.Errorf("arma %d: total %d, want 18 — o golpe rola com a carta IMPULSIONADA (+3)", weapon, out.Total)
		}
		if out.BoostPM != wantPM || out.BoostPowerID != req.Boost.PowerID {
			t.Errorf("arma %d: o provisório saiu com o impulso %q por %d PM, want o Golpe Divino por %d",
				weapon, out.BoostPowerID, out.BoostPM, wantPM)
		}
	}
}

// As posturas viajam na proposta porque os gatilhos do encerramento leem dela, e não da
// ficha daquele momento.
func TestTheProposalCarriesTheStancesOfBothSides(t *testing.T) {
	hero := swordsman()
	hero.Stances = []string{"class.barbaro.furia"}
	ogre := Combatant{Defense: 10, Stances: []string{"class.cavaleiro.postura-foco-de-batalha"}}
	for _, maneuver := range []string{"", "derrubar"} {
		req := heroStrike(10)
		req.Maneuver = maneuver
		out := newDuel(hero, ogre).proposes(t, req)
		if !slices.Equal(out.AttackerStances, hero.Stances) || !slices.Equal(out.TargetStances, ogre.Stances) {
			t.Errorf("%q saiu com as posturas %v e %v", maneuver, out.AttackerStances, out.TargetStances)
		}
	}
}

// O GASTO DE UM ENCANTO (p335-336) é da arma que tem o encanto: o golpe com a outra mão não o leva, e a
// recusa diz de que arma ele é. Sem isso, a adaga pagaria 2 PM e anunciaria o veneno da espada, porque o
// anúncio não tem escopo de arma.
func TestAnEnchantBoostIsRefusedOnAnotherWeapon(t *testing.T) {
	sword, dagger := aLongsword(), aLongsword()
	sword.ItemID, dagger.ItemID, dagger.Name = 7, 8, "Adaga"
	d := newDuel(Combatant{Weapons: []engine.WeaponCard{sword, dagger}, Boost: boostTo(sword, dagger), ManaAvailable: 5},
		Combatant{Defense: 10})
	req := heroStrike(10)
	req.Boost.PowerID = engine.EnchantBoostID(7, "encanto-venenosa")
	d.proposes(t, req) // com a espada, o pedido passa
	req.Weapon = 1
	d.refuses(t, req, "Espada longa", "Adaga")
}

// O PV DA TUMULAR (p336): "você perde 1d8 pontos de vida". O custo vem do gasto, acerte ou não, e a
// proposta o rola com o mesmo rolador do golpe e o leva no provisório, para a sessão cobrar junto do PM
// (decisão do dono). O gasto sem custo de PV não rola nada.
func TestTheTomblikeBoostRollsItsHitPointCostIntoTheProposal(t *testing.T) {
	for cost, want := range map[string]int{"1d8": 4, "": 0} {
		hero := swordsman()
		hero.Boost, hero.ManaAvailable = harmonizedAndPlain, 5
		hero.BoostHitPointCost = func(engine.BoostChoice) string { return cost }
		req := heroStrike(10)
		req.Boost.PowerID = "class.paladino.golpe-divino-1d8"
		if out := newDuel(hero, Combatant{Defense: 10}).proposes(t, req); out.BoostHitPoints != want {
			t.Errorf("com o custo %q o provisório leva %d de PV do gasto, want %d", cost, out.BoostHitPoints, want)
		}
	}
}

// O GASTO DA ANTICRIATURA vale contra o tipo escolhido no encanto (p335), e é oferecido contra qualquer alvo: a
// proposta guarda o tipo e o que a mesa sabia do alvo no instante do d20, para a faixa do mestre dizer se ele é
// desse tipo (decisão do dono). O gasto que vale contra qualquer um não guarda nada.
func TestTheAnticreatureBoostCarriesWhatTheTableKnowsOfTheTarget(t *testing.T) {
	sword := aLongsword()
	sword.ItemID = 7
	anticreature := engine.EnchantBoostID(7, "encanto-anticriatura")
	d := newDuel(Combatant{Weapons: []engine.WeaponCard{sword}, Boost: boostTo(sword), ManaAvailable: 5,
		BoostAgainst: func(choice engine.BoostChoice) string {
			if choice.PowerID == anticreature {
				return "construto"
			}
			return ""
		}}, Combatant{Defense: 10, Nature: book.CreatureNature{Kind: "morto-vivo"}})

	req := heroStrike(10)
	req.Boost.PowerID = anticreature
	if got := d.proposes(t, req).BoostAgainst; got == nil || *got != (live.ChosenKindRead{Chosen: "construto", TargetKind: "morto-vivo"}) {
		t.Errorf("a proposta da Anticriatura guardou %+v; quer construto contra um alvo morto-vivo", got)
	}
	req.Boost.PowerID = engine.EnchantBoostID(7, "encanto-venenosa")
	if got := d.proposes(t, req).BoostAgainst; got != nil {
		t.Errorf("o gasto da Venenosa, que vale contra qualquer alvo, guardou %+v", got)
	}
}

// O ACRÉSCIMO VIAJA ATÉ O DANO: o Romper Resistências vai junto do Ataque Especial na proposta, e a
// RD que ele ignora atravessa o congelamento do golpe — o dano rola DEPOIS da palavra do mestre, a partir da
// carta congelada, e não da ficha daquele momento. Uma carta que perdesse o campo no caminho devolveria a RD
// inteira sem ninguém notar na proposta.
func TestTheBreakResistancesCarriesTheIgnoredReductionToTheDamage(t *testing.T) {
	hero := swordsman()
	hero.ManaAvailable = 5
	hero.Boost = func(choice engine.BoostChoice) ([]engine.WeaponCard, error) {
		card := aLongsword()
		card.BoostPM = 2
		if choice.AddOn != "" {
			card.BoostPM, card.IgnoresDamageReduction = 3, 10
		}
		return []engine.WeaponCard{card}, nil
	}
	d := newDuel(hero, Combatant{Defense: 10, DamageReduction: 12})
	req := heroStrike(10)
	req.Boost = engine.BoostChoice{PowerID: "class.guerreiro.ataque-especial-4", AddOn: "class.guerreiro.romper-resistencias"}
	out := d.proposes(t, req)
	if out.BoostAddOn != req.Boost.AddOn || out.BoostPM != 3 || out.IgnoredReduction != 10 {
		t.Errorf("o provisório saiu com o acréscimo %q por %d PM ignorando %d de RD, want o Romper por 3 PM ignorando 10",
			out.BoostAddOn, out.BoostPM, out.IgnoredReduction)
	}
	d.hits(t)
	// 1d8 (4) + 3 = 7; a RD 12 ignorando 10 absorve 2.
	if rolled := d.rollsDamage(t); rolled.Absorbed != 2 || rolled.Damage != 5 {
		t.Errorf("o dano absorveu %d e ficou %d, want 2 e 5 — a RD 12 ignorando 10", rolled.Absorbed, rolled.Damage)
	}
}
