package book

import "testing"

// OS PODERES DA TORMENTA SÃO PODERES GERAIS (p136), e o `book` os conhece: sem
// eles, a aba Poderes e o diálogo de escolhas ficam sem nenhum.
func TestTheBookKnowsTheTormentaPowers(t *testing.T) {
	count := 0
	for _, p := range GeneralPowers() {
		if p.Kind == "tormenta" {
			count++
		}
	}
	if count == 0 {
		t.Fatal("o book não conhece nenhum poder da Tormenta")
	}
	if p := GeneralPowers()["olhos-vermelhos"]; p.Name != "Olhos Vermelhos" || p.Kind != "tormenta" {
		t.Errorf("olhos-vermelhos = %+v, esperava o poder da Tormenta da p137", p)
	}
}

// A arma natural que um poder da Tormenta dá é arma, e o Foco em Arma a oferece (p128): a Mordida dos Dentes
// Afiados (p137) é uma opção da escolha, marcada como arma natural para a ficha só a mostrar a quem a tem.
func TestWeaponFocusOffersTheNaturalWeaponOfATormentaPower(t *testing.T) {
	focus := GeneralPowers()["foco-em-arma"]
	if focus.Choice == nil {
		t.Fatal("o Foco em Arma não tem escolha")
	}
	for _, o := range focus.Choice.Offered() {
		if o.ID == "dentes-afiados" {
			if o.Name != "Mordida" || !o.NaturalWeapon {
				t.Errorf("a opção dos Dentes Afiados é %+v; esperava a Mordida, marcada como arma natural", o)
			}
			return
		}
	}
	t.Error("o Foco em Arma não oferece a Mordida dos Dentes Afiados")
}
