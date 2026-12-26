package book

import (
	"t20engine/domain/catalog/transcript"
	"t20engine/domain/engine"
)

// activationsFromTranscript é o registro de ativações como o livro o escreve, direto em Go, sem a herança que o
// `Activations` aplica depois. Os modificadores e os alvos passam pela conversão do motor.
func activationsFromTranscript() []Activation {
	out := make([]Activation, len(transcript.Activations))
	for i, a := range transcript.Activations {
		activation := Activation{
			ID:             a.ID,
			Name:           a.Name,
			Kind:           a.Kind,
			Action:         a.Action,
			PmCost:         a.PMCost,
			Uses:           engine.CopyOf(a.Uses),
			GivesMovement:  a.GivesMovement,
			HPCost:         engine.CopyOf(a.HPCost),
			IncomePerLevel: a.IncomePerLevel,
			Flag:           a.Flag,
			StanceGroup:    a.StanceGroup,
			RequiresFlag:   a.RequiresFlag,
			SkillSpend:     engine.CopyOf(a.SkillSpend),
			Recovers:       engine.CopyOf(a.Recovers),
			AllyTarget:     a.AllyTarget,
			BookPage:       a.BookPage,
		}
		if s := a.Scaling; s != nil {
			activation.Scaling = &ActivationScale{
				BasePm:          s.BasePM,
				StepPm:          s.StepPM,
				StepLabel:       s.StepLabel,
				FirstStepLevel:  s.FirstStepLevel,
				StepEveryLevels: s.StepEveryLevels,
				StepDice:        cloneOrNil(s.StepDice),
				CapAttribute:    s.CapAttribute,
				CapPm:           s.CapPm,
			}
		}
		if g := a.Grant; g != nil {
			activation.Grant = &PowerGrant{
				Kind:          g.Kind,
				Scope:         g.Scope,
				Attribute:     g.Attribute,
				AttributeOnly: g.AttributeOnly,
				Modifiers:     engine.ModifiersFromBook(g.Modifiers),
				WordedEffects: cloneOrNil(g.WordedEffects),
			}
		}
		if c := a.Cumulative; c != nil {
			cumulative := &CumulativeBonus{On: c.On, Amount: c.Amount, CapPer: c.CapPer}
			if c.Targets != nil {
				cumulative.Targets = make([]engine.ModifierTarget, len(c.Targets))
			}
			for j, t := range c.Targets {
				cumulative.Targets[j] = engine.ModifierTargetFromBook(t)
			}
			activation.Cumulative = cumulative
		}
		if r := a.Rider; r != nil {
			activation.Rider = &ActivationRider{
				On:        r.On,
				Modifiers: engine.ModifiersFromBook(r.Modifiers),
				PerStep:   r.PerStep,
				Doubles:   r.Doubles,
				StepLabel: r.StepLabel,
				Note:      r.Note,
			}
		}
		out[i] = activation
	}
	return out
}
