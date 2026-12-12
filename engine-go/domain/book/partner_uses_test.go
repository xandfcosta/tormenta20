package book

import "testing"

// O PARCEIRO QUE VEM E VAI não tem contador de usos na ficha. "Uma vez por aventura, ele surge para ajudá-lo por
// uma cena" (Antigo Mestre, p94): a cena é quanto ele fica, e a aventura, que nada na ficha marca, é quem limita;
// "por um dia" (Amigos no Porto, p47) é quanto o amigo ajuda, e o livro não limita os usos. Cobrar 1 por cena ou
// 1 por dia tiraria da mesa um uso que o livro dá. Quem conta a aventura é a mesa, como na Riqueza do nobre.
func TestThePartnerThatComesAndGoesIsNotChargedBySheet(t *testing.T) {
	for _, c := range []struct{ id, name string }{
		{"origin.seguidor.antigo-mestre", "Antigo Mestre"},
		{"class.bucaneiro.amigos-no-porto", "Amigos no Porto"},
	} {
		spec := ActivationOf(c.id, c.name)
		if spec == nil {
			t.Fatalf("o catálogo não tem a ativação %s (%s)", c.name, c.id)
		}
		if scope := ChargedScope(*spec); scope != "" {
			t.Errorf("a ficha cobra o %s por %q; o livro não limita os usos dele por janela nenhuma que a ficha conte", c.name, scope)
		}
	}
}
