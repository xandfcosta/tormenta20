package api

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"t20engine/app"
)

// AS MAGIAS QUE DÃO PARCEIRO (Aliado Animal, p178; Montaria Arcana, p199): o tipo se escolhe ao conjurar, o parceiro
// existe enquanto a magia dura, e conjurar de novo acrescenta outro, até o limite da p260 (decisões do dono).

// casterKnowing é um conjurador com a magia no grimório, na ficha da cena.
func casterKnowing(t *testing.T, class string, level int64, spellID string) (sceneFixture, int64) {
	t.Helper()
	f, id := classCharacterWithMpSpent(t, class, level, 0)
	if _, err := f.s.characterCommands().LearnSpell(t.Context(), app.Caller{ID: f.player}, id, spellID); err != nil {
		t.Fatalf("aprender a magia %s: %v", spellID, err)
	}
	return f, id
}

// castsWith conjura pela rota da folha da magia, com os sinais do diálogo, e devolve a recusa.
func castsWith(t *testing.T, f sceneFixture, id int64, spellID, signals string) string {
	t.Helper()
	target := fmt.Sprintf("/personagens/%d/magias/conjura/%s?tab=spells", id, spellID)
	return sceneRefusal(f.requests(t, f.player, http.MethodPost, target, signals).Body.String())
}

func mustCastWith(t *testing.T, f sceneFixture, id int64, spellID, signals string) {
	t.Helper()
	if refusal := castsWith(t, f, id, spellID, signals); refusal != "" {
		t.Fatalf("conjurar %s com %s foi recusado: %q", spellID, signals, refusal)
	}
}

func wantPartners(t *testing.T, f sceneFixture, id int64, when string, want ...string) {
	t.Helper()
	if _, got := partnerCallSheet(t, f, id); !slices.Equal(got, want) {
		t.Errorf("%s, a ficha tem os parceiros %q; want %q", when, got, want)
	}
}

func TestTheAnimalAllyIsAVeteranPartnerOfTheChosenTypeForTheDay(t *testing.T) {
	f, id := casterKnowing(t, "Clérigo", 8, "aliado-animal")
	mustCastWith(t, f, id, "aliado-animal", `{"spell_partner":"guardiao"}`)
	wantPartners(t, f, id, "depois de conjurar", "Aliado Animal: guardião veterano")
	endsTheSceneOf(t, f.s, id)
	wantPartners(t, f, id, "a magia dura 1 dia, e no fim da cena", "Aliado Animal: guardião veterano")
	endsTheDayOf(t, f.s, id)
	wantPartners(t, f, id, "no fim do dia")
}

// Cobrar o PM e não trazer ninguém seria o gesto mentindo: a recusa vem antes.
func TestThePartnerSpellRefusesTheWrongTypesBeforeCharging(t *testing.T) {
	for _, c := range []struct{ name, spell, signals, says string }{
		{"sem o tipo", "aliado-animal", `{}`, "escolha o tipo do parceiro"},
		{"com um tipo que a magia não dá", "aliado-animal", `{"spell_partner":"assassino"}`, "assassino"},
		{"com o grifo, que é um monstro", "aliado-animal", `{"spell_partner":"grifo"}`, "grifo"},
		{"com dois animais e um tipo só", "aliado-animal", `{"spell_partner":"guardiao","augment2":1}`, "escolha o tipo dos 2 parceiros"},
		{"com dois animais do mesmo tipo", "aliado-animal", `{"spell_partner":"guardiao","spell_partner_2":"guardiao","augment2":1}`, "tipos diferentes"},
		{"com duas montarias, que são um tipo só", "aliado-animal", `{"spell_partner":"cavalo","spell_partner_2":"lobo","augment2":1}`, "tipos diferentes"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, id := casterKnowing(t, "Clérigo", 17, c.spell)
			before, _ := partnerCallSheet(t, f, id)
			if refusal := castsWith(t, f, id, c.spell, c.signals); !strings.Contains(refusal, c.says) {
				t.Errorf("a recusa saiu %q; want uma que diga %q", refusal, c.says)
			}
			after, partners := partnerCallSheet(t, f, id)
			if len(partners) != 0 || after.ManaAvailable() != before.ManaAvailable() {
				t.Errorf("a recusa cobrou %d PM e deixou %v", before.ManaAvailable()-after.ManaAvailable(), partners)
			}
		})
	}
}

func TestTheAugmentsChangeTheAnimalAlly(t *testing.T) {
	f, id := casterKnowing(t, "Clérigo", 17, "aliado-animal")
	// O MENSAGEIRO (+1 PM) não é parceiro: o animal leva o recado, e não pede tipo.
	mustCastWith(t, f, id, "aliado-animal", `{"augment0":1}`)
	wantPartners(t, f, id, "o mensageiro")
	mustCastWith(t, f, id, "aliado-animal", `{"spell_partner":"guardiao","spell_partner_2":"fortao","augment2":1}`)
	wantPartners(t, f, id, "+12 PM", "Aliado Animal: guardião veterano", "Aliado Animal: fortão veterano")
	mustCastWith(t, f, id, "aliado-animal", `{"spell_partner":"perseguidor","augment1":1}`)
	wantPartners(t, f, id, "conjurar de novo com +7 PM", "Aliado Animal: guardião veterano",
		"Aliado Animal: fortão veterano", "Aliado Animal: perseguidor mestre")
}

