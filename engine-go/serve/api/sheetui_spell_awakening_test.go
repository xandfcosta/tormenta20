package api

import (
	"fmt"
	"strings"
	"testing"

	"t20engine/app"
)

// DESPERTAR CONSCIÊNCIA (p190): o animal ou a planta vira parceiro veterano por 1 dia; num parceiro que a ficha já tem,
// sobe um tipo dele em um patamar, uma vez por parceiro.

// druidWithBear é um druida com um companheiro animal guardião e o Despertar no grimório.
func druidWithBear(t *testing.T, level int64) (sceneFixture, int64) {
	t.Helper()
	f, id := classCharacterWithMpSpent(t, "Druida", level, 0)
	seedPowerChoices(t, f.s, id, `["class.druida.companheiro-animal"]`, `{"class.druida.companheiro-animal":["guardiao"]}`)
	if _, err := f.s.characterCommands().LearnSpell(t.Context(), app.Caller{ID: f.player}, id, "despertar-consciencia"); err != nil {
		t.Fatalf("aprender o Despertar Consciência: %v", err)
	}
	return f, id
}

const bearKey = "class.druida.companheiro-animal:guardiao"

func TestTheAwakeningBringsANewVeteranPartner(t *testing.T) {
	f, id := casterKnowing(t, "Druida", 10, "despertar-consciencia")
	mustCastWith(t, f, id, "despertar-consciencia", `{"spell_partner":"vigilante"}`)
	wantPartners(t, f, id, "despertado o animal", "Despertar Consciência: vigilante veterano")
	if refusal := castsWith(t, f, id, "despertar-consciencia", `{"spell_partner":"assassino"}`); !strings.Contains(refusal, "assassino") {
		t.Errorf("o assassino não está na lista da p190, e a recusa saiu %q", refusal)
	}
}

func TestTheAwakeningRaisesAPartnerOnceByOneTier(t *testing.T) {
	f, id := druidWithBear(t, 10)
	_, before := partnerCallSheet(t, f, id)
	if len(before) != 1 || !strings.HasSuffix(before[0], "guardião veterano") {
		t.Fatalf("o druida 10 começa com %v; o teste pede o guardião veterano", before)
	}
	defense := ruleSheet(t, f, id).Defense.Total
	mustCastWith(t, f, id, "despertar-consciencia", `{"spell_partner":"`+bearKey+`|guardiao"}`)
	wantPartners(t, f, id, "melhorado o companheiro", "Companheiro Animal: guardião mestre")
	if got := ruleSheet(t, f, id).Defense.Total; got != defense+1 {
		t.Errorf("de veterano a mestre a Defesa foi de %d a %d; want +1 (p261)", defense, got)
	}
	if refusal := castsWith(t, f, id, "despertar-consciencia", `{"spell_partner":"`+bearKey+`|guardiao"}`); !strings.Contains(refusal, "uma vez por parceiro") {
		t.Errorf("melhorar o mesmo parceiro de novo: a recusa saiu %q", refusal)
	}
	screen := sheetTabOpen(t, f, id, "conditionals")
	for _, piece := range []string{"Companheiro Animal: guardião mestre", "melhorado enquanto a magia durar", "melhora Companheiro Animal (guardião)"} {
		if !strings.Contains(screen, piece) {
			t.Errorf("a aba Efeitos não diz %q, e é ela que mostra quem a magia melhorou", piece)
		}
	}
	mustCastWith(t, f, id, "despertar-consciencia", `{"spell_partner":"vigilante"}`)
	if screen := sheetTabOpen(t, f, id, "conditionals"); !strings.Contains(screen, "Desfazer: Companheiro Animal") || !strings.Contains(screen, "Dispensar: Vigilante veterano") {
		t.Error("com um melhorado e um novo, a folha não oferece desfazer um e dispensar o outro")
	}
	endsTheDayOf(t, f.s, id)
	wantPartners(t, f, id, "no fim do dia", before[0])
}

// O parceiro que já é MESTRE recebe outro tipo, iniciante.
func TestTheAwakeningGivesAMasterAnotherType(t *testing.T) {
	f, id := druidWithBear(t, 18)
	_, before := partnerCallSheet(t, f, id)
	if len(before) != 1 || !strings.HasSuffix(before[0], "guardião mestre") {
		t.Fatalf("o druida 18 começa com %v; o teste pede o guardião mestre", before)
	}
	mustCastWith(t, f, id, "despertar-consciencia", `{"spell_partner":"`+bearKey+`|combatente"}`)
	wantPartners(t, f, id, "despertado o mestre", "Companheiro Animal: guardião mestre combatente iniciante")
	if refusal := castsWith(t, f, id, "despertar-consciencia", `{"spell_partner":"`+bearKey+`|assassino"}`); refusal == "" {
		t.Error("o assassino não está entre os tipos da p190, e a magia o deu ao companheiro")
	}
}

// A permanente sobre um parceiro baixa o PM máximo (p224) enquanto durar.
func TestThePermanentAwakeningOfAPartnerLowersTheMaximumMana(t *testing.T) {
	f, id := druidWithBear(t, 10)
	before, _ := partnerCallSheet(t, f, id)
	mustCastWith(t, f, id, "despertar-consciencia", `{"spell_partner":"`+bearKey+`|guardiao","augment1":1}`)
	endsTheDayOf(t, f.s, id)
	wantPartners(t, f, id, "a permanente depois do dia", "Companheiro Animal: guardião mestre")
	during, _ := partnerCallSheet(t, f, id)
	if fell := before.MpMax - during.MpMax; fell != 3 {
		t.Errorf("a permanente baixou o PM máximo em %d; want 3", fell)
	}
	if refusal := sheetPost(t, f, id, fmt.Sprintf("/efeitos/encerra/%d", during.ActiveEffects[0].ID), ""); refusal != "" {
		t.Fatalf("encerrar foi recusado: %q", refusal)
	}
	if after, _ := partnerCallSheet(t, f, id); after.MpMax != before.MpMax {
		t.Errorf("encerrada a magia, o PM máximo ficou %d; want %d", after.MpMax, before.MpMax)
	}
}

func TestTheAwakeningSheetOffersNewAndExistingPartners(t *testing.T) {
	f, id := druidWithBear(t, 10)
	screen := sheetTabOpen(t, f, id, "spells")
	for _, piece := range []string{
		`<optgroup label="Parceiro novo, veterano">`, `<option value="medico">Médico</option>`,
		`<optgroup label="Melhorar um parceiro seu">`,
		`<option value="` + bearKey + `|guardiao">Companheiro Animal, guardião veterano: guardião vira mestre</option>`,
	} {
		if !strings.Contains(screen, piece) {
			t.Errorf("a folha do Despertar Consciência não tem %q", piece)
		}
	}
}
