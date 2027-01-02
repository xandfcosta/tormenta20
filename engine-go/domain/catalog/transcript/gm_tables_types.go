package transcript

type GMTableBook struct {
	Ruin             []RuinRoll         `json:"ruina"`
	ChaseEvents      []ChaseEvent       `json:"chaseEvents"`
	RewardPunishment []RewardRoll       `json:"rewardCastigo"`
	RewardLabels     OrderedMap[string] `json:"rewardLabels"`
	PunishmentLabels OrderedMap[string] `json:"castigoLabels"`
	ChaosDeck        []ChaosCard        `json:"chaosDeck"`
	SearchChallenges []SearchChallenge  `json:"searchChallenges"`
	SearchOutcomes   []SearchOutcome    `json:"searchOutcomes"`
	Doors            []DoorRow          `json:"doors"`
	NPCTiers         []NPCTier          `json:"npcTiers"`
	// TravelSpeeds são os deslocamentos, em metros, que a Tabela 6-4 (p270) imprime. Os quilômetros dela são conta
	// (`engine.TravelPaceAt`), e o auditor confere as duas colunas impressas contra a conta.
	TravelSpeeds []float64 `json:"travelSpeeds"`
}

// SearchChallenge é uma linha da Tabela 6-6 (2d12, p279): a terceira perícia da busca e o exemplo do que se enfrenta.
type SearchChallenge struct {
	Roll    int    `json:"roll"`
	Skill   string `json:"skill"`
	Example string `json:"example"`
}

// Covers diz se a linha casa a soma do 2d12, por valor exato.
func (c SearchChallenge) Covers(r int) bool { return c.Roll == r }

// SearchOutcome é uma linha da metade dos sucessos da Tabela 6-7 (p279): quantas recompensas ou castigos a busca rende.
type SearchOutcome struct {
	Successes   int `json:"successes"`
	Rewards     int `json:"rewards"`
	Punishments int `json:"punishments"`
}

// DoorRow é uma linha da Tabela 6-3 (p265). A CD é a do teste de Força para abrir a porta no tranco.
type DoorRow struct {
	Name            string `json:"name"`
	DamageReduction int    `json:"damageReduction"`
	HitPoints       int    `json:"hitPoints"`
	BreakDC         int    `json:"breakDc"`
}

// NPCTier é uma linha da Tabela 6-1 (p259): o bônus de um NPC nas perícias em que ele é bom e nas outras.
type NPCTier struct {
	Name        string `json:"name"`
	Examples    string `json:"examples"`
	StrongSkill int    `json:"strongSkill"`
	WeakSkill   int    `json:"weakSkill"`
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
