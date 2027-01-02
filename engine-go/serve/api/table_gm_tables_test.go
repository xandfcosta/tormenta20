package api

import (
	"net/http"
	"strings"
	"testing"
)

// AS TABELAS NA MESA: o módulo Tabelas mostra os cartões do Improviso sem tirar o mestre da sessão, e são só dele. A CD de
// arrombar uma porta está ali.
func TestTheMasterConsultsTheTablesAtTheTable(t *testing.T) {
	f := newSceneFixture(t)
	page := f.tableUrl() + "/tabelas"

	if got := f.requests(t, f.player, http.MethodGet, page, "").Code; got != http.StatusForbidden {
		t.Errorf("o jogador abriu a página Tabelas com %d; want 403", got)
	}
	if table := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String(); strings.Contains(table, "Tabela 6-3") {
		t.Error("a mesa do jogador traz as tabelas do mestre")
	}
	for _, where := range []string{f.tableUrl(), page} {
		body := f.requests(t, f.gm, http.MethodGet, where, "").Body.String()
		for _, want := range []string{`<th scope="row">Madeira reforçada</th>`, "Tabela 6-4", "Desafio da busca", `aria-label="Grupos de tabelas"`} {
			if !strings.Contains(body, want) {
				t.Errorf("%s não tem %s", where, want)
			}
		}
	}
}
