package api

import (
	"database/sql"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"t20engine/app"
	"t20engine/infra/events"
)

// O PERSONAGEM É DO JOGADOR, e a campanha só o vincula (decisão do dono): apagar a campanha solta a cópia, com o que ela
// viveu na mesa, e ela vira uma ficha solta da lista de quem a joga.
func TestDeletingACampaignLeavesThePlayersCharactersWithThem(t *testing.T) {
	f := newSceneFixture(t)
	draft := seedCharacterAtLevel(t, f.s, f.player, "Yrla", "Guerreiro", 4, 0, 0)
	campaignID, copyID := seatsACopy(t, f, draft, "A Queda de Tauron")
	if err := f.s.characterCommands().TouchVital(t.Context(), app.Caller{ID: f.player}, copyID, "pv", -7); err != nil {
		t.Fatalf("ferir a cópia: %v", err)
	}
	notice, stop := f.s.bus.Subscribe(events.OfCharacter(copyID))
	defer stop()

	if rec := f.requests(t, f.gm, http.MethodPost, fmt.Sprintf("/campanhas/%d/excluir", campaignID), ""); rec.Code != http.StatusSeeOther {
		t.Fatalf("excluir respondeu %d, queria 303", rec.Code)
	}

	row, err := f.s.fixtureWrites().GetCharacter(t.Context(), copyID)
	if err != nil {
		t.Fatalf("a cópia sumiu com a campanha: %v", err)
	}
	if row.CampaignId != (sql.NullInt64{}) || row.SourceCharacterId != (sql.NullInt64{}) {
		t.Errorf("a cópia ficou presa: campanha %v, rascunho %v; want as duas vazias", row.CampaignId, row.SourceCharacterId)
	}
	var damage int
	if err := f.s.pools.Writes.QueryRow(`SELECT hpDamage FROM character_damage WHERE characterId = ?`, copyID).Scan(&damage); err != nil || damage != 7 {
		t.Errorf("a cópia tem %d de dano (%v), e levou 7 na mesa: o que ela viveu fica com ela", damage, err)
	}
	list := castPage(t, f)
	for _, id := range []int64{draft, copyID} {
		if !strings.Contains(list, fmt.Sprintf(`href="/personagens/%d"`, id)) {
			t.Errorf("a ficha %d não está na lista de quem a joga", id)
		}
	}
	select {
	case <-notice.C:
	default:
		t.Error("a ficha aberta não soube que saiu da campanha")
	}
	f.charID = copyID
	if kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {}); !slices.Contains(kinds, "campaign-left") {
		t.Errorf("a linha do tempo não diz a saída da campanha: %v", kinds)
	}
}

// O PARCEIRO PASSADO volta com a campanha apagada: o empréstimo é entre personagens da mesma mesa.
func TestDeletingACampaignReturnsThePassedPartners(t *testing.T) {
	f, druid, warrior := lenderAndAlly(t)
	before := map[int64]int{druid: totalDefenseOf(t, f, druid), warrior: totalDefenseOf(t, f, warrior)}
	mustPassTo(t, f, druid, warrior, guardianCompanion)

	f.requests(t, f.gm, http.MethodPost, fmt.Sprintf("/campanhas/%d/excluir", f.campaignID), "")

	wantDefenses(t, f, "com a campanha apagada", before)
}
