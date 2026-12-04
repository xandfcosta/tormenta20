package book

import "testing"

// O familiar corvo (p38): "por 1 PM, num teste de Misticismo ou Vontade, rola dois dados e usa o melhor". O gasto é
// do poder Familiar, e só existe com o corvo escolhido: o gato não o oferece.
func TestTheRavenFamiliarOffersTwoDiceInMysticismAndWill(t *testing.T) {
	const familiar = "class.arcanista.familiar"
	owned := spendsOf(t, familiar)
	raven := map[string][]string{familiar: {"corvo"}}
	for _, skill := range []string{"Misticismo", "Vontade"} {
		offer, found := offerOf(SkillSpendOffers(owned, SkillSpendTarget{Skill: skill, PowerPicks: raven}), familiar)
		if !found || offer.Kind != SpendTwoDice || offer.PM != 1 {
			t.Errorf("o corvo em %s: oferta %+v (achou %v); o livro dá dois dados por 1 PM", skill, offer, found)
		}
	}
	if offers := SkillSpendOffers(owned, SkillSpendTarget{Skill: "Fortitude", PowerPicks: raven}); len(offers) != 0 {
		t.Errorf("o corvo em Fortitude ofereceu %+v, e o livro só dá Misticismo e Vontade", offers)
	}
	cat := map[string][]string{familiar: {"gato"}}
	if offers := SkillSpendOffers(owned, SkillSpendTarget{Skill: "Vontade", PowerPicks: cat}); len(offers) != 0 {
		t.Errorf("o familiar gato ofereceu %+v, e os dois dados são do corvo", offers)
	}
}
