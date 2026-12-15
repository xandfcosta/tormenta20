package live

import (
	"strings"
	"testing"
)

// O FATO DE ABERTURA NÃO ABRE O QUE JÁ ESTÁ ABERTO (decisão do dono): a regra confere o id antes de decidir, e o
// `applyTo` confere de novo, para a linha do tempo nunca ter dois testes ou dois relógios com o mesmo endereço.
func TestAnOpeningFactRefusesAnIDAlreadyOpen(t *testing.T) {
	st := EmptyRuntimeState()
	st.ExtendedTests = []ExtendedTest{{ID: "porta", Name: "Derrubar Porta", Required: 3}}
	st.HazardClocks = []HazardClock{{ID: "sala", Hazard: "Sala Esmagadora", Rounds: 3}}

	cases := []struct {
		name string
		fact SessionFact
		says string
	}{
		{"o teste avulso com o id de um aberto", ExtendedTestOpened{Test: ExtendedTest{ID: "porta", Name: "Outra", Required: 3}}, `"porta"`},
		{"o perigo com o id de um relógio aberto", ComplexHazardOpened{
			Clock: HazardClock{ID: "sala", Hazard: "Outra Sala"},
			Tests: []ExtendedTest{{ID: "paredes", Hazard: "sala", Name: "Segurar Paredes"}},
		}, `"sala"`},
		{"o perigo com um teste de id já aberto", ComplexHazardOpened{
			Clock: HazardClock{ID: "nova", Hazard: "Outra Sala"},
			Tests: []ExtendedTest{{ID: "porta", Hazard: "nova", Name: "Derrubar Porta"}},
		}, `"porta"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			before := len(st.ExtendedTests) + len(st.HazardClocks)
			err := ApplySessionFact(st, c.fact)
			if err == nil || !strings.Contains(err.Error(), c.says) {
				t.Errorf("%s respondeu %v; want a recusa que diz %s", c.fact.FactKind(), err, c.says)
			}
			if after := len(st.ExtendedTests) + len(st.HazardClocks); after != before {
				t.Errorf("a recusa deixou %d aberturas, e havia %d", after, before)
			}
		})
	}
}
