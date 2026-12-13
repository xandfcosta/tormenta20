package api

import (
	"context"
	"strings"
	"testing"
)

// O TÍTULO (cavaleiro p55, nobre p80) dá, no início de cada aventura, 20 TO por nível na classe ou a ajuda de um
// parceiro veterano, um membro da corte (decisão do dono: dois gestos na folha, e quem conta a aventura é a mesa).

// titledNoble é o cavaleiro ou o nobre de 10º nível com a Autoridade Feudal e o Título, em sessão.
func titledNoble(t *testing.T, class, prefix, titleChoices string) (sceneFixture, int64) {
	t.Helper()
	f, id := classCharacterWithMpSpent(t, class, 10, 0)
	seedPowerChoices(t, f.s, id, `["`+prefix+`.autoridade-feudal","`+prefix+`.titulo"]`, titleChoices)
	return f, id
}

// O Usar do Título chama o membro da corte, veterano do tipo escolhido, até o fim da aventura: o fim da cena não o
// leva, e ele não custa PM.
func TestTheTitleCallsTheCourtMemberUntilTheEndOfTheAdventure(t *testing.T) {
	for _, c := range []struct{ class, prefix string }{{"Cavaleiro", "class.cavaleiro"}, {"Nobre", "class.nobre"}} {
		t.Run(c.class, func(t *testing.T) {
			title := c.prefix + ".titulo"
			f, id := titledNoble(t, c.class, c.prefix, `{"`+title+`":["guardiao"]}`)
			before, partners := partnerCallSheet(t, f, id)
			if want := "Título: guardião veterano (ausente)"; len(partners) != 1 || partners[0] != want {
				t.Fatalf("antes do Usar o %s tem %v; want %q", c.class, partners, want)
			}
			if refusal := powerCommand(t, f, id, "usa/"+title, ""); refusal != "" {
				t.Fatalf("chamar o membro da corte foi recusado: %q", refusal)
			}
			after, partners := partnerCallSheet(t, f, id)
			if want := "Título: guardião veterano"; len(partners) != 1 || partners[0] != want {
				t.Errorf("depois do Usar o %s tem %v; o livro dá um parceiro veterano (p55, p80)", c.class, partners)
			}
			if spent := before.ManaAvailable() - after.ManaAvailable(); spent != 0 {
				t.Errorf("chamar o membro da corte custou %d PM; o Título não cobra PM", spent)
			}
			if status, err := f.s.tableRules().EndScene(context.Background(), AuthUser{ID: f.player}, id); err != nil {
				t.Fatalf("expirar a cena: %d %v", status, err)
			}
			if _, partners := partnerCallSheet(t, f, id); len(partners) != 1 || strings.HasSuffix(partners[0], "(ausente)") {
				t.Errorf("o fim da cena levou o membro da corte (%v); ele ajuda pela aventura", partners)
			}
		})
	}
}

// Sem o tipo escolhido, o Usar do Título recusa antes de cobrar, e o tipo que falta é pendência do Escolher.
func TestTheTitleWithoutATypeIsRefused(t *testing.T) {
	f, id := titledNoble(t, "Cavaleiro", "class.cavaleiro", `{}`)
	if refusal := powerCommand(t, f, id, "usa/class.cavaleiro.titulo", ""); !strings.Contains(refusal, "tipo do parceiro") {
		t.Errorf("o Título sem o tipo saiu com a recusa %q", refusal)
	}
	if !strings.Contains(powerScreen(t, f, id), "/poderes/escolha/class.cavaleiro.titulo/guardiao") {
		t.Error("o Escolher não oferece o tipo do membro da corte")
	}
}

// A renda do Título: a folha diz quanto, 20 TO por nível na classe (p55, p80), e o gesto soma ao dinheiro da ficha.
// A conta é do servidor, e não do botão: quem recebe não diz quanto.
func TestTheTitleIncomeAddsTwentyTibarPerClassLevel(t *testing.T) {
	for _, c := range []struct{ class, prefix string }{{"Cavaleiro", "class.cavaleiro"}, {"Nobre", "class.nobre"}} {
		t.Run(c.class, func(t *testing.T) {
			f, id := titledNoble(t, c.class, c.prefix, `{}`)
			if screen := powerScreen(t, f, id); !strings.Contains(screen, "Receber T$ 200") {
				t.Errorf("a folha do Título não oferece a renda de 20 TO × 10º nível")
			}
			before := tibar(t, f, id)
			if refusal := powerCommand(t, f, id, "renda/"+c.prefix+".titulo", ""); refusal != "" {
				t.Fatalf("receber a renda foi recusado: %q", refusal)
			}
			if got := tibar(t, f, id) - before; got != 200 {
				t.Errorf("a renda somou T$ %v; o livro dá 20 TO por nível de %s (p55, p80)", got, strings.ToLower(c.class))
			}
		})
	}
}

// Só o Título tem renda: o gesto num poder sem ela recusa, e o dinheiro não muda.
func TestTheIncomeOfAPowerWithoutOneIsRefused(t *testing.T) {
	f, id := titledNoble(t, "Cavaleiro", "class.cavaleiro", `{}`)
	before := tibar(t, f, id)
	if refusal := powerCommand(t, f, id, "renda/class.cavaleiro.autoridade-feudal", ""); !strings.Contains(refusal, "renda") {
		t.Errorf("a renda da Autoridade Feudal saiu com a recusa %q", refusal)
	}
	if got := tibar(t, f, id); got != before {
		t.Errorf("o dinheiro foi de %v a %v num poder sem renda", before, got)
	}
}

// A renda é de quem tem o Título: o cavaleiro sem ele não a recebe pela rota.
func TestTheIncomeOfATitleTheSheetLacksIsRefused(t *testing.T) {
	f, id := classCharacterWithMpSpent(t, "Cavaleiro", 10, 0)
	before := tibar(t, f, id)
	if refusal := powerCommand(t, f, id, "renda/class.cavaleiro.titulo", ""); !strings.Contains(refusal, "não tem este poder") {
		t.Errorf("a renda de um Título que a ficha não tem saiu com a recusa %q", refusal)
	}
	if got := tibar(t, f, id); got != before {
		t.Errorf("o dinheiro foi de %v a %v sem o Título", before, got)
	}
}
