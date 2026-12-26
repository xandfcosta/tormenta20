package transcript

// Parte 3 de 4 de `RaceDefinitions` (race_defs.go).
var raceDefinitionsPart03 = []RaceDefinition{
	{
		ID:               "osteon",
		Name:             "Osteon",
		Type:             "morto-vivo",
		AttributeBonuses: OrderedMap[int]{{"constitution", -1}},
		Abilities: []RaceAbility{
			{
				ID:          "osteon-tres-atributos",
				Modeled:     []string{"os três +1 e o –1 em Constituição entram pelo `raceAttributeChoices`"},
				RaceID:      "osteon",
				Name:        "+1 em Três Atributos Diferentes (exceto Constituição)",
				Description: "Distribua +1 em três atributos diferentes, exceto Constituição (já aplicado na ficha).",
				BookPage:    29,
				UID:         "rac_xr2sef46ac",
			},
			{
				ID:          "osteon-armadura-ossea",
				RaceID:      "osteon",
				Name:        "Armadura Óssea",
				Description: "Você recebe redução de corte, frio e perfuração 5.",
				BookPage:    29,
				UID:         "rac_4vdeiyhe3c",
				Modifiers: []Modifier{
					{
						Target:    ModifierTarget{Kind: "damageReduction", DamageType: "corte"},
						Amount:    5,
						BonusType: "untyped",
						Note:      "redução de corte 5",
					},
					{
						Target:    ModifierTarget{Kind: "damageReduction", DamageType: "frio"},
						Amount:    5,
						BonusType: "untyped",
						Note:      "redução de frio 5",
					},
					{
						Target:    ModifierTarget{Kind: "damageReduction", DamageType: "perfuracao"},
						Amount:    5,
						BonusType: "untyped",
						Note:      "redução de perfuracao 5",
					},
				},
			},
			{
				ID: "osteon-memoria-postuma",
				Modeled: []string{
					"a perícia escolhida se marca treinada na coluna da ficha, que é o lugar da escolha livre",
					"a habilidade emprestada de outra raça humanoide, e o tamanho dela",
				},
				RaceID:      "osteon",
				Name:        "Memória Póstuma",
				Description: "Você se torna treinado em uma perícia (não precisa ser da sua classe) ou recebe um poder geral a sua escolha. Alternativamente, escolha uma habilidade de outra raça humanoide (que não humano); herda também o tamanho dessa raça se diferente de Médio.",
				BookPage:    29,
				UID:         "rac_ewrcutxhsw",
				Choice:      &PowerChoice{Kind: "trained-or-power", Label: "Perícia ou poder geral", Count: 1},
			},
			{
				ID: "osteon-natureza-esqueletica",
				Modeled: []string{
					"a visão no escuro e as imunidades aparecem como fato",
					"o tipo morto-vivo na mesa: o alvo da Anticriatura e as imunidades do tipo (p228)",
				},
				RaceID:      "osteon",
				Name:        "Natureza Esquelética",
				Description: "Criatura do tipo morto-vivo. Visão no escuro e imunidade a cansaço, metabólicos, trevas e veneno. Não precisa respirar, comer ou dormir. Efeitos mágicos de cura de luz causam dano; dano de trevas recupera PV.",
				BookPage:    29,
				UID:         "rac_f64irbsgi3",
				Unmodeled:   "a cura de luz que fere e as trevas que curam são do mestre",
				WordedEffects: []WordedEffect{
					{Category: "sense", Text: "Visão no escuro"},
					{Category: "immunity", Text: "Imune a cansaço, metabólicos, trevas e veneno"},
				},
			},
			{
				ID: "osteon-preco-da-nao-vida",
				Modeled: []string{
					"descansa sempre em condição normal; as oito horas sob as estrelas são supostas cumpridas, e a fome é do mestre (decisão do dono, ALE-488)",
				},
				RaceID:      "osteon",
				Name:        "Preço da Não Vida",
				Description: "Precisa passar oito horas sob luz de estrelas ou no subterrâneo. Se fizer isso, recupera PV e PM por descanso normalmente. Caso contrário, sofre efeitos de fome.",
				BookPage:    29,
				UID:         "rac_ffhjotbnr5",
				Modifiers: []Modifier{
					{
						Target:    ModifierTarget{Kind: "flag", Name: "rest-always-normal"},
						Amount:    1,
						BonusType: "untyped",
						Note:      "descansa sempre em condição normal",
					},
				},
			},
		},
		UID: "rac_qqg3zuo5ec",
	},
	{
		ID:               "medusa",
		Name:             "Medusa",
		Type:             "monstro",
		AttributeBonuses: OrderedMap[int]{{"dexterity", 2}, {"charisma", 1}},
		Abilities: []RaceAbility{
			{
				ID: "medusa-cria-de-megalokk",
				Modeled: []string{
					"a visão no escuro aparece como fato",
					"o tipo monstro na mesa: o alvo da Anticriatura e as imunidades do tipo (p228)",
				},
				RaceID:        "medusa",
				Name:          "Cria de Megalokk",
				Description:   "Você é uma criatura do tipo monstro e recebe visão no escuro.",
				BookPage:      29,
				UID:           "rac_ma2nx5ov6h",
				WordedEffects: []WordedEffect{{Category: "sense", Text: "Visão no escuro"}},
			},
			{
				ID:          "medusa-natureza-venenosa",
				Modeled:     []string{"a resistência a veneno +5"},
				RaceID:      "medusa",
				Name:        "Natureza Venenosa",
				Description: "Recebe resistência a veneno +5 e pode gastar uma ação de movimento e 1 PM para envenenar uma arma. A arma causa perda de 1d12 PV adicional. Veneno dura até acertar um ataque ou fim da cena.",
				BookPage:    29,
				UID:         "rac_3dyes2cszk",
				Unmodeled:   "o veneno na arma (perda de 1d12 PV) é do mestre: o gesto cobra o PM",
				Modifiers: []Modifier{
					{
						Target:    ModifierTarget{Kind: "resistance"},
						Amount:    5,
						BonusType: "untyped",
						Condition: &ModifierCondition{Kind: "against", Trait: "veneno"},
					},
				},
			},
			{
				ID:          "medusa-olhar-atordoante",
				RaceID:      "medusa",
				Name:        "Olhar Atordoante",
				Description: "Pode gastar uma ação de movimento e 1 PM para forçar uma criatura em alcance curto a fazer Fortitude (CD Car). Se falhar, fica atordoada por uma rodada (apenas uma vez por cena).",
				BookPage:    29,
				UID:         "rac_m45ak3bgq6",
			},
		},
		UID: "rac_7ynliohbbn",
	},
	{
		ID:               "kliren",
		Name:             "Kliren",
		Type:             "humanoide",
		AttributeBonuses: OrderedMap[int]{{"intelligence", 2}, {"charisma", 1}, {"strength", -1}},
		Abilities: []RaceAbility{
			{
				ID: "kliren-hibrido",
				Modeled: []string{
					"a perícia escolhida se marca treinada na coluna da ficha, que é o lugar da escolha livre",
				},
				RaceID:      "kliren",
				Name:        "Híbrido",
				Description: "Sua natureza multifacetada o fez aprender conhecimentos variados. Você se torna treinado em uma perícia a sua escolha (não precisa ser da sua classe).",
				BookPage:    28,
				UID:         "rac_e7iz2ymt7d",
			},
			{
				ID: "kliren-engenhosidade",
				Modeled: []string{
					"o gasto no diálogo do teste: 2 PM somam a Inteligência, e 1 PM para quem a recebe de novo",
				},
				RaceID:      "kliren",
				Name:        "Engenhosidade",
				Description: "Quando faz um teste de perícia, pode gastar 2 PM para somar sua Inteligência no teste. Não pode usar em testes de ataque. Caso receba esta habilidade novamente, seu custo é reduzido em –1 PM.",
				BookPage:    28,
				UID:         "rac_xse6geohcx",
			},
			{
				ID:          "kliren-ossos-frageis",
				RaceID:      "kliren",
				Name:        "Ossos Frágeis",
				Description: "Você sofre 1 ponto de dano adicional por dado de dano de impacto.",
				BookPage:    28,
				UID:         "rac_bvxnjgjfnv",
				Modifiers: []Modifier{
					{
						Target:    ModifierTarget{Kind: "damageTakenPerDie", DamageType: "impacto"},
						Amount:    1,
						BonusType: "untyped",
						Note:      "Ossos Frágeis",
					},
				},
			},
			{
				ID:          "kliren-vanguardista",
				RaceID:      "kliren",
				Name:        "Vanguardista",
				Description: "Recebe proficiência em armas de fogo e +2 em Ofício (um qualquer, a sua escolha).",
				BookPage:    28,
				UID:         "rac_nswmnwe2uc",
				Modifiers: []Modifier{
					{
						Target:     ModifierTarget{Kind: "expertise"},
						Amount:     2,
						BonusType:  "untyped",
						Note:       "Vanguardista",
						FromChoice: "name",
					},
				},
				Choice:            &PowerChoice{Kind: "craft", Label: "Ofício", Count: 1},
				GrantsProficiency: []string{"armas-de-fogo"},
			},
		},
		UID: "rac_fmeindoywi",
	},
}
