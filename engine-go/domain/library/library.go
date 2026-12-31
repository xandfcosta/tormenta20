// Package library são as imagens prontas que o app traz para as peças do mapa: as silhuetas (ver GLOSSARY). As texturas de
// chão são outra lista, a `board.PlaceGrounds`, porque o chão é uma aparência do lugar e já se escolhia antes delas.
package library

import (
	"sync"

	"t20engine/domain/book"
	"t20engine/domain/search"
)

// Kind é o que a silhueta representa, e diz que peça ela vira ao ser posta no mapa.
type Kind string

const (
	Creature Kind = "creature"
	Object   Kind = "object"
)

// Entry é uma silhueta, com quem a desenhou: a licença dela (CC BY 3.0) pede o nome à vista de quem usa o app.
type Entry struct {
	ID, Name string
	Kind     Kind
	Author   string
	// Monsters são os verbetes do bestiário que a usam sem ninguém escolher.
	Monsters []string
	// OpensInto é a silhueta dela aberta, vazio em quem não abre.
	OpensInto string
}

// File é o arquivo dela entre os estáticos.
//
//	library.Find("goblin").File() // "library/goblin.svg"
func (e Entry) File() string { return "library/" + e.ID + ".svg" }

// OtherSide é a mesma coisa do outro lado: a aberta de uma fechada e a fechada de uma aberta. É nil em quem não abre.
//
//	library.Find("bau").OtherSide().ID // "bau-aberto"
func (e Entry) OtherSide() *Entry {
	if e.OpensInto != "" {
		return Find(e.OpensInto)
	}
	for i := range Entries {
		if Entries[i].OpensInto == e.ID {
			return &Entries[i]
		}
	}
	return nil
}

// Find é a silhueta pelo id, ou nil.
func Find(id string) *Entry {
	for i := range Entries {
		if Entries[i].ID == id {
			return &Entries[i]
		}
	}
	return nil
}

// Named é a silhueta de quem se chama `species`, sem o número da cópia: o nome dela mesma ou o de uma criatura do livro que
// a usa. É nil quando nenhuma serve.
//
// É pelo NOME escrito na mesa, e não pelo verbete por trás dele: a criatura que o mestre rebatizou para ninguém reconhecer
// seria entregue pela silhueta. E assim valem igual a linha digitada à mão e a peça do rascunho, que não têm verbete.
//
//	library.Named("Goblin Salteador") // a do goblin
func Named(species string) *Entry { return byName()[search.Fold(species)] }

var byName = sync.OnceValue(func() map[string]*Entry {
	named := map[string]*Entry{}
	for i := range Entries {
		entry := &Entries[i]
		named[search.Fold(entry.Name)] = entry
		for _, id := range entry.Monsters {
			if monster := book.EntryByID(id); monster != nil {
				named[search.Fold(monster.Name)] = entry
			}
		}
	}
	return named
})

// Credit é um autor e o que ele desenhou.
type Credit struct {
	Author string
	Names  []string
}

// Credits são os autores das silhuetas, na ordem em que aparecem na lista.
func Credits() []Credit {
	var credits []Credit
	at := map[string]int{}
	for _, entry := range Entries {
		i, seen := at[entry.Author]
		if !seen {
			i = len(credits)
			at[entry.Author] = i
			credits = append(credits, Credit{Author: entry.Author})
		}
		credits[i].Names = append(credits[i].Names, entry.Name)
	}
	return credits
}
