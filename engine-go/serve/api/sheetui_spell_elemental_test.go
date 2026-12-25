package api

import (
	"slices"
	"strings"
	"testing"

	"t20engine/domain/engine"
)

// CONJURAR ELEMENTAL (p185): o elemental é destruidor e mais um tipo do elemento dele, mestre e fora do limite, e dura
// enquanto quem conjurou o sustenta.

func elementalsOf(t *testing.T, f sceneFixture, id int64) []engine.Partner {
	t.Helper()
	dto, ec := loadedSheet(t, f, id)
	partners, _ := dto.Ruleset.PartnersOf(ec)
	return partners
}

func TestTheElementalIsADestroyerPlusATypeOfItsElement(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 17, "conjurar-elemental")
	before, _ := loadedSheet(t, f, id)
	defense := ruleSheet(t, f, id).Defense.Total
	mustCastWith(t, f, id, "conjurar-elemental", `{"spell_variety":"agua","spell_partner_2":"guardiao"}`)
	wantPartners(t, f, id, "depois de conjurar", "Conjurar Elemental: destruidor guardião mestre")
	if got := ruleSheet(t, f, id).Defense.Total; got != defense+4 {
		t.Errorf("com o guardião mestre a Defesa ficou %d; want %d (p261)", got, defense+4)
	}
	water := elementalsOf(t, f, id)[0]
	if !water.OutsideLimit || !strings.Contains(water.Unmodeled, "frio") || !strings.Contains(water.Unmodeled, "2 PM para causar 4d6") ||
		strings.Contains(water.Unmodeled, "4 PM") {
		t.Errorf("o elemental da água saiu fora do limite=%v com %q; want fora do limite, dano de frio e a habilidade por 2 PM", water.OutsideLimit, water.Unmodeled)
	}
	after, _ := loadedSheet(t, f, id)
	if len(after.ActiveEffects) != 1 || !after.ActiveEffects[0].Sustaining() {
		t.Errorf("a magia é sustentada, e a ficha tem %+v", after.ActiveEffects)
	}
	if spent := before.ManaAvailable() - after.ManaAvailable(); spent != 10 {
		t.Errorf("a magia de 4º círculo cobrou %d PM; want 10", spent)
	}
}

// Uma sustentada por vez (p227): conjurar de novo TROCA o elemental, e quem estava montado no antigo desmonta.
func TestCastingTheElementalAgainReplacesIt(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 17, "conjurar-elemental")
	mustCastWith(t, f, id, "conjurar-elemental", `{"spell_variety":"terra","spell_partner_4":"cavalo"}`)
	wantPartners(t, f, id, "o elemental da terra", "Conjurar Elemental: destruidor cavalo mestre")
	earth := elementalsOf(t, f, id)[0]
	if earth.MountRefusal != "" || earth.MountSize != "grande" {
		t.Fatalf("o elemental Grande da terra leva um humano: recusa %q, porte %q", earth.MountRefusal, earth.MountSize)
	}
	if refusal := powerCommand(t, f, id, "monta/"+earth.Key(), ""); refusal != "" {
		t.Fatalf("montar o elemental da terra foi recusado: %q", refusal)
	}
	mustCastWith(t, f, id, "conjurar-elemental", `{"spell_variety":"fogo","spell_partner_3":"combatente"}`)
	wantPartners(t, f, id, "conjurado de novo", "Conjurar Elemental: destruidor combatente mestre")
	if dto, _ := loadedSheet(t, f, id); dto.Mount != "" {
		t.Errorf("trocado o elemental, a ficha continua montada em %q", dto.Mount)
	}
	if fire := elementalsOf(t, f, id)[0]; fire.Key() == earth.Key() {
		t.Errorf("o elemental novo ficou com a chave do antigo, %q", fire.Key())
	}
}

// O cão de caça é Pequeno ou Médio na espécie, e não levaria um humano: o porte é o da magia, Grande.
func TestTheEarthElementalHasTheSizeOfTheSpell(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 17, "conjurar-elemental")
	mustCastWith(t, f, id, "conjurar-elemental", `{"spell_variety":"terra","spell_partner_4":"cao-de-caca"}`)
	if earth := elementalsOf(t, f, id)[0]; earth.MountRefusal != "" || earth.MountSize != "grande" {
		t.Errorf("o elemental com os números do cão de caça leva em porte %q, recusa %q; want grande, sem recusa", earth.MountSize, earth.MountRefusal)
	}
}

