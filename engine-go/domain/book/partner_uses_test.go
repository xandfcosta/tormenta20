package book

import (
	"testing"

	"t20engine/domain/catalog/transcript"
)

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

// A CHAMADA DE PARCEIRO LIGA DUAS PONTAS que nada mais liga: o parceiro do poder diz qual ativação o chama
// (`PresentWhile`), e a ativação grava o efeito que o faz existir. Um id que não casa deixa um Usar que cobra o PM
// e não chama ninguém, ou um parceiro que nenhum gesto chama — e os dois passam sem erro.
func TestEveryPartnerCallLinksAPowerAndItsActivation(t *testing.T) {
	called := map[string]string{}
	note := func(owner string, grant *transcript.PartnerGrant) {
		if grant != nil && grant.PresentWhile != "" {
			called[grant.PresentWhile] = owner
		}
	}
	for _, p := range transcript.ClassPowers {
		note(p.ID, p.Partner)
	}
	for _, p := range transcript.GeneralPowers {
		note(p.ID, p.Partner)
	}
	for _, o := range transcript.Origins {
		note(o.UniquePower.ID, o.UniquePower.Partner)
	}
	for _, p := range transcript.GrantedPowers {
		note(p.ID, p.Partner)
	}
	calls := map[string]bool{}
	for _, spec := range Activations() {
		if spec.CallsPartner() {
			calls[spec.ID] = true
			if called[spec.ID] == "" {
				t.Errorf("%s chama parceiro, e nenhum poder diz que o parceiro dele vem desta ativação: o Usar cobraria o PM e não chamaria ninguém; ponha `PresentWhile: %q` no parceiro do poder", spec.ID, spec.ID)
			}
		}
	}
	if len(calls) == 0 {
		t.Fatal("nenhuma ativação chama parceiro: o guarda não mediu nada")
	}
	for use, owner := range called {
		if !calls[use] {
			t.Errorf("o parceiro de %s vem de %q, e essa ativação não chama parceiro: nenhum gesto o chama; dê a ela `Grant: &ActivationGrant{Kind: %q}`", owner, use, GrantPartner)
		}
	}
}
