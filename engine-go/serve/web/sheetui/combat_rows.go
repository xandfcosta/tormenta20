package sheetui

import (
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// As LINHAS dos diálogos de decomposição.
//
// O motor é dono dos NÚMEROS; o que mora aqui são os rótulos estruturais — "½
// nível", "FOR", "Treino", "Base" — e a decisão de qual linha aparece. Eles
// moram junto porque um rótulo longe do número que ele explica diverge sem
// ninguém ver.

// defenseRows é a Defesa linha a linha.
//
// A DESTREZA BLOQUEADA por armadura pesada aparece como linha ZERADA e apagada,
// em vez de sumir. Sumir seria a resposta errada para a pergunta que o diálogo
// existe para responder: "por que minha Defesa está baixa?".
//
// A SUBTRAÇÃO do atributo existe porque o `Base` do motor e a linha "Base" da
// tela são coisas DIFERENTES, e confundi-las conta o atributo duas vezes: o
// motor soma 10 + ele num campo só, enquanto o diálogo mostra o 10 numa linha e
// o atributo na seguinte. Somar as linhas tem de dar o total, e é isso que
// `TestTheDefenseRowsAddUpToTheTotal` prende.
func defenseRows(sheet engine.ComputedSheet) []breakdownRow {
	rows := []breakdownRow{
		{Label: "Base", Value: book.WithSign(sheet.Defense.Base - sheet.Defense.AttributeAmount)},
		defenseAttributeRow(sheet.Defense),
	}
	rows = append(rows, rowsFromContributions(sheet.Defense.Contributions)...)
	return append(rows, directionalDefenseRows(sheet)...)
}

// defenseAttributeRow é a linha do atributo que entrou na Defesa.
//
// Ela diz QUAL atributo é, e de onde saiu a licença quando não foi a Destreza:
// um "Inteligência +4" solto na decomposição de um inventor de armadura pesada
// pareceria defeito justamente para quem conhece a p152 ("se usar uma armadura
// pesada, você não aplica sua Destreza na Defesa"). O nome do poder é o que
// explica a exceção (p69, p79).
//
// E QUEM BLOQUEOU É NOMEADO PELO MOTOR. A tela não tem como saber: ela vê um
// atributo vazio, e não a fonte que o esvaziou. Escrito à mão aqui, o rótulo
// dizia "bloqueada por armadura pesada" na ficha de um ladino de armadura de
// COURO — uma causa que a tela afirmava sem conhecer (ALE-444).
func defenseAttributeRow(defense engine.DefenseBreakdown) breakdownRow {
	if defense.Attribute == "" {
		return breakdownRow{
			Label: "Destreza (bloqueada por " + defense.AttributeBlockedBy + ")",
			Value: "+0", Muted: true,
		}
	}
	label := book.AttributeLabel(defense.Attribute)
	if defense.AttributeSource != "" {
		label += " (" + defense.AttributeSource + ")"
	}
	return breakdownRow{Label: label, Value: book.WithSign(defense.AttributeAmount)}
}

// directionalDefenseRows são as duas Defesas DIRECIONAIS, e elas só aparecem
// quando divergem da geral — hoje só o Caído as separa (p394: −5 contra corpo a
// corpo, +5 contra à distância). Quem está em pé vê a linha de sempre.
func directionalDefenseRows(sheet engine.ComputedSheet) []breakdownRow {
	d := sheet.Defense
	if d.VsMelee == d.Total && d.VsRanged == d.Total {
		return nil
	}
	return []breakdownRow{
		{Label: "Contra corpo a corpo", Value: book.WithSign(d.VsMelee - d.Total)},
		{Label: "Contra ataques à distância", Value: book.WithSign(d.VsRanged - d.Total)},
	}
}

// expertiseRows é um ataque ou uma resistência, linha a linha.
//
// `all` são os modificadores de escopo GLOBAL (Fúria e parentes) e ele é nulo
// para resistência, que não os recebe. O que vale para UMA arma fica de fora de
// propósito: ele já chega pela perícia, e somá-lo de novo o contaria duas vezes.
func expertiseRows(ex engine.ExpertiseBreakdown, all *engine.TotalContribs) []breakdownRow {
	rows := []breakdownRow{
		{Label: "½ nível", Value: book.WithSign(ex.HalfLevel)},
		{Label: attributeAbbr[ex.Attribute], Value: book.WithSign(ex.AttrValue)},
	}
	if ex.Training != 0 {
		rows = append(rows, breakdownRow{Label: "Treino", Value: book.WithSign(ex.Training)})
	}
	rows = append(rows, rowsFromContributions(ex.ItemContributions)...)
	if all != nil {
		rows = append(rows, rowsFromContributions(all.Contributions)...)
	}
	return rows
}

// weaponRows são as duas contas de uma arma: o ataque e o dano.
//
// A linha de FOR sai no dano de corpo a corpo e de arremesso, e NUNCA no de arma
// de disparo: ver `addsAttributeToDamage`.
func weaponRows(card engine.WeaponCard) (attack, damage []breakdownRow) {
	attack = append(expertiseRows(card.Expertise, &card.AttackAll), rowsFromContributions(card.AttackOwn.Contributions)...)
	if addsAttributeToDamage(card) {
		// Com a Acuidade com Arma a parcela é a Destreza, e o rótulo a segue.
		label := "FOR"
		switch {
		case card.DexDamage:
			label = "DES"
		case card.DamageSwapAttribute != "":
			// A licença do catálogo trocou o atributo do dano (o Armeiro, p68), e a sigla é a do que ela escolheu.
			label = attributeAbbr[card.DamageSwapAttribute]
		}
		damage = append(damage, breakdownRow{Label: label, Value: book.WithSign(card.AttributeDamage)})
	}
	damage = append(damage, rowsFromContributions(card.DamageAll.Contributions)...)
	return attack, append(damage, rowsFromContributions(card.DamageOwn.Contributions)...)
}

// addsAttributeToDamage diz se o dano desta carta soma um atributo.
//
// Pelo número e não pela perícia: a arma de arremesso ataca com Pontaria e soma a
// Força (p142), e só a de disparo chega aqui com `AttributeDamage` zero. A exceção do
// corpo a corpo é a Força 0, que a conta mostra como +0.
func addsAttributeToDamage(card engine.WeaponCard) bool {
	return card.IsMelee() || card.AttributeDamage != 0
}

// pmLimitRows é o teto de PM por magia.
func pmLimitRows(sheet engine.ComputedSheet, tradition string) []breakdownRow {
	limit := sheet.PmLimitFor(engine.SpellAt{Tradition: tradition})
	rows := []breakdownRow{{Label: "Nível de conjurador", Value: book.WithSign(limit.Base)}}
	return append(rows, rowsFromContributions(limit.Contributions)...)
}

// spellDcRows é a CD das magias.
//
// A base vem do MOTOR — nível mais atributo-chave já resolvido —, e não de uma
// releitura do atributo cru: lido cru, o conjurador Osteon saía 1 abaixo.
func spellDcRows(sheet engine.ComputedSheet, tradition string) []breakdownRow {
	base := 0
	if sheet.BestBaseSpellCd != nil {
		base = *sheet.BestBaseSpellCd
	}
	rows := []breakdownRow{{Label: "CD base (nível + atributo-chave)", Value: book.WithSign(base)}}
	bonus := sheet.ForSpell("spellDC", engine.SpellAt{Tradition: tradition})
	if bonus.Total == 0 {
		return append(rows, breakdownRow{Label: "Sem bônus de itens", Value: "+0", Muted: true})
	}
	return append(rows, rowsFromContributions(bonus.Contributions)...)
}

// pmCostRows é o que desconta (ou encarece) o custo das magias da tradição: o mesmo que a conjuração
// cobra, pela regra da p226.
func pmCostRows(sheet engine.ComputedSheet, tradition string) []breakdownRow {
	cost := sheet.ForSpell("pmCost", engine.SpellAt{Tradition: tradition})
	if cost.Total == 0 {
		return []breakdownRow{{Label: "Sem mod de itens", Value: "+0", Muted: true}}
	}
	return rowsFromContributions(cost.Contributions)
}

// rowsFromContributions traduz a contribuição do motor numa linha de tela.
func rowsFromContributions(contributions []engine.BreakdownContribution) []breakdownRow {
	rows := make([]breakdownRow, 0, len(contributions))
	for _, c := range contributions {
		rows = append(rows, breakdownRow{
			Label: c.Source, Value: book.WithSign(c.Amount), Note: noteUnlessEchoed(c.Source, c.Note),
			Dropped: c.Dropped,
		})
	}
	return rows
}

// rowsFromSourceAmounts é a mesma tradução para a contribuição SEM nota, que é a
// forma que a redução de dano usa.
func rowsFromSourceAmounts(sources []engine.SourceAmount) []breakdownRow {
	rows := make([]breakdownRow, 0, len(sources))
	for _, s := range sources {
		rows = append(rows, breakdownRow{Label: s.Source, Value: book.WithSign(s.Amount)})
	}
	return rows
}

// noteUnlessEchoed cala a nota que só repete a procedência.
//
// A linha da decomposição traz a procedência em cima e a nota embaixo, e as
// duas vinham do mesmo nome do livro em toda magia aplicada: a procedência é
// "Armadura Arcana (cena)" e a nota, "Armadura Arcana". Enquanto a procedência
// saía com o ID, as duas diziam coisas diferentes e a nota era a única a dar o
// nome — consertado o id, ela virou eco, e eco custa uma linha a 390px.
func noteUnlessEchoed(provenance, note string) string {
	if note != "" && strings.HasPrefix(provenance, note) {
		return ""
	}
	return note
}
