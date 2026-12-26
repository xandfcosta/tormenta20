package book

import (
	"slices"
	"strings"

	"t20engine/domain/engine"
)

// A BUSCA de item no catálogo, por id e por nome.
//
// Elas ficaram para trás quando o catálogo tipado saiu (ALE-278, segunda
// camada) porque moravam num arquivo da MOCHILA, e só apareceram quando a forja
// tentou sair: ela precisa achar o item que o kit inicial nomeia.

// ItemByID é a busca por id no acervo já ordenado.
func ItemByID(id string) *Item {
	for i, entry := range Catalogs().Items {
		if entry.ID == id {
			return &Catalogs().Items[i]
		}
	}
	return nil
}

// StacksInTheBag diz se mais um deste item soma na linha que já existe.
//
// Arma, armadura e escudo não somam: a linha guarda o lugar no corpo, as
// melhorias e o material, e uma pilha não se divide. Duas espadas curtas numa
// linha só não iriam para as duas mãos.
func (i Item) StacksInTheBag() bool {
	return i.Weapon == nil && i.Armor == nil && i.Shield == nil
}

// MasterOnly diz se o item é dos que só o MESTRE entrega: o jogador não o põe na mochila pela ficha.
//
// São DUAS marcas. O que se SORTEIA numa tabela de saque é mágico, e item mágico permanente não se
// compra, se acha (p333): a faixa de `d%` o marca. O ARTEFATO não se sorteia — não há tabela para ele —,
// e por isso não tem faixa; a p346 o põe na campanha só por decisão do mestre, e é a segunda marca.
//
// A POÇÃO é a exceção da p333: uso único, e se fabrica. Ela fica com o jogador.
//
//	book.ItemByID("espada-deus").MasterOnly() // true
func (i Item) MasterOnly() bool {
	return (i.RollMax > 0 || i.Artifact) && i.Consumable == nil
}

// TakesImprovements diz se o item recebe melhoria e material. Não se forja uma poção em aço-rubi, nem se
// põe mira telescópica num cavalo; e a sobreposição não recebe outra sobreposição.
//
//	book.ItemByID("espada-longa").TakesImprovements() // true
func (i Item) TakesImprovements() bool {
	switch i.Category {
	case "consumable", "meal", "catalyst", "improvement", "material", "animal", "vehicle":
		return false
	}
	return true
}

// AsksFor diz se o item pede a escolha `kind` a quem o tem: a escola do tomo hermético (p160), o deus do
// símbolo sagrado (p157). Quem pede é o modificador do verbete, pelo `FromChoice`.
//
//	book.ItemByID("simbolo-sagrado").AsksFor("god") // true
func (i Item) AsksFor(kind string) bool {
	return slices.ContainsFunc(i.Modifiers, func(m engine.Modifier) bool { return m.FromChoice == kind })
}

// ItemByName é a busca por NOME, sem diferenciar maiúsculas.
//
// Existe porque nem toda procedência cita o item por id: a linha "Itens" de uma
// origem cita "Símbolo sagrado" por escrito (p85), e é o nome que tem de achar
// a entrada do livro para a linha nascer com o preço e os espaços certos.
func ItemByName(name string) *Item {
	sought := strings.ToLower(strings.TrimSpace(name))
	for i, entry := range Catalogs().Items {
		if strings.ToLower(entry.Name) == sought {
			return &Catalogs().Items[i]
		}
	}
	return nil
}

// expandComposedItems resolve os verbetes que vêm COMPOSTOS (p337, p340).
//
// O item específico não declara dado de arma, espaços nem eixo de equipar: ele
// É um item base com sobreposições, e tudo isso se herda. Os modificadores são
// os da base, mais os das peças com a procedência de cada uma, mais os próprios
// — a mesma conta que o `engine.Catalogs` faz do lado do motor, com a MESMA
// função, porque duas cópias divergiriam na primeira correção.
//
// Peça que não existe é PULADA aqui, e o silêncio tem dono: a primagem do motor
// recusa a mesma composição com erro nomeado, e o processo não sobe com ela. O
// que esta camada protege é a Mesa abrir — catálogo torto aqui tira uma aba,
// não o servidor.
func expandComposedItems(items []Item) {
	byID := make(map[string]*Item, len(items))
	for i := range items {
		byID[items[i].ID] = &items[i]
	}
	for i := range items {
		composed := items[i].ComposedOf
		if composed == nil {
			continue
		}
		base, ok := byID[composed.Base]
		if !ok || base.ComposedOf != nil {
			continue
		}
		mods := append([]engine.Modifier{}, base.Modifiers...)
		for _, id := range composed.Overlays() {
			piece, ok := byID[id]
			if !ok {
				continue
			}
			mods = append(mods, engine.OverlayModifiers(engine.OverlayHost(items[i].Category, items[i].Esoteric), piece.Name, piece.Modifiers)...)
		}
		items[i].Modifiers = append(mods, items[i].Modifiers...)
		inheritShape(&items[i], base)
	}
}

// inheritShape copia da base o que o verbete específico não repete: a FORMA do
// item, que é a mesma do item mundano que ele encantou.
func inheritShape(item *Item, base *Item) {
	if item.Weapon == nil {
		item.Weapon = base.Weapon
	}
	if item.Armor == nil {
		item.Armor = base.Armor
	}
	if item.Shield == nil {
		item.Shield = base.Shield
	}
	if item.Equip == "" {
		item.Equip = base.Equip
	}
	if item.Hands == 0 {
		item.Hands = base.Hands
	}
	if item.Slots == 0 {
		item.Slots = base.Slots
	}
}
