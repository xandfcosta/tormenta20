package engine

// TrainingSource é o nome do treinamento como fonte de uma soma.
const TrainingSource = "Treinamento"

// Training é o treinamento da ficha (p277): entre aventuras, o personagem recebe antes benefícios do próximo nível.
// Subir o nível o encerra, porque o nível passa a dar tudo. Nulo é a ficha sem treino.
type Training struct {
	// ClassName é a classe do próximo nível, a mesma em todos os treinos.
	ClassName string `json:"className"`
	// HitPoints, ManaPoints e Expertises são o PV, o PM e o +1 em todas as perícias do próximo nível, já recebidos.
	HitPoints  bool `json:"hitPoints,omitempty"`
	ManaPoints bool `json:"manaPoints,omitempty"`
	Expertises bool `json:"expertises,omitempty"`
	// Ability é a habilidade de classe do próximo nível, pelo id: a que o nível dá, ou o poder escolhido na vaga dele.
	Ability string `json:"ability,omitempty"`
	// ToChoose são os benefícios que vieram do nível anterior e ainda não se escolheram, na mesa em que o treino não acaba ao
	// subir: a habilidade é outra a cada nível, e o nível ímpar não dá o +1 em perícias.
	ToChoose int64 `json:"toChoose,omitempty"`
	// Grows é a habilidade de base que Ability faz crescer, quando ela é um degrau com verbete próprio (o Ataque Especial +8).
	// Quem o preenche é a montagem da ficha: não se guarda, porque sai do livro.
	Grows string `json:"-"`
}

// ClassLevelOf é o nível na classe com que a ficha tem o poder `power`: o treinado, e o que ele faz crescer, valem como no
// próximo nível, e todo outro, no nível que a classe tem.
//
//	(&Training{Ability: "class.guerreiro.ataque-extra"}).ClassLevelOf("class.guerreiro.ataque-extra", 5) // 6
func (t *Training) ClassLevelOf(power string, classLevel int) int {
	if t != nil && power != "" && (t.Ability == power || t.Grows == power) {
		return classLevel + 1
	}
	return classLevel
}

// NextLevelVitals são o PV e o PM que o próximo nível dá, se ele for de `className`, com a conta aberta.
//
//	pv, pm := world.NextLevelVitals(ctx, "Guerreiro") // pv.Total 8: 5 da classe e 3 de Constituição
func (r *Ruleset) NextLevelVitals(ctx VitalContext, className string) (pv, pm VitalLevelLine) {
	next := levelsReachedIn(ctx)
	next.climb(className)
	return vitalLinesAt(className, next, ctx.AttrTotals, r.vitalGrants(ctx))
}

// trainedVitals são o PV e o PM que o treinamento já deu. Eles entram como os dos itens, que não são de nível nenhum.
func (r *Ruleset) trainedVitals(ctx VitalContext) []vitalGrant {
	training := ctx.Training
	if training == nil || !training.HitPoints && !training.ManaPoints {
		return nil
	}
	grant := func(target string, amount int) vitalGrant {
		return vitalGrant{Source: TrainingSource, Modifier: Modifier{
			Target: ModifierTarget{K: target}, Amount: amount, BonusType: "untyped",
			Note: "do próximo nível de " + training.ClassName,
		}}
	}
	pv, pm := r.NextLevelVitals(ctx, training.ClassName)
	out := []vitalGrant{}
	if training.HitPoints {
		out = append(out, grant("maxPv", pv.Total))
	}
	if training.ManaPoints {
		out = append(out, grant("maxPm", pm.Total))
	}
	return out
}

// trainingActiveItem é o +1 em todas as perícias do próximo nível, que é par.
func trainingActiveItem(ch Character) *ActiveItem {
	if ch.Training == nil || !ch.Training.Expertises {
		return nil
	}
	return &ActiveItem{Source: TrainingSource, Equipped: &vestedWear, Modifiers: []Modifier{
		{Target: ModifierTarget{K: "expertiseAll"}, Amount: 1, BonusType: "untyped"},
	}}
}
