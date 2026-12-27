package sheetui

import (
	"slices"
	"strings"
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
)

// A FOLHA ACOMPANHA OS APRIMORAMENTOS: a linha do dado soma o aumento ligado, o aprimoramento que troca o dado
// troca a linha, e o aumento sem tipo ganha a linha dele — com o campo da mão de cada parcela no sinal da posição
// que o servidor confere.
func TestTheRollLinesFollowTheAugments(t *testing.T) {
	fireball, _ := book.SpellByID("bola-de-fogo")
	lines := spellRollLinesOf(fireball, nil)
	base, sphere := lines[0], lines[1]
	if !strings.Contains(base.Text, "6 + 2 * $augment0") || base.Signal != "spell_hand_1" {
		t.Errorf("a linha da Bola de Fogo não soma o aumento: %+v", base)
	}
	if !strings.Contains(sphere.Static, "3d6 de fogo") || !strings.Contains(sphere.Show, "$augment1 > 0") || sphere.Signal != "spell_hand_1" {
		t.Errorf("a esfera flamejante não troca a linha: %+v", sphere)
	}

	lance, _ := book.SpellByID("lanca-ignea-de-aleph")
	lines = spellRollLinesOf(lance, nil)
	if len(lines) != 4 || lines[2].Signal != "spell_hand_3" || !strings.Contains(lines[2].Show, "$augment0 > 0") {
		t.Errorf("a Lança Ígnea não tem a linha dos +2d6 sem tipo com o terceiro campo: %+v", lines)
	}

	vampire, _ := book.SpellByID("toque-vampirico")
	byText := false
	for _, line := range spellRollLinesOf(vampire, nil) {
		byText = byText || (line.ByText && strings.Contains(line.Show, "$augment2 > 0"))
	}
	if !byText {
		t.Error("o aprimoramento 2 do Toque Vampírico não diz que o dado sai pelo texto")
	}
}

// TestEverySpellHasAtMostOneUntypedAdd prende o que as linhas da folha supõem: a parcela do aumento sem tipo vai
// depois das parcelas do dado, na posição seguinte, e duas dessas numa magia disputariam o mesmo campo.
func TestEverySpellHasAtMostOneUntypedAdd(t *testing.T) {
	for _, spell := range book.Catalogs().Spells {
		untyped := 0
		for _, a := range spell.Augments {
			for _, add := range a.Adds {
				if add.Kind == "" {
					untyped++
				}
			}
		}
		if untyped > 1 {
			t.Errorf("%s tem %d aumentos sem tipo, e a folha dá um campo só para eles", spell.Name, untyped)
		}
	}
}

// A PARCELA DO CATALISADOR é a última, e o campo da mão dela casa com a ordem do servidor: na Lança Ígnea, o aumento sem
// tipo entra na frente quando ligado, e a linha muda de campo. A Barragem Elemental usa os quatro, e ela fica no quinto.
func TestTheCatalystLineTakesTheLastHandField(t *testing.T) {
	berry := []catalystChoice{{Catalyst: sheet.Catalyst{ItemID: 7, Name: "Baga-de-fogo", Effect: book.CatalystEffect{Adds: &book.SpellRoll{Dice: "1d6", Kind: "fogo"}}}}}
	for _, c := range []struct {
		spell string
		want  []string
	}{
		{"bola-de-fogo", []string{"spell_hand_2"}},
		{"lanca-ignea-de-aleph", []string{"spell_hand_3", "spell_hand_4"}},
		{"barragem-elemental-de-vectorius", []string{"spell_hand_5"}},
		{"sono", nil},
	} {
		spell, found := book.SpellByID(c.spell)
		if !found {
			t.Fatalf("a magia %q não existe", c.spell)
		}
		seen := []string{}
		for _, line := range spellRollLinesOf(spell, berry) {
			if line.Extra && !slices.Contains(seen, line.Signal) {
				seen = append(seen, line.Signal)
				if !strings.Contains(line.Show, "$spell_catalyst == '7'") || !line.BornHidden {
					t.Errorf("%s: a parcela da baga aparece sem ela escolhida: %q", c.spell, line.Show)
				}
			}
		}
		if !slices.Equal(seen, c.want) {
			t.Errorf("%s: a baga ocupa %v; want %v", c.spell, seen, c.want)
		}
	}
}

// OS DARDOS DA LANÇA ÍGNEA valem em vez do efeito normal (p196): com o aprimoramento ligado a folha não oferece dado nem
// campo da mão, que o servidor recusaria, e diz o que a conjuração cria.
func TestTheSheetOfTheDartsOffersNoRoll(t *testing.T) {
	spell, known := book.SpellByID("lanca-ignea-de-aleph")
	if !known {
		t.Fatal("a Lança Ígnea não está no catálogo")
	}
	darts := augmentSignal(1) + " > 0"
	said := false
	for _, line := range spellRollLinesOf(spell, nil) {
		if line.ByText {
			said = said || line.Show == darts && strings.Contains(line.Static, "4 × Dardo de lava")
			continue
		}
		if !strings.Contains(line.Show, "!("+darts+")") {
			t.Errorf("com os dardos ligados, a linha %q continua (mostra com %q)", line.Static, line.Show)
		}
	}
	if !said {
		t.Error("a folha não diz que a conjuração cria 4 dardos")
	}
}
