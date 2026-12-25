package api

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"t20engine/domain/engine"
)

// ANIMAR OBJETOS (p179): quem conjura diz o tamanho e quantos objetos de cada tipo, e cada um é um parceiro à parte, que
// ajuda quem conjurou ou outra criatura (decisões do dono).

const objectsSpell = "animar-objetos"

func TestTheAnimatedObjectsArePartnersOfTheTypesOfTheirSize(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 13, objectsSpell)
	before := ruleSheet(t, f, id).Defense.Total
	// Os campos do grupo: Minúsculo assassino e combatente, Pequeno combatente e guardião.
	mustCastWith(t, f, id, objectsSpell, `{"spell_variety":"pequenos","spell_count_2":"3","spell_count_4":2}`)
	wantPartners(t, f, id, "animados cinco objetos", "Animar Objetos: combatente iniciante", "Animar Objetos: combatente iniciante",
		"Animar Objetos: combatente iniciante", "Animar Objetos: guardião iniciante", "Animar Objetos: guardião iniciante")
	if got := ruleSheet(t, f, id).Defense.Total; got != before+2 {
		t.Errorf("dois guardiões iniciantes levaram a Defesa de %d a %d; want +2, porque parceiros não acumulam entre si (p226)", before, got)
	}
	screen := sheetTabOpen(t, f, id, "conditionals")
	for _, piece := range []string{"Objeto Minúsculo: combatente iniciante", "Objeto Pequeno: guardião iniciante",
		"For −3, Des 4, 5 PV", "For −2, Des 2, 10 PV", "não conta no limite", "objeto Minúsculo ×3 · objeto Pequeno ×2"} {
		if !strings.Contains(screen, piece) {
			t.Errorf("a aba Efeitos não diz %q", piece)
		}
	}
	// Um combatente e um guardião contam, e os outros três dizem que não somam.
	if got := strings.Count(screen, "não soma: vale o maior entre parceiros"); got != 3 {
		t.Errorf("a aba Efeitos diz que %d bônus não somam; want 3, os dos dois combatentes e do guardião que perderam (p226)", got)
	}
	endsTheSceneOf(t, f.s, id)
	wantPartners(t, f, id, "no fim da cena")
}

func TestTheHugeObjectIsARiddenMaster(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 13, objectsSpell)
	mustCastWith(t, f, id, objectsSpell, `{"spell_variety":"enorme","spell_count_3":1}`)
	partners := elementalsOf(t, f, id)
	if len(partners) != 1 || partners[0].Tier != "mestre" || !partners[0].Rideable || partners[0].MountRefusal != "" {
		t.Fatalf("o objeto Enorme montaria saiu %+v; want um cavalo mestre em que o personagem monta (p179)", partners)
	}
	if sizes := partners[0].Types[0].Mount.Sizes; len(sizes) != 1 || sizes[0] != "enorme" {
		t.Errorf("a montaria tem o tamanho %v; want o do objeto, Enorme", sizes)
	}
}

func TestAnimatingObjectsRefusesBeforeCharging(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 13, objectsSpell)
	before, _ := loadedSheet(t, f, id)
	for _, c := range []struct{ name, signals, says string }{
		{"sem o tamanho", `{"spell_count":1}`, "escolha o tamanho"},
		{"sem dizer quantos", `{"spell_variety":"medios"}`, "quantos"},
		{"mais do que o tamanho deixa", `{"spell_variety":"medios","spell_count":3,"spell_count_2":2}`, "até 4"},
		{"nove pequenos", `{"spell_variety":"pequenos","spell_count":"9"}`, "até 8"},
		{"uma quantidade negativa", `{"spell_variety":"medios","spell_count":3,"spell_count_2":-1}`, "-1"},
		{"um campo que o tamanho não tem", `{"spell_variety":"medios","spell_count":1,"spell_count_4":1}`, "não tem"},
		{"mais permanentes que a metade do nível", `{"spell_variety":"pequenos","spell_count":7,"augment0":1}`, "metade do seu nível"},
	} {
		if refusal := castsWith(t, f, id, objectsSpell, c.signals); !strings.Contains(refusal, c.says) {
			t.Errorf("%s: a recusa saiu %q; want uma que diga %q", c.name, refusal, c.says)
		}
	}
	if after, partners := partnerCallSheet(t, f, id); len(partners) != 0 || after.ManaAvailable() != before.ManaAvailable() {
		t.Errorf("as recusas cobraram %d PM e deixaram %v", before.ManaAvailable()-after.ManaAvailable(), partners)
	}
}

// Os permanentes contam os que já estão na ficha, e ficam depois da cena.
func TestThePermanentObjectsStopAtHalfTheLevel(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 15, objectsSpell)
	mustCastWith(t, f, id, objectsSpell, `{"spell_variety":"medios","spell_count":4,"augment0":1}`)
	if refusal := castsWith(t, f, id, objectsSpell, `{"spell_variety":"medios","spell_count":4,"augment0":1}`); !strings.Contains(refusal, "metade do seu nível") {
		t.Errorf("no 15º nível, quatro objetos além de quatro saíram %q; want a recusa do máximo de sete (p179)", refusal)
	}
	mustCastWith(t, f, id, objectsSpell, `{"spell_variety":"medios","spell_count_2":3,"augment0":1}`)
	endsTheDayOf(t, f.s, id)
	if _, partners := partnerCallSheet(t, f, id); len(partners) != 7 {
		t.Errorf("depois do dia ficaram %d objetos permanentes; want os 7", len(partners))
	}
}

