package transcript

// PartnerTypes são os tipos de parceiro da p260-261, com o bônus de cada patamar.
var PartnerTypes = []PartnerType{
	{
		ID:       "adepto",
		Name:     "Adepto",
		BookPage: 260,
		Tiers: []PartnerTier{
			{Tier: "iniciante", Unmodeled: "as magias de 1º círculo custam –1 PM"},
			{Tier: "veterano", Unmodeled: "como acima, e também as de 2º círculo"},
			{Tier: "mestre", Unmodeled: "como acima, e a redução acumula com outras reduções"},
		},
	},
	{
		ID:       "destruidor",
		Name:     "Destruidor",
		BookPage: 261,
		Tiers: []PartnerTier{
			{
				Tier:      "iniciante",
				Unmodeled: "uma vez por rodada, como ação livre, 1 PM para causar 2d6 de ácido, eletricidade, fogo ou frio (o do parceiro) num alvo em alcance curto",
			},
			{Tier: "veterano", Unmodeled: "como acima, ou 2 PM para causar 4d6"},
			{
				Tier:      "mestre",
				Unmodeled: "como acima, ou 4 PM para causar 6d6 numa área de 6m de raio em alcance médio",
			},
		},
	},
	{
		ID:       "medico",
		Name:     "Médico",
		BookPage: 261,
		Tiers: []PartnerTier{
			{
				Tier:      "iniciante",
				Unmodeled: "uma vez por rodada, 1 PM para curar 1d8+1 PV de uma criatura adjacente",
			},
			{
				Tier:      "veterano",
				Unmodeled: "como acima, ou 3 PM para curar 3d8+3 PV ou remover uma condição prejudicial",
			},
			{Tier: "mestre", Unmodeled: "como acima, ou 5 PM para curar 6d8+6 PV"},
		},
	},
	{
		ID:       "magivocador",
		Name:     "Magivocador",
		BookPage: 261,
		Tiers: []PartnerTier{
			{Tier: "iniciante", Unmodeled: "o dano das magias aumenta em +1 dado do mesmo tipo"},
			{
				Tier:      "veterano",
				Modifiers: []Modifier{{Target: ModifierTarget{Kind: "spellDC"}, Amount: 1, BonusType: "untyped"}},
				Unmodeled: "o dano das magias aumenta em +1 dado do mesmo tipo",
			},
			{
				Tier:      "mestre",
				Modifiers: []Modifier{{Target: ModifierTarget{Kind: "spellDC"}, Amount: 2, BonusType: "untyped"}},
				Unmodeled: "o dano das magias aumenta em +2 dados do mesmo tipo",
			},
		},
	},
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
