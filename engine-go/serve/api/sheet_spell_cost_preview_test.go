package api

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// O CUSTO NA FOLHA É O QUE O SERVIDOR COBRA: a cada caso, a prévia diz um número, a conjuração com as mesmas escolhas gasta
// o PM, e os dois têm de ser o mesmo. A soma que a folha fazia no navegador não via os cortes de poder.
func TestTheCostOnTheSheetIsWhatTheCastCharges(t *testing.T) {
	for _, c := range []struct {
		name, class, powers, spell, signals string
		want                                int64
	}{
		{"sem corte, com um aprimoramento", "Clérigo", `[]`, "curar-ferimentos", `{"augment1":2}`, 3},
		{"a Alta Arcana corta pela metade, depois da soma (p39)", "Arcanista", `[]`, "bola-de-fogo", `{"augment0":1}`, 2},
		{"a Força da Natureza tira 2 (p63)", "Druida", `["class.druida.forca-da-natureza"]`, "curar-ferimentos", `{"augment1":3}`, 2},
		{"o truque sai de graça (p171)", "Arcanista", `[]`, "explosao-de-chamas", `{"augment0":1}`, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := turnCasterAtTheTable(t, c.class)
			seedPowerChoices(t, f.s, f.charID, c.powers, "{}")
			previewSays(t, previewsCast(t, f, c.spell, c.signals), fmt.Sprintf(`"spell_cost":"%d"`, c.want))
			if refusal, spent := castWith(t, f, c.spell, c.signals); refusal != "" || spent != c.want {
				t.Errorf("a conjuração gastou %d PM (recusa %q); want %d", spent, refusal, c.want)
			}
		})
	}
}

// ANTES DE QUALQUER ESCOLHA a folha e a linha da aba Ações já dizem o preço cortado: a Bola de Fogo, de 3 PM na tabela
// (p170), sai por 2 com o Foco em Magia (p131).
func TestTheBareCostAlreadyHasTheCut(t *testing.T) {
	f := newSceneFixture(t)
	learnSpell(t, f, "bola-de-fogo")
	if refusal := powerCommand(t, f, f.charID, spellFocusPath+"bola-de-fogo", ""); refusal != "" {
		t.Fatalf("escolher Bola de Fogo no Foco em Magia foi recusado: %q", refusal)
	}
	fire := entre(t, spellScreen(t, f, f.charID), `id="spell-bola-de-fogo"`, "</dialog>")
	if !regexp.MustCompile(`Custo <b[^>]*>2 PM</b>`).MatchString(fire) {
		t.Errorf("a folha da Bola de Fogo não abre dizendo 2 PM:\n%s", recorte(fire))
	}
	if line := castLineOf(t, acoesDaMesa(t, f), "Bola de Fogo"); !strings.Contains(line, "2 PM") || strings.Contains(line, "3 PM") {
		t.Errorf("a linha da aba Ações não diz 2 PM:\n%s", recorte(line))
	}
}

// A magia SEM DADO também tem preço que muda: a folha da Luz pergunta ao servidor a cada escolha.
func TestTheSheetOfASpellWithoutDiceAsksItsCost(t *testing.T) {
	f := newSceneFixture(t)
	learnSpell(t, f, "luz")
	if light := entre(t, spellScreen(t, f, f.charID), `id="spell-luz"`, "</dialog>"); !strings.Contains(light, "/magias/previa/luz") {
		t.Errorf("a folha da Luz não pergunta o custo das escolhas:\n%s", recorte(light))
	}
}

// A escolha que o livro não aceita NÃO TEM PREÇO: a folha diz a recusa, e o custo vai vazio em vez do da magia sem escolha,
// que sugeriria um preço para o que não se pode conjurar. O truque não aceita outro aprimoramento (p171).
func TestARefusedChoiceHasNoCost(t *testing.T) {
	f := turnCasterAtTheTable(t, "Arcanista")
	previewSays(t, previewsCast(t, f, "explosao-de-chamas", `{"augment0":1,"augment1":1}`), `"spell_cost":""`, `"spell_preview_help":"`)
}
