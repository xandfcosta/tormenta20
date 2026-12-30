package table

import (
	"slices"

	"t20engine/domain/account"
)

// OS PRESETS QUE VÊM COM O APP, um para cada momento da sessão. Cada um diz só o que põe na mesa e quem muda de borda:
// o resto fica onde o módulo nasce (`gmModule.Dock`), e por isso módulo novo não passa por aqui.
type builtinPreset struct {
	name   string
	onDesk []account.DeskModule
	// toBottomBar são os módulos que o preset leva para a barra de baixo, na ordem dos ícones.
	toBottomBar []string
}

var builtinPresetPlans = []builtinPreset{
	{name: "Combate", onDesk: []account.DeskModule{{ID: queueModule, X: 0, W: 8, H: 16}, {ID: boardModule, X: 8, W: 17, H: 16}, {ID: inboxModule, X: 25, W: 9, H: 16}}},
	{name: "Exploração", onDesk: []account.DeskModule{{ID: boardModule, X: 0, W: 16, H: 16}, {ID: groupModule, X: 16, W: 9, H: 16}, {ID: hazardsModule, X: 25, W: 9, H: 16}},
		toBottomBar: []string{queueModule}},
	{name: "Interpretação", onDesk: []account.DeskModule{{ID: notesModule, X: 0, W: 14, H: 16}, {ID: groupModule, X: 14, W: 9, H: 16}, {ID: castModule, X: 23, W: 9, H: 16}},
		toBottomBar: []string{queueModule, bestiaryModule}},
	{name: "Preparo", onDesk: []account.DeskModule{{ID: bestiaryModule, X: 0, W: 9, H: 16}, {ID: hazardsModule, X: 9, W: 9, H: 16}, {ID: notesModule, X: 18, W: 9, H: 16}, {ID: castModule, X: 27, W: 9, H: 16}},
		toBottomBar: []string{queueModule}},
}

func builtinPresets() []account.DeskPreset {
	modules := gmModules(View{})
	presets := make([]account.DeskPreset, 0, len(builtinPresetPlans))
	for _, plan := range builtinPresetPlans {
		docks := map[string][]string{}
		for _, module := range modules {
			if !slices.Contains(plan.toBottomBar, module.ID) {
				docks[module.Dock.ID] = append(docks[module.Dock.ID], module.ID)
			}
		}
		docks[dockBottom.ID] = append(docks[dockBottom.ID], plan.toBottomBar...)
		presets = append(presets, account.DeskPreset{Name: plan.name, Layout: account.DeskLayout{Modules: plan.onDesk, Docks: docks}})
	}
	return presets
}

// builtinPresetNames são os nomes que a conta não pode usar num preset dela.
func builtinPresetNames() []string {
	names := make([]string, 0, len(builtinPresetPlans))
	for _, plan := range builtinPresetPlans {
		names = append(names, plan.name)
	}
	return names
}
