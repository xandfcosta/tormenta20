package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// A LIBERDADE DIVINA DÁ IMUNIDADE A MOVIMENTO POR UMA RODADA (2 PM, p134): usar o poder a põe em vigor até a próxima vez de
// quem usou, e enquanto ela vale a ficha recusa a condição de movimento, com o nome do poder.
func TestDivineFreedomBarsMovementUntilTheNextTurn(t *testing.T) {
	f := newSceneFixture(t)
	id := devotedTo(t, f, "Clérigo", "valkaria")
	grantPowers(t, f, id, "liberdade-divina")
	if got := sheetPost(t, f, id, "/efeitos/condicao/lento", ""); got != "" {
		t.Fatalf("antes do poder, marcar lento foi recusado: %q", got)
	}
	sheetPost(t, f, id, "/efeitos/condicao/lento", "")

	rec := f.requests(t, f.player, http.MethodPost, fmt.Sprintf("/personagens/%d/poderes/usa/deus.valkaria.liberdade-divina", id), "{}")
	if refusal := sceneRefusal(rec.Body.String()); rec.Code != http.StatusOK || refusal != "" {
		t.Fatalf("usar a Liberdade Divina respondeu %d: %q", rec.Code, refusal)
	}
	if got := sheetPost(t, f, id, "/efeitos/condicao/lento", ""); !strings.Contains(got, "não fica lento: tem Liberdade Divina") {
		t.Errorf("com a Liberdade Divina em vigor, marcar lento respondeu %q", got)
	}
	screen := func(tab string) string {
		return f.requests(t, f.player, http.MethodGet, fmt.Sprintf("/personagens/%d?tab=%s", id, tab), "").Body.String()
	}
	if effects := screen("conditionals"); !strings.Contains(effects, ">Imune a efeitos de movimento<") {
		t.Error("a linha em vigor não diz a imunidade")
	}
	// "Até a sua próxima vez" sai do ESCOPO gravado, e é ele que encerra o efeito: a queda dele quando a vez volta é do
	// `TestTheChargeAddsTwoToTheAttackAndOpensTheGuardUntilTheChargersNextTurn`.
	if combat := screen("combat"); !strings.Contains(combat, ">Liberdade Divina · até a sua próxima vez<") {
		t.Error("a aba Combate não diz quem dá a imunidade e até quando")
	}
}
