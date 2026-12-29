package book

import (
	"sync"

	"t20engine/domain/catalog/transcript"
	"t20engine/domain/engine"
)

// O PODER DE CLASSE É UMA COISA; A CONCESSÃO DELE É OUTRA.
//
// O livro em Go tem duas espécies de poder de classe:
//
//   - o VERBETE, sem `ClassName`, com nome, descrição, página e o que mais a regra tiver;
//   - a CONCESSÃO, com `ClassName`, o nível ou a escolha que a destrava, e um `PowerUID` apontando para o
//     verbete.
//
// Assim a regra que mais de uma classe concede — o Aumento de Atributo, a Evasão — é escrita uma vez, e não
// tem como divergir entre as cópias. O book funde a concessão sobre o verbete inteiro, porque a tela lê todos
// os campos; o motor segue o mesmo ponteiro na carga dele (`resolveClassPowerPointers`), só no que ele soma.

// resolvedClassPowers são os poderes de classe com os apontamentos já fundidos, na ordem do livro: cada leitor
// deste pacote deriva o que pergunta desta fatia, e um campo novo não tem como chegar a um e faltar a outro. O
// livro não muda, e a fusão é feita uma vez. A fatia é só lida.
var resolvedClassPowers = sync.OnceValue(classPowersFromTranscript)

// classPowersFromTranscript são os poderes de classe que alguém pode ter, na ordem do livro, direto em Go: cada
// CONCESSÃO, com o verbete que ela aponta já fundido por baixo. O verbete sozinho não entra, porque não é um
// poder POSSUÍDO por ninguém.
func classPowersFromTranscript() []ClassPower {
	entryByUID := map[string]ClassPower{}
	for _, p := range transcript.ClassPowers {
		if p.ClassName == "" && p.UID != "" {
			entryByUID[p.UID] = classPowerFromTranscript(p)
		}
	}
	var out []ClassPower
	for _, p := range transcript.ClassPowers {
		if p.ClassName == "" {
			continue
		}
		grant := classPowerFromTranscript(p)
		if entry, points := entryByUID[p.PowerUID]; points {
			grant = grantOverEntry(grant, entry)
		}
		out = append(out, grant)
	}
	return out
}

// grantOverEntry funde a concessão sobre o verbete que ela aponta: o que a concessão escreve vence. É ela quem
// diz o nível e a PÁGINA em que aquela classe imprime o poder — cada classe repete o texto do Aumento de
// Atributo na sua —, e a regra vem do verbete, porque a concessão não a carrega. "Escrever" é o que o livro
// serializa: todo campo da concessão, menos o id, some do JSON quando vazio.
func grantOverEntry(grant, entry ClassPower) ClassPower {
	merged := entry
	merged.ID = grant.ID
	if grant.ClassName != "" {
		merged.ClassName = grant.ClassName
	}
	if grant.Name != "" {
		merged.Name = grant.Name
	}
	if grant.Description != "" {
		merged.Description = grant.Description
	}
	if grant.GrantedAtLevel != nil {
		merged.GrantedAtLevel = grant.GrantedAtLevel
	}
	if grant.GrantedByChoice != nil {
		merged.GrantedByChoice = grant.GrantedByChoice
	}
	if grant.BookPage != 0 {
		merged.BookPage = grant.BookPage
	}
	if grant.Choice != nil {
		merged.Choice = grant.Choice
	}
	if grant.Prerequisites != nil {
		merged.Prerequisites = grant.Prerequisites
	}
	if grant.MinLevel != 0 {
		merged.MinLevel = grant.MinLevel
	}
	if grant.Boost != nil {
		merged.Boost = grant.Boost
	}
	if grant.SpellAugment != nil {
		merged.SpellAugment = grant.SpellAugment
	}
	if grant.Modifiers != nil {
		merged.Modifiers = grant.Modifiers
	}
	if grant.Degrees != nil {
		merged.Degrees = grant.Degrees
	}
	if grant.WordedEffects != nil {
		merged.WordedEffects = grant.WordedEffects
	}
	if grant.OpensCircle != 0 {
		merged.OpensCircle = grant.OpensCircle
	}
	return merged
}

func classPowerFromTranscript(p transcript.ClassPower) ClassPower {
	power := ClassPower{
		ID:            p.ID,
		ClassName:     p.ClassName,
		Name:          p.Name,
		Description:   p.Description,
		BookPage:      p.BookPage,
		Choice:        powerChoiceFromTranscript(p.Choice),
		Prerequisites: prerequisitesFromTranscript(p.Prerequisites),
		MinLevel:      p.MinLevel,
		Boost:         engine.ClassPowerBoostFromBook(p.Boost),
		SpellAugment:  spellAugmentFromTranscript(p.SpellAugment),
		Modifiers:     engine.ModifiersFromBook(p.Modifiers),
		WordedEffects: cloneOrNil(p.WordedEffects),
		OpensCircle:   p.OpensCircle,
		// A escolha que destrava é só lida, e o livro não muda: o ponteiro é dele.
		GrantedByChoice: p.GrantedByChoice,
	}
	// O nível 0 é o poder que não vem num nível da classe: o JSON o omite, e a ficha o lê como ausente.
	if p.GrantedAtLevel != 0 {
		level := p.GrantedAtLevel
		power.GrantedAtLevel = &level
	}
	if d := p.Degrees; d != nil {
		power.Degrees = &Degrees{
			BasePm:          d.BasePM,
			StepPm:          d.StepPM,
			StepAmount:      d.StepAmount,
			FirstStepLevel:  d.FirstStepLevel,
			StepEveryLevels: d.StepEveryLevels,
			StepLabel:       d.StepLabel,
		}
	}
	return power
}
