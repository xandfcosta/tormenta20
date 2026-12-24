package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// SERVO MORTO-VIVO (p206): o cadáver vira um servo que fica até ser destruído. Ele acompanha como parceiro, se quem
// conjurou quiser, e pode ser sacrificado para evitar todo o dano.

const servantSpell = "servo-morto-vivo"

func sheetPageOf(t *testing.T, f sceneFixture, id int64) string {
	t.Helper()
	return f.requests(t, f.player, http.MethodGet, fmt.Sprintf("/personagens/%d", id), "").Body.String()
}

func TestTheServantStaysAsAPartnerOfTheChosenType(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 9, servantSpell)
	defense := ruleSheet(t, f, id).Defense.Total
	mustCastWith(t, f, id, servantSpell, `{"spell_partner":"guardiao"}`)
	wantPartners(t, f, id, "reanimado o cadáver", "Servo Morto-Vivo: guardião iniciante")
	if got := ruleSheet(t, f, id).Defense.Total; got != defense+2 {
		t.Errorf("com o guardião iniciante a Defesa foi de %d a %d; want +2 (p261)", defense, got)
	}
	endsTheDayOf(t, f.s, id)
	wantPartners(t, f, id, "a magia é instantânea, e no dia seguinte", "Servo Morto-Vivo: guardião iniciante")
	if screen := sheetTabOpen(t, f, id, "conditionals"); !strings.Contains(screen, "Esqueleto ou zumbi: guardião iniciante") {
		t.Error("a aba Efeitos não diz que o parceiro é um esqueleto ou zumbi")
	}
}

// Cada aprimoramento cria outro morto-vivo, com o patamar e os tipos dele.
func TestTheAugmentsOfTheServantChangeTheUndead(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 20, servantSpell)
	mustCastWith(t, f, id, servantSpell, `{"augment0":1,"spell_partner_2":"atirador"}`)
	mustCastWith(t, f, id, servantSpell, `{"augment1":1,"spell_partner_3":"assassino"}`)
	mustCastWith(t, f, id, servantSpell, `{"augment2":1,"spell_partner_4":"medico"}`)
	wantPartners(t, f, id, "o carniçal, a sombra e a múmia", "Servo Morto-Vivo: atirador veterano",
		"Servo Morto-Vivo: assassino veterano", "Servo Morto-Vivo: médico mestre")
	screen := sheetTabOpen(t, f, id, "conditionals")
	for _, title := range []string{"Carniçal: atirador veterano", "Sombra: assassino veterano", "Múmia: médico mestre"} {
		if !strings.Contains(screen, title) {
			t.Errorf("a aba Efeitos não diz %q", title)
		}
	}
}

func TestTheServantRefusesBeforeCharging(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 20, servantSpell)
	before, _ := loadedSheet(t, f, id)
	for _, c := range []struct{ name, signals, says string }{
		{"sem o tipo", `{}`, "escolha o tipo do esqueleto ou zumbi"},
		{"a sombra sem o tipo", `{"augment1":1,"spell_partner":"guardiao"}`, "escolha o tipo da sombra"},
		{"o tipo de outro morto-vivo", `{"spell_partner":"assassino"}`, "assassino"},
		{"dois mortos-vivos de uma vez", `{"augment0":1,"augment1":1,"spell_partner_2":"combatente","spell_partner_3":"combatente"}`, "um morto-vivo por vez"},
	} {
		if refusal := castsWith(t, f, id, servantSpell, c.signals); !strings.Contains(refusal, c.says) {
			t.Errorf("%s: a recusa saiu %q; want uma que diga %q", c.name, refusal, c.says)
		}
	}
	if after, partners := partnerCallSheet(t, f, id); len(partners) != 0 || after.ManaAvailable() != before.ManaAvailable() {
		t.Errorf("as recusas deixaram %v e %d PM; want nenhum parceiro e %d PM", partners, after.ManaAvailable(), before.ManaAvailable())
	}
}

// O servo que só obedece não é parceiro: fica escrito no efeito, sem bônus e sem vaga (decisão do dono).
func TestTheServantThatOnlyObeysIsListedWithoutABonus(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 9, servantSpell)
	defense := ruleSheet(t, f, id).Defense.Total
	mustCastWith(t, f, id, servantSpell, `{"spell_partner":"so-obedece"}`)
	wantPartners(t, f, id, "com o servo que só obedece")
	if got := ruleSheet(t, f, id).Defense.Total; got != defense {
		t.Errorf("o servo que só obedece mudou a Defesa de %d para %d", defense, got)
	}
	if screen := sheetTabOpen(t, f, id, "conditionals"); !strings.Contains(screen, "só obedece") || !strings.Contains(screen, "Esqueleto ou zumbi") {
		t.Error("a aba Efeitos não lista o servo que só obedece")
	}
	if !strings.Contains(sheetPageOf(t, f, id), "Sacrificar o esqueleto ou zumbi") {
		t.Error("o diálogo do PV não oferece sacrificar o servo que só obedece, e o livro fala em qualquer servo (p206)")
	}
	if refusal := castsWith(t, f, id, servantSpell, `{"spell_partner":"so-obedece","augment0":1}`); !strings.Contains(refusal, "carniçal") {
		t.Errorf("a escolha do campo de outro morto-vivo valeu para o carniçal: %q", refusal)
	}
}

// Sacrificar um servo evita TODO o dano (p206): o PV fica, o servo sai, e os outros continuam.
func TestSacrificingAServantAvoidsTheWholeDamage(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 9, servantSpell)
	if strings.Contains(sheetPageOf(t, f, id), "Sacrificar o esqueleto") {
		t.Error("o diálogo do PV oferece sacrificar um servo que não existe")
	}
	mustCastWith(t, f, id, servantSpell, `{"spell_partner":"guardiao"}`)
	mustCastWith(t, f, id, servantSpell, `{"augment0":1,"spell_partner_2":"combatente"}`)
	before, _ := loadedSheet(t, f, id)
	gesture := fmt.Sprintf("/efeitos/parceiro/%d/1", before.ActiveEffects[0].ID)
	page := sheetPageOf(t, f, id)
	for _, piece := range []string{"Sacrificar o esqueleto ou zumbi (guardião)", "Sacrificar o carniçal (combatente)", "uma vez por rodada", gesture} {
		if !strings.Contains(page, piece) {
			t.Errorf("o diálogo do PV não tem %q", piece)
		}
	}
	if refusal := sheetPost(t, f, id, gesture, ""); refusal != "" {
		t.Fatalf("sacrificar o servo foi recusado: %q", refusal)
	}
	wantPartners(t, f, id, "sacrificado o zumbi", "Servo Morto-Vivo: combatente veterano")
	if after, _ := loadedSheet(t, f, id); after.HpCurrent != before.HpCurrent {
		t.Errorf("o sacrifício mudou o PV de %d para %d; ele evita o dano", before.HpCurrent, after.HpCurrent)
	}
}

func TestTheServantSheetOffersTheTypesOfEachUndead(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 20, servantSpell)
	screen := sheetTabOpen(t, f, id, "spells")
	for _, piece := range []string{
		"Tipo do esqueleto ou zumbi", "Tipo do carniçal", "Tipo da sombra", "Tipo da múmia", "Montaria: cavalo",
		`<option value="so-obedece">`,
	} {
		if !strings.Contains(screen, piece) {
			t.Errorf("a folha do Servo Morto-Vivo não tem %q", piece)
		}
	}
}
