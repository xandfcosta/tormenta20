package sheet

import (
	"t20engine/domain/engine"
	"t20engine/infra/db"
)

// OS FATOS DO QUE A FICHA LIGA E CONTA: os situacionais (o que o jogador liga, a declaração de usar, o ritual),
// os usos de poder com limite, e as posturas. A postura leva o situacional dela, porque um não existe sem o outro.

// ConditionalTurnedOn é um situacional ligado na ficha.
type ConditionalTurnedOn struct {
	Conditional string `json:"conditional"`
}

func (ConditionalTurnedOn) FactKind() string { return "conditional-turned-on" }

func (f ConditionalTurnedOn) rowChanges(id int64) []db.RowChange {
	return []db.RowChange{conditionalRow(id, f.Conditional)}
}

// ConditionalTurnedOff é um situacional que alguém desligou: o jogador, a conjuração que gasta o ritual.
type ConditionalTurnedOff struct {
	Conditional string `json:"conditional"`
}

func (ConditionalTurnedOff) FactKind() string { return "conditional-turned-off" }

func (f ConditionalTurnedOff) rowChanges(id int64) []db.RowChange {
	return []db.RowChange{conditionalGone(id, f.Conditional)}
}

// ConditionalsExpired são os situacionais cuja duração acabou — o fim da vez, a própria vez de volta, a cena —, com
// as durações que acabaram.
type ConditionalsExpired struct {
	Ends         []string `json:"ends"`
	Conditionals []string `json:"conditionals"`
}

func (ConditionalsExpired) FactKind() string { return "conditionals-expired" }

func (f ConditionalsExpired) rowChanges(id int64) []db.RowChange {
	changes := make([]db.RowChange, 0, len(f.Conditionals))
	for _, key := range f.Conditionals {
		changes = append(changes, conditionalGone(id, key))
	}
	return changes
}

func conditionalRow(id int64, key string) db.RowChange {
	return db.PutRow("character_conditionals", map[string]any{"characterId": id, "conditionalId": key},
		"characterId", "conditionalId")
}

func conditionalGone(id int64, key string) db.RowChange {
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
// e o situacional dela ligado.
type StanceEntered struct {
	PowerID string `json:"powerId"`
	Steps   int64  `json:"steps"`
	PmPaid  int64  `json:"pmPaid"`
}

func (StanceEntered) FactKind() string { return "stance-entered" }

func (f StanceEntered) rowChanges(id int64) []db.RowChange {
	return []db.RowChange{
		db.PutRow("character_stances",
			map[string]any{"characterId": id, "powerId": f.PowerID, "steps": f.Steps, "pmPaid": f.PmPaid},
			"characterId", "powerId"),
		conditionalRow(id, engine.FlagGroupID(f.PowerID)),
	}
}

// StanceLeft é a postura que o personagem encerrou, com o situacional dela.
type StanceLeft struct {
	PowerID string `json:"powerId"`
}

func (StanceLeft) FactKind() string { return "stance-left" }

func (f StanceLeft) rowChanges(id int64) []db.RowChange { return stancesGone(id, []string{f.PowerID}) }

// StancesDropped são as posturas que o fim da cena ou o descanso derrubou, com os situacionais delas.
type StancesDropped struct {
	PowerIDs []string `json:"powerIds"`
}

func (StancesDropped) FactKind() string { return "stances-dropped" }

func (f StancesDropped) rowChanges(id int64) []db.RowChange { return stancesGone(id, f.PowerIDs) }

func stancesGone(id int64, powerIDs []string) []db.RowChange {
	var changes []db.RowChange
	for _, powerID := range powerIDs {
		changes = append(changes,
			db.DeleteRow("character_stances", map[string]any{"characterId": id, "powerId": powerID}),
			conditionalGone(id, engine.FlagGroupID(powerID)))
	}
	return changes
}