// Conjurar de novo com o limite cheio traz o parceiro, e ele não soma (p260). Dispensar o primeiro abre a vaga, sem
// encerrar a magia, e o último dispensado a encerra.
func TestThePartnerOverTheLimitWaitsForASeat(t *testing.T) {
	f, id := casterKnowing(t, "Clérigo", 8, "aliado-animal")
	for _, kind := range []string{"guardiao", "fortao", "perseguidor"} {
		mustCastWith(t, f, id, "aliado-animal", `{"spell_partner":"`+kind+`"}`)
	}
	seated := func() []bool {
		dto, ec := loadedSheet(t, f, id)
		partners, _ := dto.Ruleset.PartnersOf(ec)
		var out []bool
		for _, p := range partners {
			out = append(out, p.InLimit)
		}
		return out
	}
	if got := seated(); !slices.Equal(got, []bool{true, true, false}) {
		t.Fatalf("clérigo 8 com três aliados: as vagas saíram %v; o limite do veterano é dois (p260)", got)
	}
	dto, _ := loadedSheet(t, f, id)
	if len(dto.ActiveEffects) != 1 {
		t.Fatalf("as três conjurações abriram %d linhas; a ficha tem uma por magia", len(dto.ActiveEffects))
	}
	dismiss := func(position int) {
		t.Helper()
		if refusal := sheetPost(t, f, id, fmt.Sprintf("/efeitos/parceiro/%d/%d", dto.ActiveEffects[0].ID, position), ""); refusal != "" {
			t.Fatalf("dispensar o parceiro %d foi recusado: %q", position, refusal)
		}
	}
	dismiss(1)
	wantPartners(t, f, id, "dispensado o primeiro", "Aliado Animal: fortão veterano", "Aliado Animal: perseguidor veterano")
	if got := seated(); !slices.Equal(got, []bool{true, true}) {
		t.Errorf("dispensado o primeiro, as vagas saíram %v; o terceiro tinha de entrar na dele", got)
	}
	dismiss(2)
	dismiss(3)
	if dto, _ := loadedSheet(t, f, id); len(dto.ActiveEffects) != 0 {
		t.Errorf("sem parceiro nenhum, a magia continuou em vigor: %+v", dto.ActiveEffects)
	}
}

func TestTheArcaneMountIsRiddenAndLeavesWithItsRider(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 8, "montaria-arcana")
	mustCastWith(t, f, id, "montaria-arcana", `{"spell_partner":"cavalo"}`)
	wantPartners(t, f, id, "depois de conjurar", "Montaria Arcana: cavalo veterano")
	mount := func() string {
		dto, ec := loadedSheet(t, f, id)
		partners, _ := dto.Ruleset.PartnersOf(ec)
		return partners[0].Key()
	}
	if refusal := powerCommand(t, f, id, "monta/"+mount(), ""); refusal != "" {
		t.Fatalf("montar a Montaria Arcana foi recusado: %q", refusal)
	}
	if !riding(t, f, id) {
		t.Fatal("montado na Montaria Arcana, a ficha não diz montado")
	}
	// A segunda conjuração não tira o cavaleiro da primeira, e dispensar a primeira tira.
	mustCastWith(t, f, id, "montaria-arcana", `{"spell_partner":"ponei"}`)
	if !riding(t, f, id) {
		t.Fatal("conjurar outra montaria desmontou o arcanista")
	}
	dto, _ := loadedSheet(t, f, id)
	if refusal := sheetPost(t, f, id, fmt.Sprintf("/efeitos/parceiro/%d/1", dto.ActiveEffects[0].ID), ""); refusal != "" {
		t.Fatalf("dispensar a montaria foi recusado: %q", refusal)
	}
	if dto, _ := loadedSheet(t, f, id); dto.Mount != "" {
		t.Errorf("dispensada a montaria, a ficha continua montada em %q", dto.Mount)
	}
}

