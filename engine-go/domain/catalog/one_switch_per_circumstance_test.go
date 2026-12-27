package catalog_test

import "testing"

// TestNoEntryOffersTwoSwitchesForTheSameCircumstance.
//
// A tela dos situacionais desenha UMA LINHA POR GRUPO, e o agrupamento é por
// FLAG. Um condicional de `context` não tem flag, então cada modificador vira o
// próprio grupo — e dois `context` com a MESMA nota na mesma entrada viram duas
// linhas idênticas, sem nada que as distinga.
//
// Foi o que aconteceu com a Torcida, que dá "+2 em testes de perícia e Defesa"
// (p131) e portanto são dois modificadores. O olho pegou na ficha; nenhum
// limiar pegaria.
//
// O conserto é de DADO: circunstância com mais de um modificador usa `flagOn`
// com flag compartilhada. Este guarda varre o catálogo inteiro para que a
// escolha valha para a entrada que nascer amanhã, e falha com o nome dela — a
// diferença entre "conserte isto" e "procure".
func TestNoEntryOffersTwoSwitchesForTheSameCircumstance(t *testing.T) {
	measured := 0
	for _, list := range everyModifierList(t) {
		perNote := map[string]int{}
		for _, m := range list.modifiers {
			if m.Condition == nil || m.Condition.C != "context" {
				continue
			}
			measured++
			perNote[m.Condition.Note]++
		}
		for note, n := range perNote {
			if n > 1 {
				t.Errorf("%s/%s: %d modificadores de `context` com a nota %q — a tela "+
					"desenha uma linha por grupo, e `context` não agrupa, então saem "+
					"%d interruptores idênticos. Use `flagOn` com uma flag "+
					"compartilhada.", list.resource, list.entry, n, note, n)
			}
		}
	}

	// O CONTROLE: havia `context` para medir. Sem ele, um catálogo que perdesse a chave `condition` passaria verde
	// sobre nada. O piso fica FOLGADO de propósito: calibrado no número de hoje, ele reprovaria quem converte
	// `context` em `flagOn`, que é o conserto.
	if measured < 10 {
		t.Fatalf("só %d modificadores de `context` no catálogo — o caso não estaria medindo nada", measured)
	}
}
