package api

import (
	"strings"
	"testing"

	"t20engine/domain/live"
)

// O CATALISADOR VALE EM CADA ROLAGEM DA MAGIA (decisão do dono): a que rola depois de conjurada — o dado da vez, a ação
// da magia — leva o que se gastou ao conjurá-la; na marca na fila entra só o que melhora o dado. Ver GLOSSARY, **catalisador**.

// rolledDice são os dados da última magia na faixa, um por parcela: "2d12 corte".
func rolledDice(cast *live.SpellCastRoll) string {
	var written []string
	for _, part := range cast.Parts {
		written = append(written, part.Dice+" "+part.Kind)
	}
	return strings.Join(written, " + ")
}

// O Enxame de Pestes não rola nada ao ser conjurado, e a baga entra no dado de cada turno (p192).
func TestTheCatalystStaysInEveryTurnRoll(t *testing.T) {
	f := turnCasterAtTheTable(t, "Clérigo")
	berry := carryCatalyst(t, f, "baga-de-fogo", "Baga-de-fogo", 2, true)
	if refusal, _ := castWithCatalyst(t, f, "enxame-de-pestes", berry, ""); refusal != "" {
		t.Fatalf("conjurar o Enxame com a baga: %q", refusal)
	}
	if quantity, _ := itemQuantity(t, f.s, berry); quantity != 1 {
		t.Errorf("sobraram %d bagas; want 1", quantity)
	}
	for turn := 1; turn <= 2; turn++ {
		if refusal := rollTurn(t, f, "enxame-de-pestes", "", `{"spell_hand_1":10,"spell_hand_2":4}`); refusal != "" {
			t.Fatalf("o dado da vez %d: %q", turn, refusal)
		}
		if got := rolledDice(lastCast(t, f)); got != "2d12 corte + 1d6 fogo" {
			t.Errorf("a vez %d rolou %s; want o enxame e a baga", turn, got)
		}
	}
	if quantity, _ := itemQuantity(t, f.s, berry); quantity != 1 {
		t.Errorf("rolar na vez gastou baga: sobraram %d; want 1", quantity)
	}
	if !strings.Contains(lastCast(t, f).Catalyst, "Baga-de-fogo") {
		t.Error("a faixa do dado da vez não diz que a baga entrou")
	}
	if page := sheetTabOpen(t, f, f.charID, "conditionals"); !strings.Contains(page, "1d6 de fogo") {
		t.Error("o diálogo do dado da vez não oferece o 1d6 da baga")
	}

	if refusal, _ := castWith(t, f, "enxame-de-pestes", `{}`); refusal != "" {
		t.Fatalf("conjurar de novo, sem catalisador: %q", refusal)
	}
	if refusal := rollTurn(t, f, "enxame-de-pestes", "", `{}`); refusal != "" {
		t.Fatalf("o dado da vez: %q", refusal)
	}
	if got := rolledDice(lastCast(t, f)); got != "2d12 corte" {
		t.Errorf("a conjuração nova, sem baga, rolou %s; want só o enxame", got)
	}
}

// A CD que o catalisador subiu vale enquanto a magia dura, na faixa e na linha da aba Ações.
func TestTheCatalystDCStaysInTheLaterRolls(t *testing.T) {
	f := turnCasterAtTheTable(t, "Arcanista")
	if refusal, _ := castWith(t, f, "ferver-sangue", `{}`); refusal != "" {
		t.Fatalf("conjurar o Ferver Sangue: %q", refusal)
	}
	plain := lastCast(t, f).DC
	bones := carryCatalyst(t, f, "ossos-monstro", "Ossos de monstro", 1, true)
	if refusal, _ := castWithCatalyst(t, f, "ferver-sangue", bones, ""); refusal != "" {
		t.Fatalf("conjurar o Ferver Sangue com os Ossos: %q", refusal)
	}
	if refusal := rollTurn(t, f, "ferver-sangue", "", `{}`); refusal != "" {
		t.Fatalf("o dado da vez: %q", refusal)
	}
	if got := lastCast(t, f).DC; plain == 0 || got != plain+2 {
		t.Errorf("a CD na vez é %d; want %d", got, plain+2)
	}
}

