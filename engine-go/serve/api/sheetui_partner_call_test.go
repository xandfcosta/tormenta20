package api

import (
	"context"
	"strings"
	"testing"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// O GESTO USAR CHAMA O PARCEIRO QUE VEM E VAI (decisão do dono): ele cobra o custo e grava o efeito com a duração
// do livro, e o parceiro existe enquanto o efeito vive.

const feudalAuthorityCall = "class.cavaleiro.autoridade-feudal"

// loadedSheet é a ficha montada como a tela a monta, e o personagem que o motor lê dela.
func loadedSheet(t *testing.T, f sceneFixture, id int64) (sheet.CharacterDTO, engine.Character) {
	t.Helper()
	ctx := context.Background()
	row, err := f.s.sceneCore().Queries().GetCharacter(ctx, id)
	if err != nil {
		t.Fatalf("ler a linha da ficha %d: %v", id, err)
	}
	dto, err := sheet.Load(ctx, f.s.sceneCore().Queries(), f.s.catalogs, row)
	if err != nil {
		t.Fatalf("montar a ficha %d: %v", id, err)
	}
	ec, err := sheet.EngineCharacterFrom(dto)
	if err != nil {
		t.Fatalf("converter a ficha %d: %v", id, err)
	}
	return dto, ec
}

// partnerCallSheet é a ficha montada, com os parceiros que o motor dá a ela; o que ainda não foi chamado leva
// "(ausente)".
func partnerCallSheet(t *testing.T, f sceneFixture, id int64) (sheet.CharacterDTO, []string) {
	t.Helper()
	dto, ec := loadedSheet(t, f, id)
	partners, _ := dto.Ruleset.PartnersOf(ec)
	labels := make([]string, len(partners))
	for i, p := range partners {
		labels[i] = p.Source + ": " + p.Label()
		if p.Absent {
			labels[i] += " (ausente)"
		}
	}
	return dto, labels
}

// A Autoridade Feudal (p54) gasta 2 PM e conclama o povo: o parceiro iniciante do tipo escolhido acompanha até o
// fim da aventura, e o fim da cena não o leva.
func TestFeudalAuthorityCallsThePartnerUntilTheEndOfTheAdventure(t *testing.T) {
	f, id := classCharacterWithMpSpent(t, "Cavaleiro", 6, 0)
	seedPowerChoices(t, f.s, id, `["`+feudalAuthorityCall+`"]`, `{"`+feudalAuthorityCall+`":["fortao"]}`)
	before, partners := partnerCallSheet(t, f, id)
	if want := "Autoridade Feudal: fortão iniciante (ausente)"; len(partners) != 1 || partners[0] != want {
		t.Fatalf("antes de conclamar o povo o cavaleiro tem %v; want %q: o parceiro só soma depois do gesto", partners, want)
	}
	if !strings.Contains(powerScreen(t, f, id), "não está presente: chame com o Usar") {
		t.Error("a folha do poder não diz que o povo ausente se chama com o Usar")
	}
	if refusal := powerCommand(t, f, id, "usa/"+feudalAuthorityCall, ""); refusal != "" {
		t.Fatalf("conclamar o povo foi recusado: %q", refusal)
	}
	after, partners := partnerCallSheet(t, f, id)
	if want := "Autoridade Feudal: fortão iniciante"; len(partners) != 1 || partners[0] != want {
		t.Errorf("depois do Usar a ficha tem %v; o livro dá %q", partners, want)
	}
	if spent := before.ManaAvailable() - after.ManaAvailable(); spent != 2 {
		t.Errorf("conclamar o povo custou %d PM, e o livro diz 2 (p54)", spent)
	}
	if status, err := f.s.tableRules().EndScene(context.Background(), AuthUser{ID: f.player}, id); err != nil {
		t.Fatalf("expirar a cena: %d %v", status, err)
	}
	if _, partners := partnerCallSheet(t, f, id); len(partners) != 1 {
		t.Errorf("o fim da cena levou o povo (%v); ele acompanha até o fim da aventura (p54)", partners)
	}
}

// Sem o tipo escolhido o Usar recusa, e não cobra: cobrar os 2 PM sem chamar ninguém seria o gesto mentindo.
func TestThePartnerCallWithoutATypeIsRefusedBeforeCharging(t *testing.T) {
	f, id := classCharacterWithMpSpent(t, "Cavaleiro", 6, 0)
	seedPowerChoices(t, f.s, id, `["`+feudalAuthorityCall+`"]`, `{}`)
	before, _ := partnerCallSheet(t, f, id)
	refusal := powerCommand(t, f, id, "usa/"+feudalAuthorityCall, "")
	if !strings.Contains(refusal, "tipo do parceiro") {
		t.Errorf("conclamar o povo sem tipo escolhido respondeu %q; want a recusa que pede o tipo", refusal)
	}
	if after, _ := partnerCallSheet(t, f, id); after.ManaAvailable() != before.ManaAvailable() {
		t.Errorf("a recusa cobrou %d PM", before.ManaAvailable()-after.ManaAvailable())
	}
}

// A ficha que já tinha o poder antes de ele chamar parceiro não tem o tipo: o Escolher a cobra como pendência, num
// passo do poder, e o passo some quando o tipo é escolhido.
func TestTheMissingPartnerTypeIsPendingInChoose(t *testing.T) {
	f, id := classCharacterWithMpSpent(t, "Cavaleiro", 6, 0)
	seedPowerChoices(t, f.s, id, `["`+feudalAuthorityCall+`"]`, `{}`)
	const title = "Autoridade Feudal · tipo de parceiro"
	if step := choiceStepTitled(t, powerScreen(t, f, id), title); step.Tag != "falta 1" {
		t.Errorf("o passo do tipo da Autoridade Feudal diz %q; falta escolher o tipo", step.Tag)
	}
	if refusal := powerCommand(t, f, id, "escolha/"+feudalAuthorityCall+"/fortao", ""); refusal != "" {
		t.Fatalf("escolher o fortão foi recusado: %q", refusal)
	}
	for _, step := range choiceStepsOnScreen(t, powerScreen(t, f, id)) {
		if step.Title == title {
			t.Errorf("o passo do tipo continua depois de escolher o fortão: %+v", step)
		}
	}
}
