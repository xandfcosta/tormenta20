package character

import (
	"encoding/json"
	"fmt"
	"iter"
	"t20engine/domain/sheet"
)

// COMO UMA TABELA SE PENDURA NA FICHA: as duas formas que o `sheetTables` usa — a lista (`listOf`) e a linha que existe
// ou não (`oneOf`) — e de quem a linha pende: da ficha, de um item, de um efeito, de um encanto ou da forma selvagem.

// holder é onde a linha pendura: a própria ficha, um item dela, um efeito. `find` acha o da linha gravada, pelas colunas
// que o apontam.
type holder[H any] struct {
	each func(*sheet.CharacterState) iter.Seq[*H]
	find func(*sheet.CharacterState, storedRow) (*H, error)
}

var theSheet = holder[sheet.CharacterState]{
	each: func(s *sheet.CharacterState) iter.Seq[*sheet.CharacterState] {
		return func(yield func(*sheet.CharacterState) bool) { yield(s) }
	},
	find: func(s *sheet.CharacterState, _ storedRow) (*sheet.CharacterState, error) { return s, nil },
}

var eachItem = holder[sheet.CarriedItem]{
	each: func(s *sheet.CharacterState) iter.Seq[*sheet.CarriedItem] { return addressesOf(s.Items) },
	find: func(s *sheet.CharacterState, row storedRow) (*sheet.CarriedItem, error) {
		return pointedBy(s.Items, row, "itemId", func(i *sheet.CarriedItem) int64 { return i.ID })
	},
}

var eachEffect = holder[sheet.ActiveEffect]{
	each: func(s *sheet.CharacterState) iter.Seq[*sheet.ActiveEffect] { return addressesOf(s.Effects) },
	find: func(s *sheet.CharacterState, row storedRow) (*sheet.ActiveEffect, error) {
		return pointedBy(s.Effects, row, "effectId", func(e *sheet.ActiveEffect) int64 { return e.ID })
	},
}

// enchantOnItem é um encanto com o item que o tem.
type enchantOnItem struct {
	item *sheet.CarriedItem
	*sheet.ItemEnchant
}

var eachEnchant = holder[enchantOnItem]{
	each: func(s *sheet.CharacterState) iter.Seq[*enchantOnItem] {
		return func(yield func(*enchantOnItem) bool) {
			for item := range addressesOf(s.Items) {
				for enchant := range addressesOf(item.Enchants) {
					if !yield(&enchantOnItem{item, enchant}) {
						return
					}
				}
			}
		}
	},
	find: func(s *sheet.CharacterState, row storedRow) (*enchantOnItem, error) {
		item, err := eachItem.find(s, row)
		if err != nil {
			return nil, err
		}
		enchant, err := pointedBy(item.Enchants, row, "enchantId", func(e *sheet.ItemEnchant) string { return e.EnchantID })
		return &enchantOnItem{item, enchant}, err
	},
}

// shapeOnSheet é a forma selvagem com a ficha que a tem.
type shapeOnSheet struct {
	state *sheet.CharacterState
	*sheet.WildShapeTaken
}

var eachWildShape = holder[shapeOnSheet]{
	each: func(s *sheet.CharacterState) iter.Seq[*shapeOnSheet] {
		return func(yield func(*shapeOnSheet) bool) {
			if s.WildShape != nil {
				yield(&shapeOnSheet{s, s.WildShape})
			}
		}
	},
	find: func(s *sheet.CharacterState, row storedRow) (*shapeOnSheet, error) {
		if s.WildShape == nil {
			return nil, fmt.Errorf("a segunda forma %s não tem a primeira na ficha", row.text())
		}
		return &shapeOnSheet{s, s.WildShape}, nil
	},
}

// listOf é a tabela de uma LISTA de quem a pendura: uma linha por elemento.
func listOf[H, R any](
	on holder[H], name string, key []string, list func(*H) *[]R, columns func(*H, *R) fields,
) sheetTable {
	return sheetTable{
		name: name, key: key,
		rows: func(s *sheet.CharacterState) iter.Seq[fields] {
			return func(yield func(fields) bool) {
				for h := range on.each(s) {
					for row := range addressesOf(*list(h)) {
						if !yield(columns(h, row)) {
							return
						}
					}
				}
			}
		},
		open: func(s *sheet.CharacterState, row storedRow) (fields, error) {
			h, err := on.find(s, row)
			if err != nil {
				return nil, err
			}
			rows := list(h)
			*rows = append(*rows, *new(R))
			return columns(h, &(*rows)[len(*rows)-1]), nil
		},
	}
}

// oneOf é a tabela que tem no máximo UMA linha por quem a pendura: `has` diz se ela existe, e `put` a cria vazia.
func oneOf[H any](
	on holder[H], name string, key []string, has func(*H) bool, put func(*H), columns func(*H) fields,
) sheetTable {
	return sheetTable{
		name: name, key: key,
		rows: func(s *sheet.CharacterState) iter.Seq[fields] {
			return func(yield func(fields) bool) {
				for h := range on.each(s) {
					if has(h) && !yield(columns(h)) {
						return
					}
				}
			}
		},
		open: func(s *sheet.CharacterState, row storedRow) (fields, error) {
			h, err := on.find(s, row)
			if err != nil {
				return nil, err
			}
			put(h)
			return columns(h), nil
		},
	}
}

func addressesOf[R any](rows []R) iter.Seq[*R] {
	return func(yield func(*R) bool) {
		for i := range rows {
			if !yield(&rows[i]) {
				return
			}
		}
	}
}

// pointedBy é o elemento de `rows` que a coluna `column` da linha gravada aponta.
func pointedBy[R any, ID comparable](rows []R, row storedRow, column string, idOf func(*R) ID) (*R, error) {
	var id ID
	if err := json.Unmarshal(row[column], &id); err != nil {
		return nil, fmt.Errorf("ler a coluna %s de %s: %w", column, row.text(), err)
	}
	for candidate := range addressesOf(rows) {
		if idOf(candidate) == id {
			return candidate, nil
		}
	}
	return nil, fmt.Errorf("a coluna %s de %s aponta para o que a ficha não tem", column, row.text())
}
