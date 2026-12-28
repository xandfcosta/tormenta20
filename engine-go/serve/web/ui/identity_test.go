package ui

import (
	"strings"
	"testing"
)

// A COR DE UM NOME NÃO MUDA: a capa da campanha e a peça sem retrato são reconhecidas por ela, e uma conta diferente
// repintaria todas num deploy. O segundo caso tem acento, que a conta lê por letra e não por byte.
func TestTheHueOfANameNeverChanges(t *testing.T) {
	for name, want := range map[string]int{"Sombras de Valkaria": 181, "Anão": 153} {
		if got := NameHue(name); got != want {
			t.Errorf("NameHue(%q) = %d, queria %d", name, got, want)
		}
	}
}

func TestTheMonogramTakesTheFirstTwoWords(t *testing.T) {
	cases := map[string]string{
		"Sombras de Valkaria": "SD",
		"Anão":                "A",
		"Thal, o Errante":     "TO",
		"A":                   "A",
		"Tormenta 20":         "T2",
		"Mesa do Mestre":      "MD",
		"   ":                 "?",
		"":                    "?",
	}
	for name, want := range cases {
		if got := Monogram(name); got != want {
			t.Errorf("Monogram(%q) = %q, queria %q", name, got, want)
		}
	}
}

// O gradiente usa o MESMO matiz nas três paradas — se ele divergisse, a capa
// sairia com um degradê de duas cores diferentes.
func TestTheGradientUsesTheSameHueAtAllThreeStops(t *testing.T) {
	g := NameGradient("Sombras de Valkaria")
	if strings.Count(g, "181") != 3 {
		t.Errorf("o gradiente não repetiu o matiz nas três paradas: %s", g)
	}
}