// Os dardos da Lança não rolam ao conjurar, e cada um leva o catalisador (p196), com as chamas que ele deixa.
func TestEachDartCarriesTheCatalyst(t *testing.T) {
	f := turnCasterAtTheTable(t, "Arcanista")
	essence := carryCatalyst(t, f, "essencia-abissal", "Essência abissal", 1, true)
	if refusal, _ := castWithCatalyst(t, f, "lanca-ignea-de-aleph", essence, `,"augment1":1`); refusal != "" {
		t.Fatalf("criar os dardos com a essência: %q", refusal)
	}
	if _, err := f.s.pools.Writes.Exec(`DELETE FROM campaign_members WHERE campaignId = ? AND characterId != ?`, f.campaignID, f.charID); err != nil {
		t.Fatalf("deixar o conjurador como a única ficha do jogador na mesa: %v", err)
	}
	if surface := superficieDeAcoes(t, acoesDaMesa(t, f)); !strings.Contains(surface, "4d8 de fogo") {
		t.Error("a aba Ações não mostra o dardo com o dado da essência")
	}
	if refusal := spellAct(t, f, "lanca-ignea-de-aleph", "Dardo de lava", `{}`); refusal != "" {
		t.Fatalf("o dardo: %q", refusal)
	}
	cast := lastCast(t, f)
	if got := rolledDice(cast); got != "4d8 fogo + 4d6 perfuração" {
		t.Errorf("o dardo rolou %s", got)
	}
	if !strings.Contains(cast.Catalyst, "Essência abissal") {
		t.Errorf("a faixa do dardo diz o catalisador %q; want a essência", cast.Catalyst)
	}
	if cast.Lingering == nil || cast.Lingering.Parts[0].Dice != "2d8" {
		t.Errorf("as chamas do dardo: %+v; want 2d8", cast.Lingering)
	}
}

// O corte de PM é da conjuração: a faixa da vez não o repete.
func TestTheCostCatalystEndsWithTheCast(t *testing.T) {
	f := turnCasterAtTheTable(t, "Clérigo")
	chalk := carryCatalyst(t, f, "po-giz", "Pó de giz", 1, true)
	if refusal, _ := castWithCatalyst(t, f, "enxame-de-pestes", chalk, ""); refusal != "" {
		t.Fatalf("conjurar o Enxame com o giz: %q", refusal)
	}
	if refusal := rollTurn(t, f, "enxame-de-pestes", "", `{}`); refusal != "" {
		t.Fatalf("o dado da vez: %q", refusal)
	}
	if got := lastCast(t, f).Catalyst; got != "" {
		t.Errorf("a faixa da vez diz %q; want nada, o PM já foi pago", got)
	}
}

// O que a magia deixa no alvo leva só o catalisador que MELHORA o dado (decisão do dono): o dado a mais do Dente fica no
// golpe da Flecha Ácida, e o muco rola os 2d6 dele (p193). As chamas do dardo, acima, sobem com a Essência.
func TestTheAddedDieStaysOutOfTheMarkInTheQueue(t *testing.T) {
	f := turnCasterAtTheTable(t, "Arcanista")
	tooth := carryCatalyst(t, f, "dente-dragao", "Dente-de-dragão", 1, true)
	if refusal, _ := castWithCatalyst(t, f, "flecha-acida", tooth, ""); refusal != "" {
		t.Fatalf("a Flecha com o dente: %q", refusal)
	}
	cast := lastCast(t, f)
	if got := rolledDice(cast); got != "5d6 ácido" {
		t.Errorf("o golpe rolou %s; want 5d6 de ácido", got)
	}
	if mark := cast.Lingering; mark == nil || mark.Parts[0].Dice != "2d6" {
		t.Errorf("o muco: %+v; want os 2d6 da magia", mark)
	}
}

// A folha da magia diz que o catalisador vale além da conjuração, só na magia que rola depois.
func TestTheSpellSheetSaysTheCatalystLasts(t *testing.T) {
	f := turnCasterAtTheTable(t, "Clérigo")
	carryCatalyst(t, f, "baga-de-fogo", "Baga-de-fogo", 1, true)
	learn := func(spellID string) {
		t.Helper()
		if refusal, _ := castWith(t, f, spellID, `{}`); refusal != "" {
			t.Fatalf("conjurar %s: %q", spellID, refusal)
		}
	}
	const lasts = "Conjurar gasta 1 Baga-de-fogo, que vale em todas as rolagens da magia."
	learn("coluna-de-chamas")
	page := sheetTabOpen(t, f, f.charID, "spells")
	if strings.Contains(page, lasts) || !strings.Contains(page, "Conjurar gasta 1 Baga-de-fogo.") {
		t.Error("a Coluna de Chamas rola uma vez só, e a folha dela não diz isso")
	}
	learn("enxame-de-pestes")
	page = sheetTabOpen(t, f, f.charID, "spells")
	if !strings.Contains(page, lasts) {
		t.Error("a folha do Enxame não diz que a baga vale em todas as rolagens")
	}
}
