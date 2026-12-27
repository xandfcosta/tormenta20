package api

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"t20engine/domain/live"
)

// O CATALISADOR SE GASTA AO CONJURAR (p160): quem conjura o escolhe na folha da magia, ele está na mão, melhora esta
// conjuração e sai da mochila com o PM. Ver GLOSSARY, **catalisador**.

// carryCatalyst põe o catalisador na mochila, na mão ou guardado, e devolve o id da linha.
func carryCatalyst(t *testing.T, f sceneFixture, catalogID, name string, quantity int64, wielded bool) int64 {
	t.Helper()
	id := seedConsumable(t, f.s, f.charID, catalogID, name, quantity)
	if wielded {
		if _, err := f.s.pools.Writes.ExecContext(context.Background(),
			`UPDATE character_items SET equipped = 'wielded' WHERE id = ?`, id); err != nil {
			t.Fatalf("empunhar %s: %v", name, err)
		}
		restartStartedTimelineOf(t, f.s, f.charID)
	}
	return id
}

func castWithCatalyst(t *testing.T, f sceneFixture, spellID string, itemID int64, more string) (string, int64) {
	t.Helper()
	return castWith(t, f, spellID, fmt.Sprintf(`{"spell_catalyst":"%d"%s}`, itemID, more))
}

func lastCast(t *testing.T, f sceneFixture) *live.SpellCastRoll {
	t.Helper()
	cast := stateOf(t, f.s.sessions, f.sessionID).LastSpellCast
	if cast == nil {
		t.Fatal("a conjuração não chegou à mesa")
	}
	return cast
}

// A baga soma a parcela dela à Bola de Fogo, a mesa a rola na mão como as outras, e uma das duas sai da mochila.
func TestTheCatalystInHandImprovesTheCastAndIsSpent(t *testing.T) {
	f := umaMesaAoVivo(t)
	berry := carryCatalyst(t, f, "baga-de-fogo", "Baga-de-fogo", 2, true)
	if refusal, spent := castWithCatalyst(t, f, "bola-de-fogo", berry, `,"spell_hand_1":20,"spell_hand_2":4`); refusal != "" || spent != 3 {
		t.Fatalf("conjurar com a baga: recusa %q, %d PM; want 3 PM", refusal, spent)
	}
	cast := lastCast(t, f)
	if len(cast.Parts) != 2 || cast.Parts[1].Dice != "1d6" || cast.Parts[1].Kind != "fogo" || cast.Parts[1].Total != 4 {
		t.Errorf("a faixa rolou %+v; want os 6d6 e mais 1d6 de fogo da baga", cast.Parts)
	}
	if quantity, alive := itemQuantity(t, f.s, berry); !alive || quantity != 1 {
		t.Errorf("sobraram %d bagas (na mochila: %v); want 1", quantity, alive)
	}
	if page := f.requests(t, f.gm, http.MethodGet, f.tableUrl(), "").Body.String(); !strings.Contains(page, "Baga-de-fogo") {
		t.Error("a faixa do mestre não diz que a baga entrou na magia")
	}
	if refusal, _ := castWithCatalyst(t, f, "bola-de-fogo", berry, ""); refusal != "" {
		t.Fatalf("a segunda baga foi recusada: %q", refusal)
	}
	if _, alive := itemQuantity(t, f.s, berry); alive {
		t.Error("a última baga continua na mochila depois de gasta")
	}
}

// O corte chega ao PM cobrado e o +2 à CD da faixa: uma conjuração sem o catalisador e outra com ele, da mesma ficha.
func TestTheCatalystReachesThePriceAndTheDC(t *testing.T) {
	f := umaMesaAoVivo(t)
	crystal := carryCatalyst(t, f, "po-cristal", "Pó de cristal", 1, true)
	raised := `,"augment0":1`
	_, plain := castWith(t, f, "sono", `{"augment0":1}`)
	if refusal, spent := castWithCatalyst(t, f, "sono", crystal, raised); refusal != "" || spent != plain-1 {
		t.Errorf("o Sono com o Pó de cristal: recusa %q, %d PM; want %d", refusal, spent, plain-1)
	}
	bones := carryCatalyst(t, f, "ossos-monstro", "Ossos de monstro", 1, true)
	if refusal, _ := castWith(t, f, "toque-vampirico", `{}`); refusal != "" {
		t.Fatalf("conjurar o Toque Vampírico: %q", refusal)
	}
	before := lastCast(t, f).DC
	if refusal, _ := castWithCatalyst(t, f, "toque-vampirico", bones, ""); refusal != "" {
		t.Fatalf("com os Ossos: %q", refusal)
	}
	if got := lastCast(t, f).DC; got != before+2 {
		t.Errorf("a CD com os Ossos de monstro é %d; want %d", got, before+2)
	}
}

