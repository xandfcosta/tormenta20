package transcript

type GMTableBook struct {
	Ruin             []RuinRoll         `json:"ruina"`
	ChaseEvents      []ChaseEvent       `json:"chaseEvents"`
	RewardPunishment []RewardRoll       `json:"rewardCastigo"`
	RewardLabels     OrderedMap[string] `json:"rewardLabels"`
	PunishmentLabels OrderedMap[string] `json:"castigoLabels"`
	ChaosDeck        []ChaosCard        `json:"chaosDeck"`
}

type RuinRoll struct {
	RollMin int    `json:"rollMin"`
	RollMax int    `json:"rollMax"`
	Outcome string `json:"outcome"`
	Label   string `json:"label"`
}

// Covers diz se a linha da Ruína (d6) casa a rolagem, por FAIXA. É o `engine.RollRange`, que o Improviso usa para
// achar a linha.
func (l RuinRoll) Covers(r int) bool { return r >= l.RollMin && r <= l.RollMax }

type ChaseEvent struct {
	RollMin int     `json:"rollMin"`
	RollMax int     `json:"rollMax"`
	Kind    string  `json:"kind"`
	Test    *string `json:"test"`
	DC      *int    `json:"cd"`
	Example string  `json:"example"`
}

// Covers diz se o evento da Tabela 6-5 (d20, p274) casa a rolagem, por faixa.
func (e ChaseEvent) Covers(r int) bool { return r >= e.RollMin && r <= e.RollMax }

type RewardRoll struct {
	Roll       int    `json:"roll"`
	Reward     string `json:"reward"`
	Punishment string `json:"castigo"`
}

// Covers diz se a linha casa a rolagem. É a única das tabelas do Improviso que casa por valor EXATO, e não por
// faixa: a tabela de recompensa/castigo tem uma linha por face do d6.
func (l RewardRoll) Covers(r int) bool { return l.Roll == r }

type ChaosCard struct {
	RollMin int    `json:"rollMin"`
	RollMax int    `json:"rollMax"`
	Card    string `json:"card"`
	Effect  string `json:"effect"`
}

// Covers diz se a carta casa a rolagem de 1d%. É o `engine.RollRange`, que o Improviso usa para achar a linha.
func (c ChaosCard) Covers(r int) bool { return r >= c.RollMin && r <= c.RollMax }