// A PERMANENTE baixa o PM máximo em 3 enquanto durar (p224), não sai com o dia, e a do dia abre outra linha.
func TestThePermanentArcaneMountLowersTheMaximumManaWhileItLasts(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 9, "montaria-arcana")
	before, _ := partnerCallSheet(t, f, id)
	mustCastWith(t, f, id, "montaria-arcana", `{"spell_partner":"cavalo","augment1":1}`)
	during, _ := partnerCallSheet(t, f, id)
	if fell := before.MpMax - during.MpMax; fell != 3 {
		t.Errorf("a montaria permanente baixou o PM máximo em %d; o livro diz 3 (p199)", fell)
	}
	mustCastWith(t, f, id, "montaria-arcana", `{"spell_partner":"ponei"}`)
	endsTheDayOf(t, f.s, id)
	wantPartners(t, f, id, "a do dia acaba e a permanente fica", "Montaria Arcana: cavalo veterano")
	dto, _ := loadedSheet(t, f, id)
	if refusal := sheetPost(t, f, id, fmt.Sprintf("/efeitos/encerra/%d", dto.ActiveEffects[0].ID), ""); refusal != "" {
		t.Fatalf("encerrar a montaria foi recusado: %q", refusal)
	}
	if after, _ := partnerCallSheet(t, f, id); after.MpMax != before.MpMax {
		t.Errorf("encerrada a montaria, o PM máximo ficou %d; want os %d de antes", after.MpMax, before.MpMax)
	}
}

// Cada +3 PM sobe uma categoria de tamanho: o pônei Médio, que não leva um humano, vira Grande e leva.
func TestTheArcaneMountGrowsUntilItCarriesTheRider(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 9, "montaria-arcana")
	mustCastWith(t, f, id, "montaria-arcana", `{"spell_partner":"ponei"}`)
	mustCastWith(t, f, id, "montaria-arcana", `{"spell_partner":"ponei","augment2":1}`)
	dto, ec := loadedSheet(t, f, id)
	partners, _ := dto.Ruleset.PartnersOf(ec)
	if len(partners) != 2 {
		t.Fatalf("a ficha tem %d parceiros; want os dois pôneis", len(partners))
	}
	if partners[0].MountRefusal == "" || partners[1].MountRefusal != "" || partners[1].MountSize != "grande" {
		t.Errorf("o pônei comum recusa com %q, e o aumentado leva em %q (recusa %q); want só o segundo, em porte grande",
			partners[0].MountRefusal, partners[1].MountSize, partners[1].MountRefusal)
	}
}

// A FOLHA DA MAGIA pede o tipo antes de conjurar, com as espécies de montaria pelo nome, e o Conjurar da linha a abre
// em vez de conjurar direto: sem o tipo, o servidor recusaria.
func TestThePartnerSpellSheetAsksForTheType(t *testing.T) {
	f, id := casterKnowing(t, "Clérigo", 8, "aliado-animal")
	screen := sheetTabOpen(t, f, id, "spells")
	for _, piece := range []string{
		"data-bind:spell_partner", `<option value="ajudante">Ajudante</option>`,
		`<option value="lobo">Montaria: lobo</option>`, "data-bind:spell_partner_2",
	} {
		if !strings.Contains(screen, piece) {
			t.Errorf("a aba Magias não tem %q", piece)
		}
	}
	if strings.Contains(screen, `<option value="grifo">`) {
		t.Error("a magia oferece o grifo, que é um monstro, e ela pede um animal (p178)")
	}
	f, id = casterKnowing(t, "Arcanista", 8, "montaria-arcana")
	if screen := sheetTabOpen(t, f, id, "spells"); strings.Contains(screen, "data-bind:spell_partner_2") {
		t.Error("a Montaria Arcana traz um parceiro só, e a folha pede dois")
	}
}

// OS PARCEIROS moram na folha da magia em vigor, na aba Efeitos, com o Montar, o que a magia dá a mais e o Dispensar
// quando há mais de um. Montado na Arcana, o Misticismo vale no lugar de Cavalgar (p199).
func TestThePartnersOfASpellLiveInItsEffect(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 8, "montaria-arcana")
	mustCastWith(t, f, id, "montaria-arcana", `{"spell_partner":"cavalo"}`)
	screen := sheetTabOpen(t, f, id, "conditionals")
	for _, piece := range []string{"Cavalo veterano", "Montar: Cavalo veterano", "terreno difícil", "· cavalo veterano"} {
		if !strings.Contains(screen, piece) {
			t.Errorf("a aba Efeitos não diz %q", piece)
		}
	}
	if strings.Contains(screen, "Dispensar") {
		t.Error("com um parceiro só, o Dispensar repete o Tirar da magia")
	}
	mustCastWith(t, f, id, "montaria-arcana", `{"spell_partner":"ponei"}`)
	dto, _ := loadedSheet(t, f, id)
	effect := dto.ActiveEffects[0].ID
	if screen := sheetTabOpen(t, f, id, "conditionals"); !strings.Contains(screen, fmt.Sprintf("/efeitos/parceiro/%d/2", effect)) {
		t.Error("com dois parceiros, a folha não oferece dispensar o segundo")
	}
	if refusal := powerCommand(t, f, id, fmt.Sprintf("monta/spell:%d:1:cavalo", effect), ""); refusal != "" {
		t.Fatalf("montar foi recusado: %q", refusal)
	}
	if screen := sheetTabOpen(t, f, id, "conditionals"); !strings.Contains(screen, "Cavalgar ou Misticismo") {
		t.Error("montado na Montaria Arcana, as regras de montar não dizem que o Misticismo serve")
	}
}
