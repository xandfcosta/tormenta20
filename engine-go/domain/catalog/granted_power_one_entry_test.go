package catalog_test

import (
	"testing"

	"t20engine/domain/catalog"
	"t20engine/domain/catalog/transcript"
)

// UM PODER CONCEDIDO, UM VERBETE. O que a tela lê (a ação, o custo em PM, o limite de usos) e o que o motor soma
// (os modificadores, a arma natural) moram no mesmo verbete de `transcript.GrantedPowers`, com os deuses que o
// concedem numa lista. Uma lista à parte, uma linha por par (deus, poder), repetia o texto e a página do mesmo
// poder — e dava a ele um segundo uid.
func TestEveryGrantedPowerIsOneEntryWithTheGodsThatGrantIt(t *testing.T) {
	if _, ok := catalog.Resource("divine-powers"); ok {
		t.Error("o recurso `divine-powers` voltou: o poder concedido mora num verbete só de `granted-powers`, e " +
			"uma lista por par (deus, poder) é uma segunda cópia do mesmo poder")
	}
	godIDs := map[string]bool{}
	for _, god := range transcript.Gods {
		godIDs[god.ID] = true
	}
	names, uids, grantsPerGod := map[string]bool{}, map[string]bool{}, map[string]int{}
	for _, power := range transcript.GrantedPowers {
		if names[power.Name] {
			t.Errorf("%q tem dois verbetes: o poder que vários deuses concedem é UM, com os deuses numa lista", power.Name)
		}
		names[power.Name] = true
		if uids[power.UID] {
			t.Errorf("%q repete o uid %s de outro verbete", power.Name, power.UID)
		}
		uids[power.UID] = true
		if power.Description == "" || power.Action == "" {
			t.Errorf("%q não traz a regra ou a ação, que a folha do poder mostra", power.Name)
		}
		if power.BookPage < 132 || power.BookPage > 136 {
			t.Errorf("%q está na página %d, e os verbetes dos concedidos moram nas p132-136", power.Name, power.BookPage)
		}
		if len(power.Gods) == 0 {
			t.Errorf("%q não diz que deus o concede", power.Name)
		}
		for _, god := range power.Gods {
			if !godIDs[god] {
				t.Errorf("%q é concedido por %q, que não é o id de um deus do catálogo (`khalmyr`, e não `Khalmyr`)",
					power.Name, god)
			}
			grantsPerGod[god]++
		}
	}
	// O CONTROLE, pelo livro: a tabela da p127 tem 72 poderes, e cada um dos vinte deuses concede quatro.
	if len(names) != 72 {
		t.Errorf("%d poderes concedidos; a tabela da p127 tem 72", len(names))
	}
	for god := range godIDs {
		if grantsPerGod[god] != 4 {
			t.Errorf("%s concede %d poderes; cada deus do livro concede quatro (p127)", god, grantsPerGod[god])
		}
	}
}
