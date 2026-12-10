package engine

import "t20engine/domain/catalog/transcript"

// classPowersFromBook são os poderes de classe do livro na forma do motor: o que somam na ficha, o parceiro
// que dão, os gastos de PM no golpe e o que eles mudam, e as opções de escolha. A entrada que só APONTA
// outro verbete chega como o livro a escreve; quem segue o ponteiro é o `resolveClassPowerPointers`.
func classPowersFromBook() []ClassPower {
	out := make([]ClassPower, len(transcript.ClassPowers))
	for i, p := range transcript.ClassPowers {
		power := ClassPower{
			ID:             p.ID,
			Uid:            p.UID,
			PowerUid:       p.PowerUID,
			ClassName:      p.ClassName,
			Name:           p.Name,
			Partner:        partnerGrantFromBook(p.Partner),
			MinLevel:       p.MinLevel,
			Modifiers:      ModifiersFromBook(p.Modifiers),
			BookPage:       p.BookPage,
			ProficientWith: proficiencyReachesFromBook(p.ProficientWith),
		}
		// O nível 0 é o poder que não vem num nível da classe: o JSON o omite, e o motor o lê como ausente.
		if p.GrantedAtLevel != 0 {
			level := p.GrantedAtLevel
			power.GrantedAtLevel = &level
		}
		if g := p.GrantedByChoice; g != nil {
			power.GrantedByChoice = &GrantedByChoice{Field: g.Field, Value: g.Value}
		}
		power.Boost = ClassPowerBoostFromBook(p.Boost)
		if a := p.BoostAddOn; a != nil {
			power.BoostAddOn = &ClassPowerBoostAddOn{Boost: a.Boost, PM: a.PM, Modifiers: ModifiersFromBook(a.Modifiers)}
		}
		power.ExtraStrike = CopyOf(p.ExtraStrike)
		power.FavoredWeaponDie = CopyOf(p.FavoredWeaponDie)
		power.FollowUp = CopyOf(p.FollowUp)
		power.UnarmedDamageVariant = CopyOf(p.UnarmedDamageVariant)
		if c := p.Choice; c != nil {
			power.Choice = &ClassPowerChoice{}
			for _, o := range c.Options {
				power.Choice.Options = append(power.Choice.Options, ClassPowerChoiceOption{ID: o.ID, Name: o.Name})
			}
		}
		out[i] = power
	}
	return out
}

// ClassPowerBoostFromBook converte o gasto de PM no golpe de um poder de classe na forma do motor: os degraus e
// os modificadores, pela porta das unidades; nil continua nil. O book o chama também, para os dois lerem o mesmo
// gasto.
//
// Exemplo: `ClassPowerBoostFromBook(power.Boost)` dá o que o golpe ganha a cada degrau pago.
func ClassPowerBoostFromBook(b *transcript.ClassPowerBoost) *ClassPowerBoost {
	if b == nil {
		return nil
	}
	return &ClassPowerBoost{
		Degrees: BoostDegrees{
			BasePM:          b.Degrees.BasePM,
			StepPM:          b.Degrees.StepPM,
			FirstStepLevel:  b.Degrees.FirstStepLevel,
			StepEveryLevels: b.Degrees.StepEveryLevels,
		},
		Modifiers: ModifiersFromBook(b.Modifiers),
		MeleeOnly: b.MeleeOnly,
		Split:     b.Split,
	}
}
