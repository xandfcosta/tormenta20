package book

import "testing"

// E TODA CATEGORIA DO CATÁLOGO ESTÁ CLASSIFICADA.
//
// As duas listas juntas têm de cobrir o catálogo inteiro. É a inversão que esta
// fatia veio fazer: o filtro era uma lista de PROIBIDOS com dois nomes, escrita
// quando só havia duas espécies de sobreposição — as duas de encanto nasceram
// depois e entraram caladas no diálogo do jogador.
//
// Categoria nova reprova PELO NOME, que é a diferença entre "classifique isto"
// e "procure o que está errado".
func TestEveryItemCategoryIsEitherCarriedOrApplied(t *testing.T) {
	medidas := map[string]bool{}
	for _, entry := range Catalogs().Items {
		if medidas[entry.Category] {
			continue
		}
		medidas[entry.Category] = true
		if carriedCategory[entry.Category] == appliedCategory[entry.Category] {
			t.Errorf("a categoria %q (%s) não está em exatamente uma das duas listas: "+
				"ou ela se CARREGA e entra no diálogo de acrescentar, ou ela se APLICA "+
				"a um item e entra no de melhorias", entry.Category, entry.Name)
		}
	}
	t.Logf("%d categorias medidas", len(medidas))
}
