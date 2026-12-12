package sheetui

import (
	"strconv"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// O QUE A ABA EFEITOS ESCREVE.
//
// Traduzir é a responsabilidade PRÓPRIA deste arquivo, e ela muda por outra
// razão que a montagem do painel: um rótulo se mexe quando a mesa lê mal, e o
// painel se mexe quando uma regra chega. Junto, o `effects.go` chegou a uma
// linha do teto de 500 (ALE-365).
//
// A costura PT/EN passa toda por aqui: o catálogo e o motor falam inglês na
// fronteira, e quem lê a ficha lê português. Palavra sem tradução VOLTA CRUA de
// propósito — um efeito sem rótulo some da linha —, e quem cobra a tradução é o
// `TestEveryDurationAnEffectCanCarryIsNamedOnTheSheet`.

// effectDisplayName troca o id do catálogo pelo nome que a mesa lê.
func effectDisplayName(catalogID string) string {
	for _, m := range book.Catalogs().Spells {
		if m.ID == catalogID {
			return m.Name
		}
	}
	// E os PODERES, que é de onde vêm as concessões de postura: a reserva de PV
	// temporários da Alma de Bronze saía na tela escrita
	// `class.barbaro.alma-de-bronze` (ALE-351).
	// A GUARDA ABERTA da investida não vem de catálogo nenhum: é regra do
	// livro (p235), e a chave dela é do motor (ALE-499).
	if catalogID == engine.ChargeEffectID {
		return "Investida · guarda aberta"
	}
	switch catalogID {
	case sheet.HandmadeTempHpID:
		return "PV temporários · à mão"
	case sheet.HandmadeTempMpID:
		return "PM temporários · à mão"
	}
	if spec := book.ActivationOf(catalogID, ""); spec != nil {
		if spec.Kind == "stance" {
			// O EFEITO DE UMA POSTURA É O DEGRAU PAGO, e só ele: a postura em si
			// não é efeito, e já tem a seção "Posturas ativas" logo acima. Sem a
			// palavra, a mesma tela mostraria "Fúria" duas vezes — uma com o
			// botão de encerrar e outra com um ✕ que apaga só o degrau, e nada
			// na linha diria qual é qual.
			return spec.Name + " · degraus"
		}
		return spec.Name
	}
	// E O PODER DE CLASSE, que foi a terceira procedência a aparecer: o degrau
	// pago do Baluarte é gravado com a chave do PODER, e o cavaleiro não tem
	// ativação nenhuma — a aba mostrava `class.cavaleiro.baluarte` cru, que é a
	// mesma família de defeito que a ALE-453 varreu nos alvos (ALE-454).
	if power, known := book.ClassPowers()[catalogID]; known {
		return power.Name
	}
	// E O PODER GERAL, cujo verbete a licença de atributo nomeia: a Balística troca o atributo da soma do
	// Estilo de Disparo (p69), e o rótulo do alvo saía com `estilo-de-disparo` cru.
	if power, known := book.GeneralPowers()[catalogID]; known {
		return power.Name
	}
	// O recuo para o ID é silencioso por construção — ele devolve algo que
	// parece um nome para quem lê o código, e não para quem lê a tela. Ele fica
	// porque a alternativa é a linha sem texto nenhum, mas toda procedência
	// nova de efeito precisa entrar numa das buscas acima.
	return catalogID
}

// scopeLabel diz até quando o efeito vale.
//
// A coluna `scope` grava em INGLÊS porque é fronteira, e a tela lê em
// português; as duas grafias entram aqui porque o dado gravado antes da
// ALE-365 e o dado de hoje convivem. Palavra sem tradução VOLTA CRUA de
// propósito — um efeito sem rótulo some da linha —, e é por isso que cada
// duração nova precisa passar por aqui: a sustentada nasceu sem, e a aba
// mostrou "sustained" para quem lê a ficha.
func scopeLabel(scope string) string {
	switch scope {
	case "day", "dia":
		return "até o fim do dia"
	case "scene", "cena":
		return "até o fim da cena"
	case "sustained", "sustentada":
		return "enquanto for sustentada"
	case "permanent", "permanente":
		return "para sempre"
	case "adventure":
		// Nem o fim da cena nem o descanso a encerram: quem diz que a aventura acabou é a mesa, pelo Tirar.
		return "até o fim da aventura"
	case "discharge", "descarregar":
		return "até descarregar"
	case "turn":
		// A VEZ, e não "o turno": a duração de "1 turno" do livro (p192) acaba
		// com a vez EM CURSO, que pode não ser a de quem carrega o efeito —
		// ela chega por reação, e reação acontece fora da sua vez (p233).
		return "até o fim da vez"
	case engine.OwnTurnScope():
		// A DE QUEM CARREGA, e é a diferença para a de cima: a guarda aberta da
		// investida vale nas vezes dos outros e cai quando a sua volta (p235).
		return "até a sua próxima vez"
	}
	return scope
}

// targetLabel nomeia o que o modificador toca, em português.
//
// O motor fala `{k: "attack", scope: "all"}`, que é fronteira; quem lê a ficha
// lê "ataque". Alvo sem tradução assentada cai no próprio `k`, que é feio e
// honesto — melhor que inventar um nome que não é o do livro.
//
// A tabela cobre também o que a Mochila desenha de um item CONCEDIDO
// (`inventorySlots`, `spellDC`, `maneuver`, `critRange`), e é o único lugar do
// repositório que a tem.
func targetLabel(t engine.ModifierTarget) string {
	names := map[string]string{
		"attack": "Ataque", "damage": "Dano", "defense": "Defesa",
		"expertise": "Perícia", "expertiseAll": "Todas as perícias",
		"expertiseByAttribute": "Perícias de",
		"attribute":            "Atributo", "maxPv": "PV máximo", "maxPm": "PM máximo",
		"displacement": "Deslocamento", "damageReduction": "Redução de dano",
		"resistance": "Resistências",
		"critRange":  "Margem de ameaça",
		"critMult":   "Multiplicador crítico", "pmLimit": "Limite de PM por magia",
		"shootsIntoMelee": "Atira em corpo a corpo sem o –5",
		"pmCost":          "Custo em PM", "abilityPmCost": "Custo em PM das habilidades", "allyTargetCost": "Custo em PM com aliado como alvo", "boostCost": "Custo em PM no golpe", "catalyst": "Catalisador", "spellDC": "CD de magias",
		"inventorySlots": "Espaços de carga", "flySpeed": "Voo", "climbSpeed": "Escalada", "swimSpeed": "Natação",
		"alchemicalDamage": "Dano de preparado alquímico",
		"poisonDc":         "CD de venenos",
		"mundaneHealing":   "Cura mundana",
		"armorPenalty":     "Penalidade de armadura",
		"damageStep":       "Passo de dano",
		// O DADO da Briga não soma em nada: ele É o dado do ataque desarmado.
		"unarmedDamage": "Dado do ataque desarmado",
		// OS SETE QUE FALTAVAM (ALE-453). Cada um reusa a palavra que a casa já
		// escolheu para o conceito, e não uma segunda: "ignora o extra de
		// crítico" é a do `critExtraRows`, e "o livro prevê" é a da faixa de
		// ataque da mesa, escolhida de propósito por INFORMAR em vez de decidir.
		"critExtraIgnoreChance":   "Ignora o extra de crítico",
		"announcedCondition":      "O livro prevê",
		"announcedEffect":         "O livro prevê",
		"defenseAttribute":        "Atributo da Defesa",
		"expertiseAttribute":      "Atributo da perícia",
		"alchemicalSaveAttribute": "Atributo da CD de item alquímico",
		"scaleAttribute":          "Atributo da soma",
		"armorPenaltyExempt":      "Ignora a penalidade de armadura",
		"nonLethalDamage":         "Dano não letal",
		"ignoresSituation":        "Ignora no ataque",
		// A palavra da casa para a RD é "redução de dano" (a aba Combate), e o verbo é o do livro (p66, p77).
		"ignoresDamageReduction": "Ignora redução de dano",
		// O Destruidor (p41, p65): o complemento é o escopo, "de duas mãos".
		"rerollsLowWeaponDice": "Rola de novo os 1 e 2 do dano",
		// O Vingador Sagrado no Golpe Divino (p84): o complemento é o nome do poder.
		"boostCostHalved": "Custo em PM no golpe", "boostExtraDice": "Dados a mais no golpe",
		"source": "Multiplica o que a fonte dá",
		"tempHp": "PV temporários", "tempMp": "PM temporários", "maneuver": "Manobra",
		// O DANO QUE O PERSONAGEM SOFRE (ALE-650), com o tipo no complemento.
		"damageTakenPerDie": "Dano sofrido a mais por dado",
		"damageImmunity":    "Imune a dano",
		"magicDamageHeals":  "Dano mágico que cura",
	}
	// FLAG é booleana e o rótulo dela é uma frase inteira ("Fadiga ao dormir"),
	// não um alvo com complemento — por isso ela sai antes do resto.
	if t.K == "flag" {
		if label, known := itemFlagLabel[t.Name]; known {
			return label
		}
		return t.Name
	}
	// A LICENÇA DO ATRIBUTO DA ARMA também é uma frase inteira: "Inteligência no dano corpo a corpo" diz o
	// atributo, a conta e o alcance (o Armeiro, p68; a Balística, p69).
	if t.K == "weaponAttribute" {
		return weaponAttributeLabel(t)
	}
	// A ISENÇÃO DE BANDEIRA também é uma frase inteira, e ela é AFIRMATIVA:
	// "Isento de: Não soma Destreza na Defesa" é uma negação dupla que o
	// jogador tem de desfazer de cabeça, e o verbete não fala assim.
	if t.K == "flagExempt" {
		if label, known := itemFlagExemptLabel[t.Name]; known {
			return label
		}
		return t.Name
	}
	// A MANOBRA tem dois lados, e o rótulo tem de dizer qual. Ela é um teste
	// OPOSTO (p234): "Manobra (agarrar)" é o bônus de quem agarra, e quem lê a
	// ficha precisa saber que o dele é o contrário disso.
	if t.K == "maneuver" && t.Scope == "defense" {
		return "Resistir à manobra (" + t.Name + ")"
	}
	name, found := names[t.K]
	if !found {
		name = t.K
	}
	if complement := targetComplement(t); complement != "" {
		return name + " (" + complement + ")"
	}
	return name
}

// targetComplement é o que vem entre parênteses depois do alvo.
//
// O escopo `this` NÃO vira texto: o crachá está desenhado no próprio item, e
// "Ataque (deste item)" repete em palavras o que a posição já diz. Os outros
// escopos aparecem traduzidos — deixá-los crus poria `all` e `melee` na tela de
// alguém que joga em português.
func targetComplement(t engine.ModifierTarget) string {
	// O TIPO DE DANO vem primeiro porque é ele que decide contra o que o número
	// vale: uma "Redução de dano +10" sem o "de fogo" promete proteção contra
	// todo ataque, e a p229 diz o contrário.
	if t.DamageType != "" {
		return t.DamageType
	}
	// O ATRIBUTO vem como CHAVE DO MOTOR — `charisma` —, nos dois campos que o
	// carregam: o `name` do alvo `attribute` e o `attribute` do
	// `expertiseByAttribute`. Quem joga lê "Carisma", e deixar a chave crua é o
	// mesmo defeito do alvo sem rótulo.
	if t.K == "attribute" && t.Name != "" {
		return book.AttributeLabel(t.Name)
	}
	// OS OUTROS CAMPOS `name` QUE NÃO SÃO TEXTO DE TELA, e cada um tem o
	// seu tradutor: o atributo que a Defesa pode usar no lugar da Destreza
	// (p69, p79), a condição que o encanto reserva (p335-336), a FONTE cujo
	// fator o poder dobra e o poder cujo custo a arma Harmonizada corta (p165).
	// Devolvidos crus, eles põem `intelligence`, `sangrando` e
	// `class.barbaro.furia` na ficha de alguém.
	if t.K == "defenseAttribute" && t.Name != "" {
		return book.AttributeLabel(t.Name)
	}
	if t.K == "announcedCondition" && t.Name != "" {
		return book.ConditionName(t.Name)
	}
	if (t.K == "source" || t.K == "boostCost" || t.K == "boostCostHalved" || t.K == "boostExtraDice" || t.K == "scaleAttribute") && t.Name != "" {
		// O corte da Harmonizada pode ser do gasto de um ENCANTO da arma, e o encanto é item do catálogo.
		if enchant := book.ItemByID(t.Name); t.K == "boostCost" && enchant != nil {
			return enchant.Name
		}
		return effectDisplayName(t.Name)
	}
	// A LINHA DA TABELA 5-3 que a Caçadora anula (p335): o id é do motor, e a mesa lê "cobertura leve".
	if t.K == "ignoresSituation" && t.Name != "" {
		return engine.SpecialSituationLabel(engine.SpecialSituation(t.Name))
	}
	if t.Name != "" {
		return t.Name
	}
	if t.Attribute != "" {
		return book.AttributeLabel(t.Attribute)
	}
	if t.School != "" {
		return t.School
	}
	scopeWords := map[string]string{"all": "todos", "melee": "corpo a corpo", "ranged": "à distância", engine.OversizedWeaponScope: "arma de categoria maior"}
	return scopeWords[t.Scope]
}

func circleLabel(circle int) string {
	return strconv.Itoa(circle) + "º círculo"
}

// itemFlagLabel é o pt-BR de cada flag sempre ativa. Mora ao lado de quem as
// desenha.
//
// Flag desconhecida cai no próprio id, que é feio e HONESTO: inventar uma frase
// para uma flag nova seria pior, porque a tela diria com confiança algo que
// ninguém escreveu.
var itemFlagLabel = map[string]string{
	"lethal-unarmed":              "Ataques desarmados causam dano letal",
	"cannot-apply-dex-to-defense": "Não soma Destreza na Defesa",
	"fatigue-on-sleep":            "Fadiga ao dormir",
	"reach-extends":               "Alcance ampliado",
	"armadura-pesada":             "Conta como armadura pesada",
	"armadura-leve":               "Conta como armadura leve",
	"auto-fail-reflexos":          "Falha automática em Reflexos",
	// As DUAS do Devagar e Sempre do anão (p20) e do Chassi do golem (p31),
	// com a voz afirmativa dos vizinhos: o livro diz "seu deslocamento não é
	// reduzido por uso de armadura ou excesso de carga".
	"displacement-ignores-armor": "Deslocamento ignora a armadura",
	"displacement-ignores-load":  "Deslocamento ignora a carga",
	// A do Acrobático (p129), e ela fala do CAMINHO e não do deslocamento: o
	// metro continua o mesmo, o que muda é o que cada casa cobra.
	"movement-ignores-difficult": "Terreno difícil não custa nada",
	"saque-rapido":               "Saque Rápido",
	"arremesso-potente":          "Arremesso Potente",
	"disparo-preciso":            "Disparo Preciso",
	"nunca-surpreendido":         "Nunca fica surpreendido",
	"nunca-desprevenido":         "Nunca fica desprevenido",
	"evasao":                     "Reflexos que zera o dano à metade",
	"evasao-aprimorada":          "Reflexos que zera o dano à metade, e a falha só sofre metade",
	"pao-e-circo":                "Não letal sem a penalidade",
	"furia-da-savana":            "Fúria também no arremesso",
	"magia-ilimitada":            "Magia Ilimitada",
	"ambidestria":                "Ambidestria",
	"tem-estilo-de-duas-armas":   "Estilo de Duas Armas",
	// A do Caminho do Explorador (p51): o terreno difícil sem redução, no interruptor de terreno do Explorador, a pede.
	"caminho-do-explorador": "Caminho do Explorador",
	// A do Espelunqueiro (p23): a escalada sai do deslocamento terrestre, depois das contas dele.
	"climb-equals-land": "Escalada igual ao deslocamento",
	// A da Escaramuça Superior (p51): ela é quem cala os bônus menores da Escaramuça.
	"escaramuca-superior": "Escaramuça Superior",
	// A que a Flauta Mística pede (p158): o bônus dela é de "um bardo".
	"magias-de-bardo": "Conjura como bardo",
	// As TRÊS do descanso da noite (p106, ALE-488), na voz do livro.
	sheet.FlagRestOneCategoryUp:   "Descansa uma categoria acima",
	sheet.FlagRestNeverBelowLevel: "Descanso nunca rende menos que o nível",
	sheet.FlagRestAlwaysNormal:    "Descansa sempre em condição normal",
	// A do símbolo sagrado (p157): é ela que o Símbolo Sagrado Energizado pede (p58).
	"simbolo-sagrado-empunhado": "Empunha o símbolo sagrado do seu deus",
	// A cena paga do Detetive (p91, ALE-500).
	"detective-scene": "Investigação no lugar de Percepção e Intuição",
}

// itemFlagExemptLabel é a frase de cada ISENÇÃO de bandeira, e ela é
// AFIRMATIVA.
//
// Não é "isento de" mais o rótulo da bandeira: "Isento de: Não soma Destreza na
// Defesa" é uma negação dupla que o jogador desfaz de cabeça, e o verbete não
// fala assim — a Cota élfica diz "permite que você aplique sua Destreza na
// Defesa como se fosse uma armadura leve" (p340).
var itemFlagExemptLabel = map[string]string{
	"cannot-apply-dex-to-defense": "Soma a Destreza na Defesa mesmo assim",
}

// conditionalLabel é a frase que descreve QUANDO o modificador vale.
//
// O motor já monta essa nota (`describeCondition`), então aqui não há tradução
// nova — há a queda para o alvo quando a nota vem vazia, que é o caso de um
// modificador caseiro sem texto.
func conditionalLabel(c engine.ConditionalEffect) string {
	if note := strings.TrimSpace(c.Note); note != "" {
		return note
	}
	return targetLabel(c.Target)
}

// weaponAttributeLabel é a frase da licença do atributo da arma: o atributo, a conta e o alcance.
//
//	weaponAttributeLabel(engine.ModifierTarget{K: "weaponAttribute", Name: "melee", Scope: "damage", Attribute: "intelligence"})
//	// "Inteligência no dano corpo a corpo"
func weaponAttributeLabel(t engine.ModifierTarget) string {
	account := "no ataque"
	if t.Scope == "damage" {
		account = "no dano"
	}
	reach := "à distância"
	if t.Name == "melee" {
		reach = "corpo a corpo"
	}
	return book.AttributeLabel(t.Attribute) + " " + account + " " + reach
}
