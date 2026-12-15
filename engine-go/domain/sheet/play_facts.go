package sheet

import (
	"t20engine/domain/engine"
	"t20engine/infra/db"
)

// OS FATOS DO QUE A FICHA LIGA E CONTA: os interruptores (os condicionais: o situacional, a declaração, o ritual),
// os usos de poder com limite, e as posturas. A postura leva o interruptor dela, porque um não existe sem o outro.

// SwitchTurnedOn é um interruptor ligado na ficha.
type SwitchTurnedOn struct {
	Switch string `json:"switch"`
}

func (SwitchTurnedOn) FactKind() string { return "switch-turned-on" }

func (f SwitchTurnedOn) rowChanges(id int64) []db.RowChange {
	return []db.RowChange{switchRow(id, f.Switch)}
}

// SwitchTurnedOff é um interruptor que alguém desligou: o jogador, a conjuração que gasta o ritual.
type SwitchTurnedOff struct {
	Switch string `json:"switch"`
}

func (SwitchTurnedOff) FactKind() string { return "switch-turned-off" }

func (f SwitchTurnedOff) rowChanges(id int64) []db.RowChange {
	return []db.RowChange{switchGone(id, f.Switch)}
}

// SwitchesExpired são os interruptores cuja duração acabou — o fim da vez, a própria vez de volta, a cena —, com
// as durações que acabaram.
type SwitchesExpired struct {
	Ends     []string `json:"ends"`
	Switches []string `json:"switches"`
}

func (SwitchesExpired) FactKind() string { return "switches-expired" }

func (f SwitchesExpired) rowChanges(id int64) []db.RowChange {
	changes := make([]db.RowChange, 0, len(f.Switches))
	for _, key := range f.Switches {
		changes = append(changes, switchGone(id, key))
	}
	return changes
}

func switchRow(id int64, key string) db.RowChange {
	return db.PutRow("character_conditionals", map[string]any{"characterId": id, "conditionalId": key},
		"characterId", "conditionalId")
}

func switchGone(id int64, key string) db.RowChange {
	return db.DeleteRow("character_conditionals", map[string]any{"characterId": id, "conditionalId": key})
}

// PowerUsed é um uso de poder com limite, com a conta como ficou: quantas vezes ele foi usado nesta duração.
type PowerUsed struct {
	PowerID string `json:"powerId"`
	Scope   string `json:"scope"`
	Used    int64  `json:"used"`
}

func (PowerUsed) FactKind() string { return "power-used" }

func (f PowerUsed) rowChanges(id int64) []db.RowChange {
	return []db.RowChange{db.PutRow("character_power_uses",
		map[string]any{"characterId": id, "powerId": f.PowerID, "scope": f.Scope, "used": f.Used},
		"characterId", "powerId", "scope")}
}

// PowerUsesReset são as contas de uso que a duração zerou: o "1/cena" no fim da cena, o "1/dia" no descanso.
type PowerUsesReset struct {
	Scope    string   `json:"scope"`
	PowerIDs []string `json:"powerIds"`
}

func (PowerUsesReset) FactKind() string { return "power-uses-reset" }

func (f PowerUsesReset) rowChanges(id int64) []db.RowChange {
	changes := make([]db.RowChange, 0, len(f.PowerIDs))
	for _, powerID := range f.PowerIDs {
		changes = append(changes, db.DeleteRow("character_power_uses",
			map[string]any{"characterId": id, "powerId": powerID, "scope": f.Scope}))
	}
	return changes
}

// StanceEntered é a postura em pé, com os degraus escolhidos e o PM pago para entrar — o que sair não devolve —,
// e o interruptor dela ligado.
type StanceEntered struct {
	Flag   string `json:"flag"`
	Steps  int64  `json:"steps"`
	PmPaid int64  `json:"pmPaid"`
}

func (StanceEntered) FactKind() string { return "stance-entered" }

func (f StanceEntered) rowChanges(id int64) []db.RowChange {
	return []db.RowChange{
		db.PutRow("character_stances",
			map[string]any{"characterId": id, "flag": f.Flag, "steps": f.Steps, "pmPaid": f.PmPaid}, "characterId", "flag"),
		switchRow(id, engine.FlagGroupID(f.Flag)),
	}
}

// StanceLeft é a postura que o personagem encerrou, com o interruptor dela.
type StanceLeft struct {
	Flag string `json:"flag"`
}

func (StanceLeft) FactKind() string { return "stance-left" }

func (f StanceLeft) rowChanges(id int64) []db.RowChange { return stancesGone(id, []string{f.Flag}) }

// StancesDropped são as posturas que o fim da cena ou o descanso derrubou, com os interruptores delas.
type StancesDropped struct {
	Flags []string `json:"flags"`
}

func (StancesDropped) FactKind() string { return "stances-dropped" }

func (f StancesDropped) rowChanges(id int64) []db.RowChange { return stancesGone(id, f.Flags) }

func stancesGone(id int64, flags []string) []db.RowChange {
	var changes []db.RowChange
	for _, flag := range flags {
		changes = append(changes,
			db.DeleteRow("character_stances", map[string]any{"characterId": id, "flag": flag}),
			switchGone(id, engine.FlagGroupID(flag)))
	}
	return changes
}
