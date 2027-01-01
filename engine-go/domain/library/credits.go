package library

import "slices"

// Licence é a licença de uma imagem, com o endereço do texto dela.
type Licence struct{ Name, Address string }

var (
	CCBY3   = Licence{"CC BY 3.0", "https://creativecommons.org/licenses/by/3.0/"}
	CCBYSA4 = Licence{"CC BY-SA 4.0", "https://creativecommons.org/licenses/by-sa/4.0/"}
	CCBYNC4 = Licence{"CC BY-NC 4.0", "https://creativecommons.org/licenses/by-nc/4.0/"}
	CC0     = Licence{"CC0", "https://creativecommons.org/publicdomain/zero/1.0/"}
	// GPL vale para todo arquivo do Battle for Wesnoth que não diz outra licença.
	GPL = Licence{"GPL 2 ou posterior", "https://www.gnu.org/licenses/old-licenses/gpl-2.0.html"}
)

// Collection é um conjunto de imagens prontas que veio do mesmo lugar. As licenças pedem a fonte à vista, e que se diga o que
// mudou.
type Collection struct {
	// Name e Source são o que a Biblioteca escreve e para onde ela aponta.
	Name, Source string
	// Changes é o que se fez nas imagens para caberem no app.
	Changes string
	Entries []Entry
}

// Collections são as coleções, com as silhuetas primeiro: ver `catalogue`.
var Collections = []Collection{
	{Name: "game-icons.net", Source: "https://game-icons.net", Changes: "Aqui as silhuetas perderam o fundo preto.", Entries: silhouettes},
	{Name: "Dungeon Crawlers", Source: "https://zestydoesthings.itch.io/dungeon-crawlers-ttrpg-monster-art", Changes: "Aqui as figuras foram reduzidas e convertidas para WebP.", Entries: allenFigures},
	{Name: "Battle for Wesnoth", Source: "https://github.com/wesnoth/wesnoth/tree/87a7501a020ebebde18238bd9c0bd05819bed207/data/core/images", Changes: "Aqui as figuras perderam a margem vazia e foram convertidas para WebP.", Entries: slices.Concat(wesnothFigures, wesnothObjects)},
}

// Credit é o que um autor desenhou sob a mesma licença.
type Credit struct {
	Author  string
	Licence Licence
	Names   []string
}

// Credits são os autores da coleção, na ordem em que aparecem nela.
func (c Collection) Credits() []Credit {
	type signature struct {
		author  string
		licence Licence
	}
	var credits []Credit
	at := map[signature]int{}
	for _, entry := range c.Entries {
		by := signature{entry.Author, entry.Licence}
		i, seen := at[by]
		if !seen {
			i = len(credits)
			at[by] = i
			credits = append(credits, Credit{Author: entry.Author, Licence: entry.Licence})
		}
		credits[i].Names = append(credits[i].Names, entry.Name)
	}
	return credits
}
