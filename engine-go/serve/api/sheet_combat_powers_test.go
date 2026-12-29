package api

import (
	"fmt"
	"strings"
	"testing"
)

// OS PODERES NO COMBATE: as ações à vista e os passivos recolhidos, no fim da aba. O nome abre a folha do poder, e é nela que
// está o Usar: a linha não gasta PM (decisão do dono).
func TestTheCombatTabListsThePowersAndOpensTheirSheet(t *testing.T) {
	f := newSceneFixture(t)
	paladin := seedCharacterAtLevel(t, f.s, f.player, "Rosa", "Paladino", 5, 0, 0)
	// A busca que sobrou da aba Poderes não pode tirar a folha de quem o Combate lista.
	page := sheetTabWith(t, f, paladin, "combat", `{"power_search":"zzz"}`)
	section := entre(t, page, `aria-label="Combate"`, "</section>")

	for _, power := range []string{
		"Cura pelas Mãos", "Golpe Divino",
	} {
		row := powerRowOfTheTab(t, section, power)
		dialog := firstAttr(row, "commandfor")
		if dialog == "" || !strings.Contains(page, `id="`+dialog+`"`) {
			t.Errorf("a linha %s abre %q, que a aba não desenha", power, dialog)
		}
	}
	if strings.Contains(section, "/poderes/usa/") {
		t.Error("a lista do Combate gasta PM: o Usar é da folha do poder")
	}
	if use := fmt.Sprintf("/personagens/%d/poderes/usa/", paladin); !strings.Contains(page, use) || !strings.Contains(page, "?tab=combat") {
		t.Error("nenhuma folha da aba Combate tem o Usar, ou ele não volta para ela")
	}
	if passives := section[strings.Index(section, "<details"):]; !strings.Contains(passives, "Poderes passivos") || !strings.Contains(passives, "Golpe Divino") {
		t.Errorf("o Golpe Divino não está entre os passivos recolhidos:\n%s", recorte(passives))
	}
}

// powerRowOfTheTab é a linha de um poder: do botão que o abre ao fim dele.
func powerRowOfTheTab(t *testing.T, section, name string) string {
	t.Helper()
	title := strings.Index(section, `<span class="ds-row-title">`+name+`</span>`)
	if title < 0 {
		t.Fatalf("a aba Combate não lista %s:\n%s", name, recorte(section))
	}
	return section[strings.LastIndex(section[:title], "<button"):title]
}

func firstAttr(tag, name string) string {
	_, rest, _ := strings.Cut(tag, name+`="`)
	value, _, _ := strings.Cut(rest, `"`)
	return value
}
