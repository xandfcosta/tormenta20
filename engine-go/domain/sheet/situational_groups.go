package sheet

import (
	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// O QUE O JOGADOR PODE ALTERNAR NA PRÓPRIA FICHA.
//
// Jogador não muda REGRA — isso é do mestre. O que ele liga e desliga é o
// opt-in de um condicional que a ficha dele JÁ OFERECE: o bônus contra mortos-
// vivos da lâmina que ele empunha, a penalidade da armadura que ele veste.
//
// Esta partição é a autoridade sobre esse conjunto, e ela tem DOIS leitores de
// propósito: a cena desenha uma linha por grupo, e o caso de uso recusa a chave
// que não estiver nele. Duas implementações divergiriam na primeira vez que a
// regra de agrupamento mudasse — e a divergência apareceria como a tela
// escondendo o que o servidor aceita, que é exatamente o buraco que isto fecha.

// SituationalGroup é UM interruptor da lista de situacionais, com os
// condicionais que ele acende.
type SituationalGroup struct {
	// Key é o que o gesto manda e o que o motor casa: o endereço do TERMO quando
	// o condicional é solto, e o do GRUPO quando eles dividem uma flag. Soltos com
	// o mesmo endereço são o mesmo interruptor.
	Key     string
	Members []engine.ConditionalEffect
}

// SituationalGroupsOf parte os condicionais oferecidos em interruptores.
//
// # As POSTURAS e as DECLARAÇÕES ficam de fora, e não é cosmético
//
// O interruptor delas mora nos Poderes porque entrar CUSTA PM. Deixá-las aqui é
// dar ao jogador a Fúria de graça — medido: um POST com a chave da postura dava
// +3 em ataque e dano com o PM intacto e sem linha de postura gravada. A
// declaração (`book.DeclaredFlag`) se liga pelo Usar do poder, e a chave dela
// aqui seria um segundo gesto para a mesma coisa.
//
// @example SituationalGroupsOf(effects.Conditional)
func SituationalGroupsOf(offered []engine.ConditionalEffect) []SituationalGroup {
	stances := book.StancesFromCatalog()
	groups := []SituationalGroup{}
	byKey := map[string]int{} // chave do interruptor -> posição em `groups`
	for _, c := range offered {
		// Dois condicionais soltos dividem o endereço quando valem na mesma situação — o +5 da luneta e o +1 do
		// Aprimorado dela —, e então são um interruptor só.
		key := c.Term
		if c.Flag != "" {
			key = engine.FlagGroupID(c.Flag)
		}
		if _, isStance := stances[c.Flag]; isStance || c.Flag == engine.SharpAimPowerID || book.IsDeclaredFlag(c.Flag) {
			continue
		}
		if at, seen := byKey[key]; seen {
			groups[at].Members = append(groups[at].Members, c)
			continue
		}
		byKey[key] = len(groups)
		groups = append(groups, SituationalGroup{Key: key, Members: []engine.ConditionalEffect{c}})
	}
	return groups
}
