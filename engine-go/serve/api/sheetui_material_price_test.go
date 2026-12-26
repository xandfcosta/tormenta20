package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"testing"
)

// A folha do item escreve o preço do material PARA ELE (Tabela 3-9, p167): na armadura pesada o adamante sai por
// T$ 18000, e não pelos T$ 3000 da arma.
func TestTheImprovementDialogWritesTheMaterialPriceOfTheItem(t *testing.T) {
	f, id := fighterFixture(t)
	for _, c := range []struct{ item, name, want string }{
		{"espada-longa", "Espada longa", "Adamante · T$ 3000<"},
		{"armadura-completa", "Armadura completa", "Adamante · T$ 18000<"},
		{"escudo-pesado", "Escudo pesado", "Adamante · T$ 6000<"},
	} {
		dialog := improvementDialog(t, f, id, itemSemeia(t, f, id, c.item, c.name, ""))
		if !strings.Contains(dialog, c.want) {
			t.Errorf("a folha de %s não escreve %q", c.name, c.want)
		}
	}
}

// O cajado se faz de mitral (p166), pelo preço de esotérico, e a folha diz o que o mitral faz nele.
func TestTheStaffIsMadeOfMitralAndTheSheetSaysWhatItDoes(t *testing.T) {
	f, id := fighterFixture(t)
	staff := itemSemeia(t, f, id, "cajado-arcano", "Cajado arcano", "")
	if dialog := improvementDialog(t, f, id, staff); !strings.Contains(dialog, "Mitral · T$ 3000<") {
		t.Error("a folha do cajado não oferece o mitral por T$ 3000")
	}
	if refusal := improvements(t, f, id, staff, `{"item_improvements":[],"item_material":"material-mitral"}`); refusal != "" {
		t.Fatalf("o cajado de mitral foi recusado: %q", refusal)
	}
	if page := bagPage(t, f, f.player, id); !strings.Contains(page, "ao lançar magia, +2 PM para +2 na CD dela") {
		t.Error("a folha do cajado de mitral não diz o que ele faz")
	}
}

// O total das melhorias é da Tabela 3-7 pelo número delas (p164), o material conta como uma e soma o preço dele (p166). Nem a
// linha de cada melhoria repete um preço que só vale para a primeira.
func TestTheImprovementDialogWritesTheTotalPrice(t *testing.T) {
	f, id := fighterFixture(t)
	sword := itemSemeia(t, f, id, "espada-longa", "Espada longa", "")
	for _, c := range []struct{ body, want string }{
		{`{"item_improvements":["melhoria-certeira"]}`, "Preço a mais no item: T$ 300<"},
		{`{"item_improvements":["melhoria-certeira","melhoria-cruel"]}`, "Preço a mais no item: T$ 3000<"},
		{`{"item_improvements":["melhoria-certeira","melhoria-cruel"],"item_material":"material-adamante"}`, "Preço a mais no item: T$ 12000<"},
	} {
		if refusal := improvements(t, f, id, sword, c.body); refusal != "" {
			t.Fatalf("aplicar %s foi recusado: %q", c.body, refusal)
		}
		dialog := improvementDialog(t, f, id, sword)
		if !strings.Contains(dialog, c.want) {
			t.Errorf("com %s, a folha não escreve %q", c.body, c.want)
		}
		if strings.Contains(dialog, ">T$ 300<") {
			t.Error("a linha da melhoria ainda escreve T$ 300, que é o preço só da primeira")
		}
	}
}

// O efeito escrito é o do tipo do item: a armadura leve de adamante dá RD 2, e não o passo de dano nem a RD da pesada (p166).
func TestTheAppliedMaterialSaysOnlyWhatItDoesOnThisItem(t *testing.T) {
	f, id := fighterFixture(t)
	leather := itemSemeia(t, f, id, "armadura-couro", "Armadura de couro", "")
	sword := itemSemeia(t, f, id, "espada-longa", "Espada longa", "")
	for item, body := range map[int64]string{leather: "material-adamante", sword: "material-aco-rubi"} {
		if refusal := improvements(t, f, id, item, `{"item_improvements":[],"item_material":"`+body+`"}`); refusal != "" {
			t.Fatalf("aplicar %s foi recusado: %q", body, refusal)
		}
	}
	page := bagPage(t, f, f.player, id)
	for _, wrong := range []string{"+1 passo de dano, RD 5", "RD 5, RD 2", "50% de ignorar"} {
		if strings.Contains(page, wrong) {
			t.Errorf("a folha escreve %q, que é de outro tipo de item", wrong)
		}
	}
	for _, want := range []string{">RD 2<", "fora da conta da ficha (p166)"} {
		if !strings.Contains(page, want) {
			t.Errorf("a folha não escreve %q", want)
		}
	}
}