// Cada objeto pode ser mandado ajudar outra criatura, e voltar (p179).
func TestAnObjectIsSentToHelpAnotherCreatureAndBack(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 13, objectsSpell)
	alone := ruleSheet(t, f, id).Defense.Total
	mustCastWith(t, f, id, objectsSpell, `{"spell_variety":"grandes","spell_count_2":1,"spell_count_3":1}`)
	dto, _ := loadedSheet(t, f, id)
	effect := dto.ActiveEffects[0].ID
	sends := func(position int, to string) string {
		return sheetPost(t, f, id, fmt.Sprintf("/efeitos/parceiro/%d/%d/ajuda/%s", effect, position, to), "")
	}
	if screen := sheetTabOpen(t, f, id, "conditionals"); !strings.Contains(screen, fmt.Sprintf("/efeitos/parceiro/%d/1/ajuda/aliado", effect)) {
		t.Error("a aba Efeitos não oferece mandar o objeto ajudar um aliado")
	}
	if refusal := sends(1, "aliado"); refusal != "" {
		t.Fatalf("mandar o objeto ajudar um aliado foi recusado: %q", refusal)
	}
	if got := ruleSheet(t, f, id).Defense.Total; got != alone {
		t.Errorf("com o guardião ajudando um aliado a Defesa é %d; want %d: o bônus é do outro", got, alone)
	}
	if screen := sheetTabOpen(t, f, id, "conditionals"); !strings.Contains(screen, "ajuda outra criatura") || !strings.Contains(screen, fmt.Sprintf("/%d/1/ajuda/voce", effect)) {
		t.Error("a aba Efeitos não diz que o objeto ajuda um aliado, com o gesto de volta")
	}
	if refusal := sends(1, "voce"); refusal != "" {
		t.Fatalf("mandar o objeto voltar foi recusado: %q", refusal)
	}
	if got := ruleSheet(t, f, id).Defense.Total; got != alone+3 {
		t.Errorf("de volta, a Defesa é %d; want %d, com o guardião veterano", got, alone+3)
	}
	// Quem monta o objeto desce quando ele vai ajudar outro.
	partners := elementalsOf(t, f, id)
	if refusal := sheetPost(t, f, id, "/poderes/monta/"+partners[1].Key(), ""); refusal != "" {
		t.Fatalf("montar o objeto foi recusado: %q", refusal)
	}
	if refusal := sends(2, "aliado"); refusal != "" {
		t.Fatalf("mandar a montaria foi recusado: %q", refusal)
	}
	if slices.ContainsFunc(elementalsOf(t, f, id), func(p engine.Partner) bool { return p.Mounted }) || storedRiding(t, f, id) != 0 {
		t.Error("a montaria ajuda um aliado, e o personagem ainda está montado nela")
	}
	for _, c := range []struct {
		position int
		to, says string
	}{{9, "aliado", "não está mais na ficha"}, {1, "vizinho", "vizinho"}} {
		if refusal := sends(c.position, c.to); !strings.Contains(refusal, c.says) {
			t.Errorf("mandar o parceiro %d ajudar %q saiu %q; want uma recusa que diga %q", c.position, c.to, refusal, c.says)
		}
	}
}

// Só a magia que deixa comandar o parceiro o manda ajudar outro: o Aliado Animal se passa pela regra da p260.
func TestOnlyTheCommandedPartnerIsSentToHelpAnother(t *testing.T) {
	f, id := casterKnowing(t, "Druida", 9, "aliado-animal")
	mustCastWith(t, f, id, "aliado-animal", `{"spell_partner":"guardiao"}`)
	dto, _ := loadedSheet(t, f, id)
	if refusal := sheetPost(t, f, id, fmt.Sprintf("/efeitos/parceiro/%d/1/ajuda/aliado", dto.ActiveEffects[0].ID), ""); !strings.Contains(refusal, "Aliado Animal") {
		t.Errorf("mandar o Aliado Animal ajudar outro saiu %q; want a recusa que o nomeia", refusal)
	}
	if screen := sheetTabOpen(t, f, id, "conditionals"); strings.Contains(screen, "/ajuda/") {
		t.Error("a aba Efeitos oferece mandar o Aliado Animal ajudar outro")
	}
}

func TestTheObjectsSheetAsksForTheSizeAndHowMany(t *testing.T) {
	f, id := casterKnowing(t, "Arcanista", 13, objectsSpell)
	screen := sheetTabOpen(t, f, id, "spells")
	for _, piece := range []string{
		"Até 8 Minúsculos ou Pequenos", "1 Enorme", "Minúsculo: assassino", "Pequeno: guardião", "Enorme: cavalo (montaria)",
		"data-bind:spell_count_4", "metade do seu nível",
	} {
		if !strings.Contains(screen, piece) {
			t.Errorf("a folha do Animar Objetos não tem %q", piece)
		}
	}
}

// storedRiding são as linhas de montado da ficha.
func storedRiding(t *testing.T, f sceneFixture, id int64) int {
	t.Helper()
	var rows int
	if err := f.s.pools.Reads.QueryRowContext(t.Context(), `SELECT count(*) FROM character_riding WHERE characterId = ?`, id).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	return rows
}
