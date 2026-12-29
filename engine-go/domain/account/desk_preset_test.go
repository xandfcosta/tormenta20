package account

import (
	"strings"
	"testing"
)

func oneModuleDesk() DeskLayout {
	return DeskLayout{Modules: []DeskModule{{ID: "queue", W: 8, H: 14}}, Docks: map[string][]string{"left": {"queue", "notes"}}}
}

func TestThePresetSaysWhatItRefuses(t *testing.T) {
	huge, twice := oneModuleDesk(), oneModuleDesk()
	huge.Modules[0].W = 9000
	twice.Modules = append(twice.Modules, twice.Modules[0])
	for name, c := range map[string]struct {
		called string
		layout DeskLayout
		says   string
	}{
		"sem nome":                  {"   ", oneModuleDesk(), "nome"},
		"nome longo":                {strings.Repeat("a", 31), oneModuleDesk(), "30"},
		"nome de um que já vem":     {"combate", oneModuleDesk(), "Combate"},
		"mesa vazia":                {"Emboscada", DeskLayout{}, "vazia"},
		"módulo de tamanho absurdo": {"Emboscada", huge, "queue"},
		"o mesmo módulo duas vezes": {"Emboscada", twice, "queue"},
		"borda que a mesa não tem":  {"Emboscada", DeskLayout{Modules: oneModuleDesk().Modules, Docks: map[string][]string{"meio": {"notes"}}}, "meio"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := CheckDeskPreset(c.called, c.layout)
			if err == nil || !strings.Contains(err.Error(), c.says) {
				t.Errorf("a recusa foi %v; esperado que diga %q", err, c.says)
			}
		})
	}
	if called, err := CheckDeskPreset("  Emboscada ", oneModuleDesk()); err != nil || called != "Emboscada" {
		t.Errorf("o preset bom saiu %q, %v", called, err)
	}
	for _, preset := range BuiltinDeskPresets {
		if _, err := CheckDeskPreset("Cópia de "+preset.Name, preset.Layout); err != nil {
			t.Errorf("o preset %s, que vem com o app, não passaria pela regra dele: %v", preset.Name, err)
		}
	}
}
