package api

import (
	"fmt"
	"html"
	"net/http"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"t20engine/serve/web/sheetui"
)

// TODO SINAL NÃO TEXTUAL QUE A ABA AÇÕES LÊ É DECLARADO PELA MESA (ALE-499).
//
// A aba Ações é da ficha, mas quem a desenha é a página da Mesa, e é a Mesa que
// declara os sinais. Um sinal que a aba LÊ e ninguém declara nasce como texto
// vazio no Datastar — e o `Signals` da ficha, que espera número, falha a
// leitura INTEIRA: o servidor fica sem o `turn_target` também, e todo golpe da
// aba volta "escolha o alvo". Visto no navegador com o contador de degraus da
// Fúria (`stance_degrees`) e com a tira do impulso (`boost_*`).
//
// A varredura é sobre os campos do `Signals` que NÃO são texto: o texto vazio
// passa pela leitura, e são os outros que a derrubam. A ficha do caso tem as
// duas fontes conhecidas — Fúria com degraus e um impulso de guerreiro — e o
// controle afirma que ela as desenhou.
func TestEveryTypedSignalTheActionsSurfaceReadsIsDeclaredByTheTable(t *testing.T) {
	f, barbaro, _ := barbarianOnTurn(t)
	seedClasse(t, f.s, barbaro, "Guerreiro", 5)
	expectTypedSignalsDeclared(t, acoesDaMesa(t, f), "$stance_degrees", "$boost_power")
}

// A tira da dose só existe em arma com duas doses diferentes, e o caso acima não a vê.
func TestTheDoseStripSignalsAreDeclaredByTheTable(t *testing.T) {
	f, _ := doseAttackOnTurn(t)
	weapon := weaponWithInjection(t, f)
	loaded(t, f, weapon, "acido", "Ácido")
	loaded(t, f, weapon, "fogo-alquimico", "Fogo alquímico")
	expectTypedSignalsDeclared(t, acoesDaMesa(t, f), "$dose_weapon")
}

func expectTypedSignalsDeclared(t *testing.T, page string, controls ...string) {
	t.Helper()
	at := strings.Index(page, `id="actions-scene"`)
	if at < 0 {
		t.Fatal("a página da Mesa não desenhou a aba Ações")
	}
	surface := html.UnescapeString(page[at:])
	for _, control := range controls {
		if !strings.Contains(surface, control) {
			t.Fatalf("a aba Ações não lê %s — o caso não tem o que medir", control)
		}
	}

	declared := signalsDeclaredBy(page)
	typed := reflect.TypeOf(sheetui.Signals{})
	measured, missing := 0, []string{}
	for i := 0; i < typed.NumField(); i++ {
		field := typed.Field(i)
		name := strings.Split(field.Tag.Get("json"), ",")[0]
		if name == "" || name == "-" || isText(field.Type) {
			continue
		}
		if !strings.Contains(surface, "$"+name) {
			continue
		}
		measured++
		if declared[name] == "" {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	if measured == 0 {
		t.Fatal("nenhum sinal tipado lido pela aba Ações — o caso mediu nada")
	}
	if len(missing) > 0 {
		t.Errorf("a aba Ações lê %v e a Mesa não os declara (de %d sinais tipados lidos).\n"+
			"Declare cada um no `tableSignalsExpr` com o valor do tipo certo: sem isso ele nasce "+
			"texto, a leitura do `Signals` falha inteira e o golpe chega sem alvo.", missing, measured)
	}
}

// signalsDeclaredBy são os sinais que a página declara, com o valor de cada um.
func signalsDeclaredBy(page string) map[string]string {
	declared := map[string]string{}
	for _, m := range regexp.MustCompile(`data-signals="([^"]*)"`).FindAllStringSubmatch(page, -1) {
		for _, pair := range regexp.MustCompile(`([a-z_][a-z0-9_]*)\s*:\s*('[^']*'|\[[^\]]*\]|\{[^}]*\}|[^,}]+)`).FindAllStringSubmatch(html.UnescapeString(m[1]), -1) {
			declared[pair[1]] = pair[2]
		}
	}
	return declared
}

// A FICHA ABERTA DENTRO DA MESA lê os mesmos sinais que a ficha solta, e quem os declara é a página. O que a Mesa não
// declara nasce texto vazio no lugar do número: a leitura do corpo falha inteira, e o Conjurar com um aprimoramento ligado
// saía sem ele, com o botão dizendo o preço dos dois.
func TestEverySheetSignalIsDeclaredByTheTable(t *testing.T) {
	f := turnCasterAtTheTable(t, "Arcanista")
	alone := signalsDeclaredBy(f.requests(t, f.player, http.MethodGet, fmt.Sprintf("/personagens/%d", f.charID), "").Body.String())
	table := signalsDeclaredBy(f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String())
	if _, found := alone["augment0"]; !found {
		t.Fatal("a ficha solta não declara o augment0: o caso não tem o que comparar")
	}
	for name, value := range alone {
		if got, declared := table[name]; !declared || got != value {
			t.Errorf("a ficha declara %s: %s, e a Mesa diz %q: declare pelo `sheetui.SheetSignalsDeclared`, que serve às duas", name, value, got)
		}
	}
}

func isText(t reflect.Type) bool {
	for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice {
		t = t.Elem()
	}
	return t.Kind() == reflect.String
}
