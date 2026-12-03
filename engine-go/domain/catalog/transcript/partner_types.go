package transcript

// PartnerTypes são os tipos de parceiro da p260-261, com o bônus de cada patamar.
var PartnerTypes = []PartnerType{
	{
		ID:       "ajudante",
		Name:     "Ajudante",
		BookPage: 260,
		Tiers: []PartnerTier{
			{Tier: "iniciante", Unmodeled: "+2 em duas perícias que o parceiro define, fora Luta e Pontaria"},
			{Tier: "veterano", Unmodeled: "+2 em três perícias"},
			{Tier: "mestre", Unmodeled: "+4 em três perícias"},
		},
	},
	{
		ID:       "assassino",
		Name:     "Assassino",
		BookPage: 260,
		Tiers: []PartnerTier{
			{Tier: "iniciante", Unmodeled: "Ataque Furtivo +1d6, cumulativo com o que já tiver"},
			{Tier: "veterano", Unmodeled: "como acima, e o bônus por flanquear contra um inimigo por rodada"},
			{Tier: "mestre", Unmodeled: "o Ataque Furtivo passa a +2d6"},
		},
	},
	{
		ID:       "atirador",
		Name:     "Atirador",
		BookPage: 261,
		Tiers: []PartnerTier{
			{Tier: "iniciante", Unmodeled: "uma vez por rodada, +1d6 numa rolagem de dano à distância"},
			{Tier: "veterano", Unmodeled: "o dado passa a 1d10"},
			{Tier: "mestre", Unmodeled: "o dado passa a 2d8"},
		},
	},
	{
		ID:       "fortao",
		Name:     "Fortão",
		BookPage: 261,
		Tiers: []PartnerTier{
			{Tier: "iniciante", Unmodeled: "uma vez por rodada, +1d8 numa rolagem de dano corpo a corpo"},
			{Tier: "veterano", Unmodeled: "o dado passa a 1d12"},
			{Tier: "mestre", Unmodeled: "o dado passa a 3d6"},
		},
	},
	{
		ID:       "montaria",
		Name:     "Montaria",
		BookPage: 261,
		Tiers: []PartnerTier{
			{Tier: "iniciante", Unmodeled: "o benefício é o da montaria escolhida (p262)"},
			{Tier: "veterano", Unmodeled: "o benefício é o da montaria escolhida (p262)"},
			{Tier: "mestre", Unmodeled: "o benefício é o da montaria escolhida (p262)"},
		},
	},
	{
		ID:       "combatente",
		Name:     "Combatente",
		BookPage: 261,
		Tiers: []PartnerTier{
			{
				Tier:      "iniciante",
				Modifiers: []Modifier{{Target: ModifierTarget{Kind: "attack", Scope: "all"}, Amount: 2, BonusType: "untyped"}},
			},
			{
				Tier:      "veterano",
				Modifiers: []Modifier{{Target: ModifierTarget{Kind: "attack", Scope: "all"}, Amount: 3, BonusType: "untyped"}},
			},
			{
				Tier:      "mestre",
				Modifiers: []Modifier{{Target: ModifierTarget{Kind: "attack", Scope: "all"}, Amount: 4, BonusType: "untyped"}},
				Unmodeled: "uma vez por rodada, gastar 5 PM para fazer um ataque extra",
			},
		},
	},
	{
		ID:       "guardiao",
		Name:     "Guardião",
		BookPage: 261,
		Tiers: []PartnerTier{
			{
				Tier:      "iniciante",
				Modifiers: []Modifier{{Target: ModifierTarget{Kind: "defense"}, Amount: 2, BonusType: "untyped"}},
			},
			{
				Tier:      "veterano",
				Modifiers: []Modifier{{Target: ModifierTarget{Kind: "defense"}, Amount: 3, BonusType: "untyped"}},
			},
			{
				Tier: "mestre",
				Modifiers: []Modifier{
					{Target: ModifierTarget{Kind: "defense"}, Amount: 4, BonusType: "untyped"},
					{Target: ModifierTarget{Kind: "resistance"}, Amount: 2, BonusType: "untyped"},
				},
			},
		},
	},
	{
		ID:       "perseguidor",
		Name:     "Perseguidor",
		BookPage: 261,
		Tiers: []PartnerTier{
			{
				Tier: "iniciante",
				Modifiers: []Modifier{
					{Target: ModifierTarget{Kind: "expertise", Name: "Percepção"}, Amount: 2, BonusType: "untyped"},
					{Target: ModifierTarget{Kind: "expertise", Name: "Sobrevivência"}, Amount: 2, BonusType: "untyped"},
				},
			},
			{
				Tier: "veterano",
				Modifiers: []Modifier{
					{Target: ModifierTarget{Kind: "expertise", Name: "Percepção"}, Amount: 2, BonusType: "untyped"},
					{Target: ModifierTarget{Kind: "expertise", Name: "Sobrevivência"}, Amount: 2, BonusType: "untyped"},
				},
				Unmodeled: "pode usar Sentidos Aguçados",
			},
			{
				Tier: "mestre",
				Modifiers: []Modifier{
					{Target: ModifierTarget{Kind: "expertise", Name: "Percepção"}, Amount: 2, BonusType: "untyped"},
					{Target: ModifierTarget{Kind: "expertise", Name: "Sobrevivência"}, Amount: 2, BonusType: "untyped"},
				},
				Unmodeled: "pode usar Percepção às Cegas",
			},
		},
	},
}
