package sheetui

import (
	"strconv"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// O QUE A TELA ESCREVE SOBRE FATOR.
//
// O fator do motor é um número por ALVO ou por FONTE, e a resolução guarda quem o
// pôs (`ItemEffects.FactorSources`). As duas telas que precisam disso — a aba
// Magias, para o custo cortado (p39), e o contador de degraus, para o bônus
// dobrado (p42) — perguntam ao motor e só escrevem a frase. Elas varriam o acervo
// do personagem lendo o alvo de cada poder por conta própria, e a varredura
// passou a prometer o corte da Alta Arcana em toda tradição quando o alvo ganhou
// campo de tradição.
//
// # Por que a tela INFORMA em vez de calcular
//
// O contador de degraus soma no cliente e não aplica o fator: levar a conta para
// lá seria escrever a regra uma segunda vez, para divergir no dia em que uma das
// duas mudasse (decisão do dono, 2026-10-16). O número dele continua sendo o cru,
// e a tela diz o que vai acontecer com ele. O custo da magia já vem cortado do
// servidor (`castPreview`), e a frase dele só diz de quem é o corte.
//
// # FATOR CONDICIONADO fica de fora
//
// A promessa dele depende de um interruptor, e anunciar o corte sem o "se"
// seria mentir metade do tempo. Nenhum dos de hoje é assim.

// costNoteOf diz quem cortou o custo que a folha anuncia: "Alta Arcana corta pela metade (p39)", "Foco em Magia tira 1 PM"
// (p131). Ela NOMEIA o dono do corte porque um custo menor que o da tabela, sem dono, manda procurar. A redução que perdeu a
// disputa da p226 não corta, e não entra na frase; a que vale para toda magia já está na caixa "Custo PM".
func costNoteOf(computed engine.ComputedSheet, ok bool, at engine.SpellAt) string {
	if !ok {
		return ""
	}
	reach := computed.ForSpell("pmCost", at)
	notes := []string{}
	for _, cut := range reach.OnlyHere {
		if cut.Amount < 0 && !cut.Dropped {
			notes = append(notes, cut.Source+" tira "+strconv.Itoa(-cut.Amount)+" PM")
		}
	}
	if power, known := book.ClassPowers()[reach.FactorSource]; known && reach.Factor != (engine.Ratio{}) {
		notes = append(notes, power.Name+" corta "+writtenRatio(reach.Factor)+writtenPage(power.BookPage))
	}
	return strings.Join(notes, " · ")
}

// stanceBonusNote é a frase do contador de degraus: "Fúria Titânica dobra este
// bônus (p42)".
//
// Ela existe pela mesma razão que a de cima, e o número que ela qualifica é o
// que o contador mostra — a base mais os degraus escolhidos. A Fúria Titânica
// dobra a PARCELA da Fúria (p42), então quem escolhe 5 PM lê "+5" no contador e
// sai com +10 na ficha; sem a frase, a diferença seria um número aparecendo do
// nada na aba Combate.
func stanceBonusNote(dto sheet.CharacterDTO, stancePowerID string) string {
	if stancePowerID == "" {
		return ""
	}
	effects, _, err := sheet.CharacterEffects(dto)
	if err != nil {
		return ""
	}
	factor, source, set := effects.FactorOn(engine.ModifierTarget{K: "source", Name: stancePowerID})
	power, known := book.ClassPowers()[source]
	if !set || !known {
		return ""
	}
	return power.Name + " " + writtenScale(factor) + " este bônus" + writtenPage(power.BookPage)
}

// writtenScale é o fator que CRESCE, em palavras. O que encolhe tem frase
// própria na `writtenRatio`: "dobra este custo" e "corta este custo em dobro"
// seriam a mesma frase dizendo coisas opostas.
func writtenScale(r engine.Ratio) string {
	switch {
	case r.Num == 2 && r.Den == 1:
		return "dobra"
	case r.Num == 3 && r.Den == 1:
		return "triplica"
	default:
		return "multiplica por " + strconv.Itoa(r.Num) + "/" + strconv.Itoa(r.Den)
	}
}

// writtenRatio é o fator em palavras. A metade e o zero têm nome em português;
// o resto sai como fração, que é feio e verdadeiro — e não existe hoje.
func writtenRatio(r engine.Ratio) string {
	switch {
	case r.Num == 0:
		return "a zero"
	case r.Num == 1 && r.Den == 2:
		return "pela metade"
	case r.Num == 1 && r.Den == 3:
		return "a um terço"
	default:
		return "para " + strconv.Itoa(r.Num) + "/" + strconv.Itoa(r.Den)
	}
}

// writtenPage é " (p39)", e vazio quando o verbete não cita página — citar
// "(p0)" seria mandar a mesa procurar o que não existe.
func writtenPage(page int) string {
	if page <= 0 {
		return ""
	}
	return " (p" + strconv.Itoa(page) + ")"
}