// A Barragem Elemental rola quatro danos, e a baga é o quinto: o total dela na mão também chega (p160).
func TestTheFifthHandTotalIsTheCatalysts(t *testing.T) {
	f := umaMesaAoVivo(t)
	seedClasse(t, f.s, f.charID, "Arcanista", 12) // do 8º ao 20º: a magia é do 5º círculo
	berry := carryCatalyst(t, f, "baga-de-fogo", "Baga-de-fogo", 1, true)
	refusal, _ := castWithCatalyst(t, f, "barragem-elemental-de-vectorius", berry,
		`,"spell_hand_1":20,"spell_hand_2":20,"spell_hand_3":20,"spell_hand_4":20,"spell_hand_5":5`)
	if refusal != "" {
		t.Fatalf("a Barragem com cinco totais: %q", refusal)
	}
	if parts := lastCast(t, f).Parts; len(parts) != 5 || parts[4].Total != 5 || !parts[4].ByHand {
		t.Errorf("a faixa: %+v; want a quinta parcela com o 5 da mesa", parts)
	}
}

// A recusa sai de graça: nem PM, nem catalisador.
func TestTheRefusedCatalystCostsNothing(t *testing.T) {
	for _, c := range []struct {
		why, catalogID, name, spell string
		wielded                     bool
		says                        string
	}{
		{"guardado na mochila", "baga-de-fogo", "Baga-de-fogo", "bola-de-fogo", false, "empunhe"},
		{"de outra escola", "po-giz", "Pó de giz", "bola-de-fogo", true, "não melhora"},
		{"de dano, na magia que não fere", "baga-de-fogo", "Baga-de-fogo", "sono", true, "não melhora"},
		{"de custo, na magia que já sai pelo mínimo de 1 PM", "po-cristal", "Pó de cristal", "sono", true, "não baixa o custo"},
		{"um item que não é catalisador", "balsamo-restaurador", "Bálsamo restaurador", "bola-de-fogo", true, "não é um catalisador"},
	} {
		t.Run(c.why, func(t *testing.T) {
			f := newSceneFixture(t)
			id := carryCatalyst(t, f, c.catalogID, c.name, 1, c.wielded)
			refusal, spent := castWithCatalyst(t, f, c.spell, id, "")
			if !strings.Contains(refusal, c.says) || spent != 0 {
				t.Errorf("recusa %q, gastando %d PM; want dizer %q de graça", refusal, spent, c.says)
			}
			if quantity, alive := itemQuantity(t, f.s, id); !alive || quantity != 1 {
				t.Errorf("a recusa gastou o item: sobraram %d (na mochila: %v)", quantity, alive)
			}
		})
	}
}

// A folha oferece só o que serve para a magia, e o guardado aparece trancado, dizendo por quê.
func TestTheSpellSheetOffersTheCatalystsThatServe(t *testing.T) {
	f := newSceneFixture(t)
	learn(t, f, f.charID, "bola-de-fogo")
	learn(t, f, f.charID, "sono")
	berry := carryCatalyst(t, f, "baga-de-fogo", "Baga-de-fogo", 2, true)
	carryCatalyst(t, f, "essencia-abissal", "Essência abissal", 1, false)
	crystal := carryCatalyst(t, f, "po-cristal", "Pó de cristal", 1, true)
	page := spellScreen(t, f, f.charID)
	fire := entre(t, page, `id="catalyst-bola-de-fogo"`, "</select>")
	for _, want := range []string{fmt.Sprintf(`value="%d"`, berry), "Baga-de-fogo ×2", "Essência abissal", "guardado"} {
		if !strings.Contains(fire, want) {
			t.Errorf("o campo da Bola de Fogo não diz %q:\n%s", want, recorte(fire))
		}
	}
	if strings.Contains(fire, "Pó de cristal") {
		t.Error("o Pó de cristal só serve a encantamento, e a Bola de Fogo é evocação")
	}
	if strings.Count(fire, "disabled") != 1 {
		t.Errorf("want só a essência guardada trancada:\n%s", recorte(fire))
	}
	if sleep := entre(t, page, `id="catalyst-sono"`, "</select>"); !strings.Contains(sleep, fmt.Sprintf(`value="%d"`, crystal)) || strings.Contains(sleep, "Baga") {
		t.Errorf("o campo do Sono devia oferecer só o Pó de cristal:\n%s", recorte(sleep))
	}
}

// O Usar da Mochila gastava o catalisador sem efeito: ele se gasta ao conjurar.
func TestTheBagDoesNotUseACatalyst(t *testing.T) {
	f := newSceneFixture(t)
	id := carryCatalyst(t, f, "baga-de-fogo", "Baga-de-fogo", 1, false)
	if _, err := consumeItem(t, f.s, f.charID, id, nil, nil); err == nil || !strings.Contains(err.Error(), "ao conjurar") {
		t.Errorf("usar a baga pela Mochila: %v; want a recusa que manda conjurar", err)
	}
	if _, alive := itemQuantity(t, f.s, id); !alive {
		t.Error("a baga recusada saiu da mochila")
	}
	carryCatalyst(t, f, "po-giz", "Pó de giz", 2, true)
	page := sheetTabOpen(t, f, f.charID, "bag")
	if !strings.Contains(page, "Mão principal · ×2") {
		t.Error("a mochila não diz que são duas doses de giz na mão")
	}
	if strings.Contains(page, `aria-label="Usar Baga-de-fogo"`) {
		t.Error("a Mochila ainda oferece Usar a baga")
	}
	if !strings.Contains(page, "ao conjurar") {
		t.Error("a folha da baga não diz que ela se gasta ao conjurar")
	}
}