// A espada não se faz mais de madeira tollon (p167), e a que já era continua: dá para melhorar, e dá para tirar. Tirada, não volta.
func TestTheSwordAlreadyMadeOfTollonIsNotStuck(t *testing.T) {
	f, id := fighterFixture(t)
	sword := itemSemeia(t, f, id, "espada-longa", "Espada longa", "")
	tollon := `"item_material":"material-madeira-tollon"`
	if refusal := improvements(t, f, id, sword, `{"item_improvements":[],`+tollon+`}`); refusal == "" {
		t.Fatal("a espada comum virou de madeira tollon")
	}
	old, err := f.s.fixtureWrites().CreateItem(context.Background(), sqlcgen.CreateItemParams{
		Characterid: id, Catalogid: sql.NullString{String: "espada-longa", Valid: true}, Name: "Espada antiga", Quantity: 1, Slots: 1,
		Improvements: "[]", Material: sql.NullString{String: "material-madeira-tollon", Valid: true}, Createdat: dbvalue.NowISO(),
	})
	if err != nil {
		t.Fatalf("semear a espada de madeira tollon: %v", err)
	}
	restartStartedTimelineOf(t, f.s, id)
	if refusal := improvements(t, f, id, old.ID, `{"item_improvements":["melhoria-certeira"],`+tollon+`}`); refusal != "" {
		t.Errorf("melhorar a espada que já era de madeira tollon foi recusado: %q", refusal)
	}
	if refusal := improvements(t, f, id, old.ID, `{"item_improvements":["melhoria-certeira"],"item_material":""}`); refusal != "" {
		t.Errorf("tirar o material foi recusado: %q", refusal)
	}
	if refusal := improvements(t, f, id, old.ID, `{"item_improvements":["melhoria-certeira"],`+tollon+`}`); refusal == "" {
		t.Error("a madeira tollon tirada voltou para a espada")
	}
}

// A frase do encanto segue a mesma regra: o Invulnerável dá RD 5 na armadura e RD 2 no escudo (p339).
func TestTheAppliedEnchantSaysOnlyWhatItDoesOnThisItem(t *testing.T) {
	f, id := fighterFixture(t)
	for _, c := range []struct{ item, name, want string }{
		{"armadura-couro", "Armadura de couro", ">RD 5<"},
		{"escudo-leve", "Escudo leve", ">RD 2<"},
	} {
		if err := enchantAsMaster(t, f, itemSemeia(t, f, id, c.item, c.name, ""), []string{"encanto-invulneravel"}, nil); err != nil {
			t.Fatalf("encantar %s: %v", c.name, err)
		}
		if page := bagPage(t, f, f.player, id); !strings.Contains(page, c.want) {
			t.Errorf("a folha de %s não escreve %q", c.name, c.want)
		}
	}
}

// A conta do diálogo sem gravar: a de quatro vagas trava, e a melhoria continua fora do item. A ficha de outro não responde.
func TestTheImprovementTallyAnswersWithoutSaving(t *testing.T) {
	f, id := fighterFixture(t)
	sword := itemSemeia(t, f, id, "espada-longa", "Espada longa", "")
	target := fmt.Sprintf("/personagens/%d/itens/%d/melhorias/conta?tab=bag", id, sword)
	for _, c := range []struct{ body, slots, price, full string }{
		{`{"item_improvements":["melhoria-certeira"],"item_material":""}`, `"1 de 4 melhorias`, `T$ 300"`, `"improvement_full":false`},
		{`{"item_improvements":["melhoria-certeira","melhoria-cruel","melhoria-atroz"],"item_material":"material-adamante"}`,
			`"4 de 4 melhorias`, `T$ 21000"`, `"improvement_full":true`},
	} {
		answer := f.requests(t, f.player, http.MethodPost, target, c.body).Body.String()
		for _, want := range []string{c.slots, c.price, c.full} {
			if !strings.Contains(answer, want) {
				t.Errorf("com %s, a conta não diz %s: %s", c.body, want, answer)
			}
		}
	}
	if saved := itemImprovements(t, f, sword); saved != "[]" {
		t.Errorf("a conta gravou %s no item", saved)
	}
	if refused := f.requests(t, seedUser(t, f.s, "estranho@t.com"), http.MethodPost, target, `{}`); refused.Code != http.StatusForbidden {
		t.Errorf("quem não alcança a ficha recebeu %d", refused.Code)
	}
}
