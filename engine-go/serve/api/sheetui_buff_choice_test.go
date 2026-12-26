package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// A INVULNERABILIDADE PROTEGE CONTRA O MENTAL OU O FÍSICO, à escolha de quem conjura (p195): o escolhedor oferece as duas
// na linha da magia, a ficha diz só a escolhida, e é essa que recusa a condição. Aplicar a outra troca a que valia.
func TestTheInvulnerabilityChoiceDecidesWhichConditionIsRefused(t *testing.T) {
	f, id := fighterFixture(t)
	screen := func(tab string) string {
		return f.requests(t, f.player, http.MethodGet, fmt.Sprintf("/personagens/%d?tab=%s", id, tab), "").Body.String()
	}
	picker := screen("conditionals")
	for _, want := range []string{
		`aria-label="Versão de Invulnerabilidade"`, `aria-pressed="true" data-attr:aria-pressed="String(($buff_choice || &#39;mental&#39;) === &#39;mental&#39;)"`,
		`aplica/invulnerabilidade?tab=conditionals&amp;escolha=&#39; + ($buff_choice || &#39;mental&#39;))"`,
	} {
		if !strings.Contains(picker, want) {
			t.Errorf("o escolhedor de magia não traz %q", want)
		}
	}
	mark := func(condition string) string { return sheetPost(t, f, id, "/efeitos/condicao/"+condition, "") }
	apply := func(query string) string {
		return sceneRefusal(f.requests(t, f.player, http.MethodPost,
			fmt.Sprintf("/personagens/%d/efeitos/aplica/invulnerabilidade?tab=conditionals%s", id, query), "{}").Body.String())
	}
	for query, want := range map[string]string{
		"":                "Invulnerabilidade pede uma escolha entre Mental e Física",
		"&escolha=social": "Invulnerabilidade pede uma escolha entre Mental e Física",
	} {
		if got := apply(query); !strings.Contains(got, want) {
			t.Errorf("aplicar com %q recusou com %q, want %q", query, got, want)
		}
	}

	if refusal := apply("&escolha=mental"); refusal != "" {
		t.Fatalf("aplicar a proteção mental: %s", refusal)
	}
	if got := mark("pasmo"); !strings.Contains(got, "não fica pasmo: tem Invulnerabilidade") {
		t.Errorf("sob a proteção mental, marcar pasmo respondeu %q", got)
	}
	if line := screen("conditionals"); !strings.Contains(line, ">Proteção mental: imune a abalado, ") || strings.Contains(line, "invulnerabilidade-mental") {
		t.Error("a linha em vigor não diz a proteção mental, ou mostra a flag dela")
	}
	if block := screen("combat"); !strings.Contains(block, ">Invulnerabilidade, proteção mental · até o fim da cena<") {
		t.Error("a aba Combate não diz qual proteção dá a imunidade")
	}

	if refusal := apply("&escolha=fisica"); refusal != "" {
		t.Fatalf("trocar pela física: %s", refusal)
	}
	if got := mark("cego"); !strings.Contains(got, "não fica cego: tem Invulnerabilidade") {
		t.Errorf("sob a proteção física, marcar cego respondeu %q", got)
	}
	if got := mark("pasmo"); got != "" {
		t.Errorf("a física trocou a mental, e marcar pasmo ainda recusa: %q", got)
	}
}

// A MAGIA QUE NÃO PEDE VERSÃO recusa a que vier no endereço escrito à mão, em vez de gravar uma flag que ninguém lê.
func TestASpellWithoutVersionsRefusesAChoice(t *testing.T) {
	f, id := fighterFixture(t)
	rec := f.requests(t, f.player, http.MethodPost, fmt.Sprintf("/personagens/%d/efeitos/aplica/heroismo?tab=conditionals&escolha=mental", id), "{}")
	if got := sceneRefusal(rec.Body.String()); !strings.Contains(got, "Heroísmo não tem o que escolher") {
		t.Errorf("a recusa é %q", got)
	}
}
