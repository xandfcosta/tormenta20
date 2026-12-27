package api

import (
	"fmt"
	"net/http"
	"testing"
)

// APAGAR A CAMPANHA ESQUECE A MEMÓRIA EFÊMERA DE CADA SESSÃO DELA: a lente e a aba escolhida moram no servidor, por
// sessão, e nada no banco as alcança.
//
// A ordem é frágil por natureza: as sessões saem por CASCATA, e depois dela não há como perguntar quais eram. A lista
// tirada depois do apagar volta vazia, e o laço não esquece ninguém.
func TestDeletingACampaignForgetsItsSessionsFirst(t *testing.T) {
	s := newTestServer(t)
	gm := seedUser(t, s, "dono@t.com")
	f := sceneFixture{s: s, gm: gm, campaignID: seedCampaign(t, s, gm)}
	// DUAS sessões: esquecer só a primeira da lista também é vazamento.
	sessions := []int64{seedSession(t, s, f.campaignID), seedSession(t, s, f.campaignID)}
	for _, session := range sessions {
		if _, err := f.s.boards.Open(t.Context(), session, "Cripta", "stone"); err != nil {
			t.Fatalf("abrir o tabuleiro da sessão %d: %v", session, err)
		}
		f.requests(t, f.gm, http.MethodPost,
			fmt.Sprintf("/campanhas/%d/sessoes/%d/tabuleiro/lente", f.campaignID, session), "")
		// O CONTROLE: sem memória guardada, "não sobrou nada" seria verdade desde o começo.
		if f.s.tableMemory.Watching(session) == 0 {
			t.Fatalf("a lente não deixou memória na sessão %d: o caso mediria o nada", session)
		}
	}

	rec := f.requests(t, f.gm, http.MethodPost, fmt.Sprintf("/campanhas/%d/excluir", f.campaignID), "")
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("excluir respondeu %d, queria 303", rec.Code)
	}
	// Excluída a mesa, a página dela não existe mais: quem excluiu volta à LISTA.
	if destination := rec.Header().Get("Location"); destination != "/campanhas" {
		t.Errorf("excluir mandou para %q, e a lista é /campanhas", destination)
	}

	for _, session := range sessions {
		if left := f.s.tableMemory.Watching(session); left != 0 {
			t.Errorf("a campanha apagada deixou %d entradas de memória da sessão %d: as sessões têm de ser listadas "+
				"ANTES do apagar, e esquecidas depois dele", left, session)
		}
	}
}
