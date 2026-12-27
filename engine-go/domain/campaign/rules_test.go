package campaign

import (
	"strings"
	"testing"

	"t20engine/domain/refusal"
)

// Os guardas das regras da CAMPANHA.

// O nome é aparado ANTES de medido, e é isso que faz um nome de puros espaços
// ser recusado em vez de virar campanha sem título no livro.
func TestACampaignNameIsTrimmedBeforeItIsMeasured(t *testing.T) {
	if _, errs := Name("   "); len(errs) == 0 {
		t.Error("nome de puros espaços passou — a campanha nasceria sem título")
	}
	name, failures := Name("  A Queda de Tauron  ")
	if len(failures) > 0 {
		t.Fatalf("nome válido recusado: %v", failures)
	}
	if name != "A Queda de Tauron" {
		t.Errorf("nome = %q, queria sem os espaços das pontas", name)
	}
}

// A medida é em RUNAS e não em bytes. Um limite que encolhe conforme os acentos
// é um limite que mente: "Coração" tem 7 caracteres para quem escreve e 8 bytes
// para quem conta errado.
//
// Os tetos vão escritos à mão, 120 e 2000, que são os que a recusa diz ao mestre: tirados da constante, o teste
// aceitaria qualquer número nela. O do texto é do SERVIDOR: uma regra que mora só no formulário some junto com ele.
func TestTheLimitsCountCharactersAndNotBytes(t *testing.T) {
	name := func(text string) refusal.ByField { _, errs := Name(text); return errs }
	description := func(text string) refusal.ByField { _, errs := Description(&text); return errs }
	for _, c := range []struct {
		field   string
		judge   func(string) refusal.ByField
		letter  string
		ceiling int
	}{
		{"nome", name, "ç", 120},
		{"descrição", description, "ã", 2000},
	} {
		if errs := c.judge(strings.Repeat(c.letter, c.ceiling)); len(errs) > 0 {
			t.Errorf("%s: %d caracteres acentuados foram recusados: %v", c.field, c.ceiling, errs)
		}
		if errs := c.judge(strings.Repeat(c.letter, c.ceiling+1)); len(errs) == 0 {
			t.Errorf("%s: %d caracteres passaram, e o teto é %d", c.field, c.ceiling+1, c.ceiling)
		}
	}
}

// Descrição vazia (ou de puros espaços) sai VAZIA, e quem grava a traduz para
// NULL nos DOIS caminhos, criar e editar. Sem isso o cliente lê "" de um e null
// do outro para a mesma entrada.
func TestAnEmptyDescriptionIsNullAndNotAnEmptyString(t *testing.T) {
	for _, entry := range []string{"", "   ", "\n\t "} {
		got, errs := Description(&entry)
		if len(errs) > 0 {
			t.Fatalf("descrição %q recusada: %v", entry, errs)
		}
		if got != "" {
			t.Errorf("descrição %q virou %q em vez de vazia", entry, got)
		}
	}
	// Ausente também é vazia, e é caso diferente: "não mandei o campo". Quem
	// grava é que traduz vazio para NULL — a regra devolve texto.
	if got, _ := Description(nil); got != "" {
		t.Error("descrição ausente virou valor")
	}
}

// A REGRA INVENTADA É RECUSADA, e a mensagem nomeia o valor e o esperado.
//
// Identificador que o motor não implementa não entra no banco: ele ficaria lá
// sem interruptor na tela que o desfizesse.
//
// A garantia mora aqui, onde a REGRA está, e não num teste de status de rota: é
// daqui que a cena das campanhas a chama, no comando que grava os
// interruptores.
func TestAnUnknownRuleIsRefusedNamingTheValue(t *testing.T) {
	accepted, msg := NormalizeIgnoredRules([]string{"munição"})

	if msg == "" {
		t.Fatal("a regra inventada foi aceita")
	}
	if !strings.Contains(msg, "munição") {
		t.Errorf("a mensagem não nomeia o valor recusado: %q", msg)
	}
	if !strings.Contains(msg, "carga") {
		t.Errorf("a mensagem não nomeia o que se esperava: %q", msg)
	}
	// CONTROLE: uma regra BOA passa. Sem ele, a asserção acima seria verdadeira
	// sobre uma função que recusa tudo.
	if _, msg := NormalizeIgnoredRules([]string{"carga"}); msg != "" {
		t.Errorf("a `carga` é uma regra do catálogo e foi recusada: %q", msg)
	}
	_ = accepted
}
