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
			Modifiers:      modifiersFromBook(p.Modifiers),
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
		if b := p.Boost; b != nil {
			power.Boost = &ClassPowerBoost{
				Degrees: BoostDegrees{
					BasePM:          b.Degrees.BasePM,
					StepPM:          b.Degrees.StepPM,
					FirstStepLevel:  b.Degrees.FirstStepLevel,
					StepEveryLevels: b.Degrees.StepEveryLevels,
				},
				Modifiers: modifiersFromBook(b.Modifiers),
				MeleeOnly: b.MeleeOnly,
				Split:     b.Split,
			}
		}
		if a := p.BoostAddOn; a != nil {
			power.BoostAddOn = &ClassPowerBoostAddOn{Boost: a.Boost, PM: a.PM, Modifiers: modifiersFromBook(a.Modifiers)}
		}
		power.ExtraStrike = copyOf(p.ExtraStrike)
		power.FavoredWeaponDie = copyOf(p.FavoredWeaponDie)
		power.FollowUp = copyOf(p.FollowUp)
		power.UnarmedDamageVariant = copyOf(p.UnarmedDamageVariant)
		if c := p.Choice; c != nil {
			power.Choice = &ClassPowerChoice{}
			for _, o := range c.Options {
				power.Choice.Options = append(power.Choice.Options, struct {
					ID   string `json:"id"`
					Name string `json:"name"`
				}{ID: o.ID, Name: o.Name})
			}
		}
		out[i] = power
	}
	return out
}

// copyOf copia o valor apontado, para o motor nunca escrever no livro compilado; nil continua nil. Serve aos
// tipos do livro que o motor usa como estão e que não carregam lista.
func copyOf[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
