package transcript

// Parte 2 de 2 de `PartnerTypes` (partner_types.go).
var partnerTypesPart02 = []PartnerType{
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
	{ID: "escudeiro", Name: "Escudeiro", BookPage: 54, Tiers: nil, Special: true},
	{ID: "pajem", Name: "Pajem", BookPage: 54, Tiers: nil, Special: true},
	{
		ID:       "borboleta",
		Name:     "Borboleta",
		BookPage: 38,
		Tiers: []PartnerTier{
			{
				Tier: "",
				Modifiers: []Modifier{
					{
						Target:    ModifierTarget{Kind: "spellDC", ResistanceTest: "vontade"},
						Amount:    1,
						BonusType: "untyped",
					},
				},
			},
		},
		Special: true,
	},
	{
		ID:       "cobra",
		Name:     "Cobra",
		BookPage: 38,
		Tiers: []PartnerTier{
			{
				Tier: "",
				Modifiers: []Modifier{
					{
						Target:    ModifierTarget{Kind: "spellDC", ResistanceTest: "fortitude"},
						Amount:    1,
						BonusType: "untyped",
					},
				},
			},
		},
		Special: true,
	},
	{
		ID:       "coruja",
		Name:     "Coruja",
		BookPage: 38,
		Tiers:    []PartnerTier{{Tier: "", Unmodeled: "por 1 PM, a magia de alcance toque vai até alcance curto"}},
		Special:  true,
	},
	{
		ID:       "corvo",
		Name:     "Corvo",
		BookPage: 38,
		Tiers: []PartnerTier{
			{
				Tier:      "",
				Unmodeled: "por 1 PM, num teste de Misticismo ou Vontade, rola dois dados e usa o melhor",
			},
		},
		Special: true,
	},
	{
		ID:       "falcao",
		Name:     "Falcão",
		BookPage: 38,
		Tiers: []PartnerTier{
			{
				Tier: "",
				Modifiers: []Modifier{
					{Target: ModifierTarget{Kind: "flag", Name: "nunca-surpreendido"}, Amount: 1, BonusType: "untyped"},
					{Target: ModifierTarget{Kind: "flag", Name: "nunca-desprevenido"}, Amount: 1, BonusType: "untyped"},
				},
			},
		},
		Special: true,
	},
	{
		ID:       "gato",
		Name:     "Gato",
		BookPage: 38,
		Tiers: []PartnerTier{
			{
				Tier: "",
				Modifiers: []Modifier{
					{Target: ModifierTarget{Kind: "expertise", Name: "Furtividade"}, Amount: 2, BonusType: "untyped"},
				},
				Unmodeled: "visão no escuro",
			},
		},
		Special: true,
	},
	{
		ID:       "lagarto",
		Name:     "Lagarto",
		BookPage: 38,
		Tiers: []PartnerTier{
			{
				Tier: "",
				Modifiers: []Modifier{
					{
						Target:    ModifierTarget{Kind: "spellDC", ResistanceTest: "reflexos"},
						Amount:    1,
						BonusType: "untyped",
					},
				},
			},
		},
		Special: true,
	},
	{
		ID:       "morcego",
		Name:     "Morcego",
		BookPage: 38,
		Tiers:    []PartnerTier{{Tier: "", Unmodeled: "percepção às cegas em alcance curto"}},
		Special:  true,
	},
	{
		ID:       "rato",
		Name:     "Rato",
		BookPage: 38,
		Tiers: []PartnerTier{
			{
				Tier: "",
				Modifiers: []Modifier{
					{
						Target:    ModifierTarget{Kind: "expertiseAttribute", Name: "Fortitude", Attribute: "key"},
						Amount:    1,
						BonusType: "untyped",
					},
				},
			},
		},
		Special: true,
	},
	{
		ID:       "sapo",
		Name:     "Sapo",
		BookPage: 38,
		Tiers: []PartnerTier{
			{
				Tier: "",
				Modifiers: []Modifier{
					{
						Target:    ModifierTarget{Kind: "maxPv"},
						Amount:    1,
						BonusType: "untyped",
						Scale:     &ModifierScale{Per: "attribute", Attribute: "key"},
					},
				},
			},
		},
		Special: true,
	},
}
