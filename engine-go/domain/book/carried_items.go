package book

import (
	"strings"

	"t20engine/domain/search"
)

// O QUE SE CARREGA, e o que se aplica a um item. O diálogo de acrescentar da ficha e a entrega do mestre
// perguntam a mesma coisa — "isto vai para a mochila como uma peça?" —, e a resposta é do livro.

// carriedCategory são as categorias que uma pessoa CARREGA.
//
// # Lista de PERMITIDOS, e a inversão é a regra
//
// Aqui havia dois nomes proibidos — `improvement` e `material` —, escritos quando eram as duas únicas
// espécies de sobreposição. As duas de encanto nasceram depois (Tabelas 8-8 e 8-10) e entraram caladas
// no diálogo do jogador: dava para pôr um "Formidável" solto na mochila. Uma lista de proibidos
// subconta em silêncio; esta reprova pelo NOME, no `TestEveryItemCategoryIsEitherCarriedOrApplied`.
var carriedCategory = map[string]bool{
	"weapon-simple": true, "weapon-martial": true, "weapon-exotic": true,
	"weapon-firearm": true, "armor-light": true, "armor-heavy": true,
	"shield": true, "apparel": true, "catalyst": true, "consumable": true,
	"meal": true, "animal": true, "vehicle": true,
}

// appliedCategory são as que se APLICAM a um item em vez de serem carregadas. Quem as oferece é o
// diálogo de melhorias — e, no caso do encanto, o mestre, porque magia não se compra (p333).
var appliedCategory = map[string]bool{
	"improvement": true, "material": true,
	"weapon-enchant": true, "armor-enchant": true,
}

// Carried diz se o item é uma peça que se carrega, e não uma sobreposição que se aplica a outra.
//
//	book.ItemByID("espada-longa").Carried() // true; a "melhoria-certeira" não
func (i Item) Carried() bool {
	return carriedCategory[i.Category]
}

// CarriedItemsMatching são os itens que se carregam cujo nome ou categoria contém o termo, sem
// diferenciar acento nem maiúscula. O termo vazio devolve todos. Quem só oferece ao jogador tira os do
// mestre (`Item.MasterOnly`).
//
//	book.CarriedItemsMatching("espada") // a Espada longa, a Espada curta, a Espada-Deus…
func CarriedItemsMatching(query string) []Item {
	term := search.Fold(strings.TrimSpace(query))
	found := []Item{}
	for _, entry := range Catalogs().Items {
		if !entry.Carried() {
			continue
		}
		if term != "" && !strings.Contains(search.Fold(entry.Name), term) &&
			!strings.Contains(search.Fold(CategoryName(entry.Category)), term) {
			continue
		}
		found = append(found, entry)
	}
	return found
}