func TestTheAugmentsOfTheElemental(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 20, "conjurar-elemental")
	mustCastWith(t, f, id, "conjurar-elemental",
		`{"spell_variety":"terra","spell_partner_4":"trobo","spell_second_4":"guardiao","augment0":1}`)
	wantPartners(t, f, id, "o Enorme", "Conjurar Elemental: destruidor trobo guardião mestre")
	if huge := elementalsOf(t, f, id)[0]; huge.MountSize != "enorme" {
		t.Errorf("com +5 PM o elemental leva em porte %q; want enorme (recusa %q)", huge.MountSize, huge.MountRefusal)
	}
	defense := ruleSheet(t, f, id).Defense.Total
	mustCastWith(t, f, id, "conjurar-elemental", `{"augment1":1,"spell_partner":"vigilante","spell_partner_2":"guardiao",`+
		`"spell_ally_2":"aliado","spell_partner_3":"fortao","spell_partner_4":"combatente"}`)
	wantPartners(t, f, id, "um de cada", "Conjurar Elemental: destruidor vigilante mestre", "Conjurar Elemental: destruidor guardião mestre",
		"Conjurar Elemental: destruidor fortão mestre", "Conjurar Elemental: destruidor combatente mestre")
	var mine []bool
	for _, p := range elementalsOf(t, f, id) {
		mine = append(mine, p.InLimit)
	}
	if want := []bool{true, false, true, true}; !slices.Equal(mine, want) {
		t.Errorf("somam a quem conjurou %v; want %v: o da água ajuda um aliado", mine, want)
	}
	if got := ruleSheet(t, f, id).Defense.Total; got != defense-4 {
		t.Errorf("com o guardião no aliado, a Defesa ficou %d; want %d", got, defense-4)
	}
	if screen := sheetTabOpen(t, f, id, "conditionals"); !strings.Contains(screen, "Elemental da água: destruidor guardião mestre") ||
		!strings.Contains(screen, "ajuda outra criatura") {
		t.Error("a aba Efeitos não diz que o elemental da água ajuda um aliado")
	}
}

func TestTheElementalRefusesBeforeCharging(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 20, "conjurar-elemental")
	before, _ := loadedSheet(t, f, id)
	for _, c := range []struct{ name, signals, says string }{
		{"sem o elemento", `{"spell_partner":"vigilante"}`, "escolha o elemento"},
		{"sem o tipo", `{"spell_variety":"ar"}`, "escolha o tipo do elemental do ar"},
		{"com o tipo de outro elemento", `{"spell_variety":"ar","spell_partner":"medico"}`, "medico"},
		{"Enorme com um tipo só", `{"spell_variety":"ar","spell_partner":"vigilante","augment0":1}`, "escolha os 2 tipos do elemental do ar"},
		{"Enorme com o tipo repetido", `{"spell_variety":"ar","spell_partner":"vigilante","spell_second":"vigilante","augment0":1}`, "tipos diferentes"},
		{"um de cada com um faltando", `{"augment1":1,"spell_partner":"vigilante","spell_partner_2":"medico","spell_partner_3":"fortao"}`, "elemental da terra"},
	} {
		if refusal := castsWith(t, f, id, "conjurar-elemental", c.signals); !strings.Contains(refusal, c.says) {
			t.Errorf("%s: a recusa saiu %q; want uma que diga %q", c.name, refusal, c.says)
		}
	}
	if after, partners := partnerCallSheet(t, f, id); len(partners) != 0 || after.ManaAvailable() != before.ManaAvailable() {
		t.Errorf("as recusas cobraram %d PM e deixaram %v", before.ManaAvailable()-after.ManaAvailable(), partners)
	}
}

func TestTheElementalSheetAsksForTheElementAndItsTypes(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 17, "conjurar-elemental")
	screen := sheetTabOpen(t, f, id, "spells")
	for _, piece := range []string{
		"data-bind:spell_variety", `<option value="fogo">Fogo</option>`, "Tipo do elemental do ar", "O elemental do ar ajuda", "data-bind:spell_partner_4",
		"data-bind:spell_second_4", "data-bind:spell_ally_4", `<option value="cavalo">Montaria: cavalo</option>`,
	} {
		if !strings.Contains(screen, piece) {
			t.Errorf("a folha do Conjurar Elemental não tem %q", piece)
		}
	}
}
