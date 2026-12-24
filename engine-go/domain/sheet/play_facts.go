package sheet

import (
	"slices"
	"strings"
	"t20engine/domain/engine"
)

// OS FATOS DO QUE A FICHA LIGA E CONTA: os situacionais (o que o jogador liga, a declaração de usar, o ritual),
// os usos de poder com limite, e as posturas. A postura leva o situacional dela, porque um não existe sem o outro.

// ConditionalTurnedOn é um situacional ligado na ficha.
type ConditionalTurnedOn struct {
	Conditional string `json:"conditional"`
}

func (ConditionalTurnedOn) FactKind() string { return "conditional-turned-on" }

func (f ConditionalTurnedOn) applyTo(s *CharacterState) error {
	s.Conditionals = with(s.Conditionals, f.Conditional, strings.Compare)
	return nil
}

// ConditionalTurnedOff é um situacional que alguém desligou: o jogador, a conjuração que gasta o ritual.
type ConditionalTurnedOff struct {
	Conditional string `json:"conditional"`
}

func (ConditionalTurnedOff) FactKind() string { return "conditional-turned-off" }

func (f ConditionalTurnedOff) applyTo(s *CharacterState) error {
	s.turnOff(f.Conditional)
	return nil
}

// ConditionalsExpired são os situacionais cuja duração acabou — o fim da vez, a própria vez de volta, a cena —, com
// as durações que acabaram.
type ConditionalsExpired struct {
	Ends         []string `json:"ends"`
	Conditionals []string `json:"conditionals"`
}

func (ConditionalsExpired) FactKind() string { return "conditionals-expired" }

func (f ConditionalsExpired) applyTo(s *CharacterState) error {
	s.turnOff(f.Conditionals...)
	return nil
}

// PowerUsed é um uso de poder com limite, com a conta como ficou: quantas vezes ele foi usado nesta duração.
type PowerUsed struct {
	PowerID string `json:"powerId"`
	Scope   string `json:"scope"`
	Used    int64  `json:"used"`
}

func (PowerUsed) FactKind() string { return "power-used" }

func (f PowerUsed) applyTo(s *CharacterState) error {
	s.PowerUses = with(s.PowerUses, PowerUseDTO{PowerID: f.PowerID, Scope: f.Scope, Used: f.Used}, powerUseOrder)
	return nil
}

// PowerUsesReset são as contas de uso que a duração zerou: o "1/cena" no fim da cena, o "1/dia" no descanso.
type PowerUsesReset struct {
	Scope    string   `json:"scope"`
	PowerIDs []string `json:"powerIds"`
}

func (PowerUsesReset) FactKind() string { return "power-uses-reset" }

func (f PowerUsesReset) applyTo(s *CharacterState) error {
	s.PowerUses = without(s.PowerUses, func(u PowerUseDTO) bool {
		return u.Scope == f.Scope && slices.Contains(f.PowerIDs, u.PowerID)
	})
	return nil
}

// StanceEntered é a postura em pé, com os degraus escolhidos e o PM pago para entrar — o que sair não devolve —,
// e o situacional dela ligado.
type StanceEntered struct {
	PowerID string `json:"powerId"`
	Steps   int64  `json:"steps"`
	PmPaid  int64  `json:"pmPaid"`
}

func (StanceEntered) FactKind() string { return "stance-entered" }

func (f StanceEntered) applyTo(s *CharacterState) error {
	s.Stances = with(s.Stances, StanceDTO{PowerID: f.PowerID, Steps: f.Steps, PmPaid: f.PmPaid}, stanceOrder)
	s.Conditionals = with(s.Conditionals, engine.FlagGroupID(f.PowerID), strings.Compare)
	return nil
}

// StanceLeft é a postura que o personagem encerrou, com o situacional dela.
type StanceLeft struct {
	PowerID string `json:"powerId"`
}

func (StanceLeft) FactKind() string { return "stance-left" }

func (f StanceLeft) applyTo(s *CharacterState) error {
	s.leaveStances(f.PowerID)
	return nil
}

// StancesDropped são as posturas que o fim da cena ou o descanso derrubou, com os situacionais delas.
type StancesDropped struct {
	PowerIDs []string `json:"powerIds"`
}

func (StancesDropped) FactKind() string { return "stances-dropped" }

func (f StancesDropped) applyTo(s *CharacterState) error {
	s.leaveStances(f.PowerIDs...)
	return nil
}

// turnOff desliga os situacionais `keys`.
func (s *CharacterState) turnOff(keys ...string) {
	s.Conditionals = without(s.Conditionals, func(on string) bool { return slices.Contains(keys, on) })
}

// leaveStances tira as posturas, com o situacional de cada uma.
func (s *CharacterState) leaveStances(powerIDs ...string) {
	s.Stances = without(s.Stances, func(stance StanceDTO) bool { return slices.Contains(powerIDs, stance.PowerID) })
	for _, powerID := range powerIDs {
		s.turnOff(engine.FlagGroupID(powerID))
	}
}
