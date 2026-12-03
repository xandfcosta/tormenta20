package transcript

// PartnerTypes são os tipos de parceiro da p260-261, com o bônus de cada patamar.
var PartnerTypes = []PartnerType{
	{
		ID:       "adepto",
		Name:     "Adepto",
		BookPage: 260,
		Tiers: []PartnerTier{
			{Tier: "iniciante", Unmodeled: "as magias de 1º círculo custam –1 PM"},
			{Tier: "veterano", Unmodeled: "as magias de 1º e 2º círculos custam –1 PM"},
			{
				Tier:      "mestre",
				Unmodeled: "as magias de 1º e 2º círculos custam –1 PM, e a redução acumula com outras reduções",
			},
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
			{
				Tier:      "veterano",
				Unmodeled: "uma vez por rodada, como ação livre, 1 PM para causar 2d6 ou 2 PM para causar 4d6 de ácido, eletricidade, fogo ou frio (o do parceiro) num alvo em alcance curto",
			},
			{
				Tier:      "mestre",
				Unmodeled: "uma vez por rodada, como ação livre, 1 PM para causar 2d6 ou 2 PM para causar 4d6 de ácido, eletricidade, fogo ou frio (o do parceiro) num alvo em alcance curto, ou 4 PM para causar 6d6 numa área de 6m de raio em alcance médio",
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
				Unmodeled: "uma vez por rodada, 1 PM para curar 1d8+1 PV de uma criatura adjacente, ou 3 PM para curar 3d8+3 PV ou remover uma condição prejudicial",
			},
			{
				Tier:      "mestre",
				Unmodeled: "uma vez por rodada, 1 PM para curar 1d8+1 PV de uma criatura adjacente, 3 PM para curar 3d8+3 PV ou remover uma condição prejudicial, ou 5 PM para curar 6d8+6 PV",
			},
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
			{Tier: "veterano", Unmodeled: "+2 em três perícias que o parceiro define, fora Luta e Pontaria"},
			{Tier: "mestre", Unmodeled: "+4 em três perícias que o parceiro define, fora Luta e Pontaria"},
		},
	},
	{
		ID:       "assassino",
		Name:     "Assassino",
		BookPage: 260,
		Tiers: []PartnerTier{
			{Tier: "iniciante", Unmodeled: "Ataque Furtivo +1d6, cumulativo com o que já tiver"},
			{
				Tier:      "veterano",
				Unmodeled: "Ataque Furtivo +1d6, cumulativo com o que já tiver, e o bônus por flanquear contra um inimigo por rodada",
			},
			{
				Tier:      "mestre",
				Unmodeled: "Ataque Furtivo +2d6, cumulativo com o que já tiver, e o bônus por flanquear contra um inimigo por rodada",
			},
		},
	},
	{
		ID:       "atirador",
		Name:     "Atirador",
		BookPage: 261,
		Tiers: []PartnerTier{
			{Tier: "iniciante", Unmodeled: "uma vez por rodada, +1d6 numa rolagem de dano à distância"},
			{Tier: "veterano", Unmodeled: "uma vez por rodada, +1d10 numa rolagem de dano à distância"},
			{Tier: "mestre", Unmodeled: "uma vez por rodada, +2d8 numa rolagem de dano à distância"},
		},
	},
	{
		ID:       "fortao",
		Name:     "Fortão",
		BookPage: 261,
		Tiers: []PartnerTier{
			{Tier: "iniciante", Unmodeled: "uma vez por rodada, +1d8 numa rolagem de dano corpo a corpo"},
			{Tier: "veterano", Unmodeled: "uma vez por rodada, +1d12 numa rolagem de dano corpo a corpo"},
			{Tier: "mestre", Unmodeled: "uma vez por rodada, +3d6 numa rolagem de dano corpo a corpo"},
		},
	},
	{
		ID:       "montaria",
		Name:     "Montaria",
		BookPage: 261,
		Tiers: []PartnerTier{
			{
				Tier:      "iniciante",
				Unmodeled: "o benefício é o da espécie: escolha a espécie da montaria em Por nível (p262)",
			},
			{
				Tier:      "veterano",
				Unmodeled: "o benefício é o da espécie: escolha a espécie da montaria em Por nível (p262)",
			},
			{
				Tier:      "mestre",
				Unmodeled: "o benefício é o da espécie: escolha a espécie da montaria em Por nível (p262)",
			},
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
	{
		ID:       "vigilante",
		Name:     "Vigilante",
		BookPage: 261,
		Tiers: []PartnerTier{
			{
				Tier: "iniciante",
				Modifiers: []Modifier{
					{Target: ModifierTarget{Kind: "expertise", Name: "Percepção"}, Amount: 2, BonusType: "untyped"},
					{Target: ModifierTarget{Kind: "expertise", Name: "Iniciativa"}, Amount: 2, BonusType: "untyped"},
				},
			},
			{
				Tier: "veterano",
				Modifiers: []Modifier{
					{Target: ModifierTarget{Kind: "expertise", Name: "Percepção"}, Amount: 2, BonusType: "untyped"},
					{Target: ModifierTarget{Kind: "expertise", Name: "Iniciativa"}, Amount: 2, BonusType: "untyped"},
				},
				Unmodeled: "pode usar Esquiva Sobrenatural",
			},
			{
				Tier: "mestre",
				Modifiers: []Modifier{
					{Target: ModifierTarget{Kind: "expertise", Name: "Percepção"}, Amount: 2, BonusType: "untyped"},
					{Target: ModifierTarget{Kind: "expertise", Name: "Iniciativa"}, Amount: 2, BonusType: "untyped"},
				},
				Unmodeled: "pode usar Olhos nas Costas",
			},
		},
	},
	{
		ID:       "cavalo",
		Name:     "Cavalo",
		BookPage: 262,
		Tiers: []PartnerTier{
			{
				Tier:       "iniciante",
				Unmodeled:  "uma ação de movimento extra por turno, só para se deslocar",
				LandMetres: 12,
			},
			{
				Tier: "veterano",
				Modifiers: []Modifier{
					{Target: ModifierTarget{Kind: "attack", Scope: "melee"}, Amount: 2, BonusType: "untyped"},
				},
				Unmodeled:  "uma ação de movimento extra por turno, só para se deslocar",
				LandMetres: 15,
			},
			{
				Tier: "mestre",
				Modifiers: []Modifier{
					{Target: ModifierTarget{Kind: "attack", Scope: "melee"}, Amount: 2, BonusType: "untyped"},
				},
				Unmodeled:  "duas ações de movimento extras por turno, só para se deslocar",
				LandMetres: 15,
			},
		},
		Mount: &PartnerMount{Sizes: []string{"grande"}},
	},
	{
		ID:       "ponei",
		Name:     "Pônei",
		BookPage: 262,
		Tiers:    nil,
		Mount:    &PartnerMount{Sizes: []string{"medio"}, SameAs: "cavalo"},
	},
	{
		ID:       "cao-de-caca",
		Name:     "Cão de caça",
		BookPage: 262,
		Tiers: []PartnerTier{
			{
				Tier:       "iniciante",
				Unmodeled:  "faro; uma ação de movimento extra por turno, só para se deslocar",
				LandMetres: 9,
			},
			{
				Tier:       "veterano",
				Modifiers:  []Modifier{{Target: ModifierTarget{Kind: "defense"}, Amount: 2, BonusType: "untyped"}},
				Unmodeled:  "faro; uma ação de movimento extra por turno, só para se deslocar",
				LandMetres: 12,
			},
			{
				Tier:       "mestre",
				Modifiers:  []Modifier{{Target: ModifierTarget{Kind: "defense"}, Amount: 2, BonusType: "untyped"}},
				Unmodeled:  "faro; uma ação de movimento extra por turno, só para se deslocar; uma vez por rodada, ao acertar um ataque corpo a corpo, a manobra derrubar como ação livre",
				LandMetres: 12,
			},
		},
		Mount: &PartnerMount{Sizes: []string{"pequeno", "medio"}},
	},
	{
		ID:       "lobo-das-cavernas",
		Name:     "Lobo-das-cavernas",
		BookPage: 262,
		Tiers: []PartnerTier{
			{
				Tier:       "iniciante",
				Unmodeled:  "uma ação de movimento extra por turno, só para se deslocar",
				LandMetres: 12,
			},
			{
				Tier:       "veterano",
				Unmodeled:  "uma ação de movimento extra por turno, só para se deslocar; uma vez por rodada, +1d8 numa rolagem de dano corpo a corpo",
				LandMetres: 15,
			},
			{
				Tier:       "mestre",
				Unmodeled:  "uma ação de movimento extra por turno, só para se deslocar; uma vez por rodada, +1d8 numa rolagem de dano corpo a corpo; uma vez por rodada, ao acertar um ataque corpo a corpo, a manobra derrubar como ação livre",
				LandMetres: 15,
			},
		},
		Mount: &PartnerMount{Sizes: []string{"grande"}},
	},
	{
		ID:       "lobo",
		Name:     "Lobo",
		BookPage: 262,
		Tiers:    nil,
		Mount:    &PartnerMount{Sizes: []string{"medio"}, SameAs: "lobo-das-cavernas"},
	},
	{
		ID:       "grifo",
		Name:     "Grifo",
		BookPage: 262,
		Tiers: []PartnerTier{
			{
				Tier:       "iniciante",
				Unmodeled:  "uma vez por rodada, +1d8 numa rolagem de dano corpo a corpo; é um filhote, e não se monta",
				Unrideable: true,
			},
			{
				Tier:      "veterano",
				Unmodeled: "uma vez por rodada, +1d8 numa rolagem de dano corpo a corpo",
				FlyMetres: 18,
			},
			{
				Tier:      "mestre",
				Unmodeled: "uma vez por rodada, +1d8 numa rolagem de dano corpo a corpo; uma ação de movimento extra por turno, só para se deslocar",
				FlyMetres: 18,
			},
		},
		Mount: &PartnerMount{Sizes: []string{"grande"}},
	},
	{
		ID:       "gorlogg",
		Name:     "Gorlogg",
		BookPage: 262,
		Tiers: []PartnerTier{
			{
				Tier:       "iniciante",
				Unmodeled:  "uma vez por rodada, +1d6 numa rolagem de dano corpo a corpo",
				LandMetres: 12,
			},
			{
				Tier:       "veterano",
				Unmodeled:  "uma vez por rodada, +1d10 numa rolagem de dano corpo a corpo",
				LandMetres: 12,
			},
			{
				Tier:       "mestre",
				Unmodeled:  "uma vez por rodada, +2d8 numa rolagem de dano corpo a corpo",
				LandMetres: 15,
			},
		},
		Mount: &PartnerMount{Sizes: []string{"grande"}},
	},
	{
		ID:       "trobo",
		Name:     "Trobo",
		BookPage: 262,
		Tiers: []PartnerTier{
			{
				Tier:       "iniciante",
				Modifiers:  []Modifier{{Target: ModifierTarget{Kind: "resistance"}, Amount: 1, BonusType: "untyped"}},
				Unmodeled:  "uma ação de movimento extra por turno, só para se deslocar",
				LandMetres: 9,
			},
			{
				Tier:       "veterano",
				Modifiers:  []Modifier{{Target: ModifierTarget{Kind: "resistance"}, Amount: 2, BonusType: "untyped"}},
				Unmodeled:  "uma ação de movimento extra por turno, só para se deslocar",
				LandMetres: 12,
			},
			{
				Tier:       "mestre",
				Modifiers:  []Modifier{{Target: ModifierTarget{Kind: "resistance"}, Amount: 5, BonusType: "untyped"}},
				Unmodeled:  "uma ação de movimento extra por turno, só para se deslocar",
				LandMetres: 12,
			},
		},
		Mount: &PartnerMount{Sizes: []string{"grande"}},
	},
}
