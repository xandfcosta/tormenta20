package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// A PRÉVIA DO DADO DA MAGIA (ver GLOSSARY, **dado da magia**): a cada toque num aprimoramento a folha pergunta ao
// servidor o que ela vai rolar, e a resposta sai da mesma conta que rola.

// previewsCast pede a prévia da conjuração com os sinais do diálogo, e devolve o remendo cru.
func previewsCast(t *testing.T, f sceneFixture, spellID, signals string) string {
	t.Helper()
	if !inTheGrimoire(t, f, spellID) {
		learnSpell(t, f, spellID)
	}
	target := fmt.Sprintf("/personagens/%d/magias/previa/%s?tab=spells", f.charID, spellID)
	return f.posts(t, f.player, target, signals)
}

func previewSays(t *testing.T, answer string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(answer, want) {
			t.Errorf("a prévia não diz %s: %s", want, answer)
		}
	}
}

func TestThePreviewFollowsThePowersOfTheCaster(t *testing.T) {
	t.Run("a Magia Sagrada troca o tipo do dano (p58)", func(t *testing.T) {
		f := turnCasterAtTheTable(t, "Clérigo")
		seedPowerChoices(t, f.s, f.charID, `["class.clerigo.magia-sagrada-profana"]`, "{}")
		godOf := func(god string) {
			t.Helper()
			if _, err := f.s.pools.Writes.Exec(`UPDATE characters SET god = ? WHERE id = ?`, god, f.charID); err != nil {
				t.Fatalf("pôr o deus %s: %v", god, err)
			}
			restartStartedTimelineOf(t, f.s, f.charID)
		}
		godOf("khalmyr")
		previewSays(t, previewsCast(t, f, "coluna-de-chamas", `{"augment_holy":1}`),
			`"spell_roll_1":"6d6 de luz"`, `"spell_roll_2":"6d6 de luz"`)
		godOf("nimb")
		previewSays(t, previewsCast(t, f, "coluna-de-chamas", `{"augment_holy":1}`),
			`"spell_roll_1":""`, "pede a escolha: luz ou trevas")
		previewSays(t, previewsCast(t, f, "coluna-de-chamas", `{"augment_holy":1,"augment_holy_energy":"trevas"}`),
			`"spell_roll_1":"6d6 de trevas"`)
	})

	t.Run("o Espírito dos Solstícios dá o máximo, sem campo da mão (p62)", func(t *testing.T) {
		f := turnCasterAtTheTable(t, "Druida")
		seedPowerChoices(t, f.s, f.charID,
			`["class.druida.aspecto-do-inverno","class.druida.aspecto-do-verao","class.druida.espirito-dos-solsticios"]`, "{}")
		previewSays(t, previewsCast(t, f, "curar-ferimentos", `{"augment_solstice":1,"spell_hand_1":15}`),
			`"spell_roll_1":"18 de `, "o máximo de 2d8+2", `"spell_roll_max":true`, `"spell_hand_1":""`)
	})

	t.Run("o Arcano de Batalha soma o atributo-chave (p38)", func(t *testing.T) {
		f := turnCasterAtTheTable(t, "Arcanista")
		seedPowerChoices(t, f.s, f.charID, `["class.arcanista.arcano-de-batalha"]`, "{}")
		if _, err := f.s.pools.Writes.Exec(`UPDATE characters SET intelligence = 4 WHERE id = ?`, f.charID); err != nil {
			t.Fatalf("dar Inteligência ao Arcanista: %v", err)
		}
		restartStartedTimelineOf(t, f.s, f.charID)
		want := fmt.Sprintf("+%d · Arcano de Batalha", keyAttributeOf(t, f, "Arcanista"))
		previewSays(t, previewsCast(t, f, "bola-de-fogo", `{"augment0":1}`), `"spell_roll_1":"8d6 de fogo"`, want)
		// SEM TOCAR EM NADA a folha já nasce com a parcela: o poder vale sempre.
		if fire := entre(t, spellScreen(t, f, f.charID), `id="spell-bola-de-fogo"`, "</dialog>"); !strings.Contains(fire, want) {
			t.Errorf("a folha da Bola de Fogo não diz %q ao abrir", want)
		}
	})
}

// O dado que a conjuração não rola apaga o total da mão que ficou no campo escondido: o servidor recusaria a conjuração
// por uma parcela que a folha não mostra. Os dardos da Lança Ígnea valem em vez do efeito normal (p196).
func TestThePreviewClearsTheHandOfTheRowsItHides(t *testing.T) {
	f := turnCasterAtTheTable(t, "Arcanista")
	answer := previewsCast(t, f, "lanca-ignea-de-aleph", `{"augment1":1,"spell_hand_1":12}`)
	previewSays(t, answer, "4 × Dardo de lava", `"spell_roll_1":""`, `"spell_hand_1":""`)
	if kept := previewsCast(t, f, "bola-de-fogo", `{"augment0":1,"spell_hand_1":20}`); strings.Contains(kept, `"spell_hand_1"`) {
		t.Errorf("a prévia apagou o total da parcela que continua à vista: %s", kept)
	}
}

// A prévia não conjura: não gasta PM nem catalisador, e só responde a quem alcança a ficha.
func TestThePreviewSpendsNothing(t *testing.T) {
	f := umaMesaAoVivo(t)
	berry := carryCatalyst(t, f, "baga-de-fogo", "Baga-de-fogo", 1, true)
	before := mpOf(t, f.s, f.charID)
	previewSays(t, previewsCast(t, f, "bola-de-fogo", fmt.Sprintf(`{"spell_catalyst":"%d"}`, berry)),
		`"spell_roll_1":"6d6 de fogo"`, `"spell_roll_2":"1d6 de fogo a mais"`)
	if spent := before - mpOf(t, f.s, f.charID); spent != 0 {
		t.Errorf("a prévia gastou %d PM", spent)
	}
	target := fmt.Sprintf("/personagens/%d/magias/previa/bola-de-fogo?tab=spells", f.charID)
	if refused := f.requests(t, seedUser(t, f.s, "estranho@t.com"), http.MethodPost, target, `{}`); refused.Code != http.StatusForbidden {
		t.Errorf("quem não alcança a ficha recebeu %d", refused.Code)
	}
}
