// Package library são as imagens prontas que o app traz para as peças do mapa: as silhuetas e as figuras (ver GLOSSARY). As
// texturas de chão são outra lista, a `board.PlaceGrounds`, porque o chão é uma aparência do lugar e já se escolhia antes delas.
package library

import (
	"strings"
	"sync"

	"t20engine/domain/book"
	"t20engine/domain/search"
)

// Kind é o que a imagem representa, e diz que peça ela vira ao ser posta no mapa.
type Kind string

const (
	Creature Kind = "creature"
	Object   Kind = "object"
)

// Entry é uma imagem pronta, com quem a desenhou: as licenças pedem o nome à vista de quem usa o app.
type Entry struct {
	// ID é também o caminho do arquivo. O da figura começa pela pasta da coleção dela: "allen/goblin".
	ID, Name string
	Group    Group
	Author   string
	Licence  Licence
	Pose     Pose
	// Height é a altura do boneco na faixa do tamanho dele, de 0 a 1.
	Height float64
	// Monsters são os verbetes do bestiário que a usam sem ninguém escolher.
	Monsters []string
	// OpensInto é a imagem dela aberta, vazio em quem não abre.
	OpensInto string
}

// File é o arquivo dela entre os estáticos.
//
//	library.Find("goblin").File() // "library/goblin.svg"
func (e Entry) File() string {
	if e.Pose == Glyph {
		return "library/" + e.ID + ".svg"
	}
	return "library/" + e.ID + ".webp"
}

// Thumbnail é o arquivo que a lista da Biblioteca mostra. Só os retratos e os bonecos têm um menor.
//
//	library.Find("allen/goblin").Thumbnail() // "library/allen/small/goblin.webp"
func (e Entry) Thumbnail() string {
	if e.Pose != Standing && e.Pose != Bordered {
		return e.File()
	}
	folder, name, _ := strings.Cut(e.ID, "/")
	return "library/" + folder + "/small/" + name + ".webp"
}

// OtherSide é a mesma coisa do outro lado: a aberta de uma fechada e a fechada de uma aberta. É nil em quem não abre.
//
//	library.Find("bau").OtherSide().ID // "bau-aberto"
func (e Entry) OtherSide() *Entry {
	if e.OpensInto != "" {
		return Find(e.OpensInto)
	}
	return catalogue().closed[e.ID]
}

// Find é a imagem pronta pelo id, ou nil.
func Find(id string) *Entry { return catalogue().byID[id] }

// Named é a imagem de quem se chama `species`, sem o número da cópia: o nome dela mesma ou o de uma criatura do livro que
// a usa. A figura vence a silhueta de mesmo nome. É nil quando nenhuma serve.
//
// É pelo NOME escrito na mesa, e não pelo verbete por trás dele: a criatura que o mestre rebatizou para ninguém reconhecer
// seria entregue pela imagem. E assim valem igual a linha digitada à mão e a peça do rascunho, que não têm verbete.
//
//	library.Named("Goblin Salteador") // a do goblin
func Named(species string) *Entry { return catalogue().byName[search.Fold(species)] }

// index acha uma imagem pelo que se sabe dela; closed é a fechada de cada aberta.
type index struct{ byID, byName, closed map[string]*Entry }

// As figuras vêm depois das silhuetas nas `Collections`, e é por isso que o nome repetido fica com elas.
var catalogue = sync.OnceValue(func() index {
	found := index{map[string]*Entry{}, map[string]*Entry{}, map[string]*Entry{}}
	for _, collection := range Collections {
		for i := range collection.Entries {
			entry := &collection.Entries[i]
			found.byID[entry.ID] = entry
			found.byName[search.Fold(entry.Name)] = entry
			if entry.OpensInto != "" {
				found.closed[entry.OpensInto] = entry
			}
			for _, id := range entry.Monsters {
				if monster := book.EntryByID(id); monster != nil {
					found.byName[search.Fold(monster.Name)] = entry
				}
			}
		}
	}
	return found
})
