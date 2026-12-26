package master

import (
	"strings"
	"testing"

	"t20engine/domain/book"
	"t20engine/serve/web/bookui"
)

// O cartão do material diz os preços da Tabela 3-9 (p167), um por tipo de item, e pula o que o livro não vende.
func TestTheMaterialCardWritesOnePricePerKindOfItem(t *testing.T) {
	for id, want := range map[string]string{
		"material-adamante":       "Preço a mais no item: arma T$ 3000 · armadura leve T$ 6000 · armadura pesada T$ 18000 · escudo T$ 6000 · esotérico T$ 3000",
		"material-madeira-tollon": "Preço a mais no item: arma T$ 1500 · escudo T$ 1500 · esotérico T$ 1500",
	} {
		var html strings.Builder
		if err := itemCard(*book.ItemByID(id), bookui.BookAddress{}).Render(t.Context(), &html); err != nil {
			t.Fatalf("desenhar o cartão de %s: %v", id, err)
		}
		if !strings.Contains(strings.ReplaceAll(html.String(), "\u00a0", " "), want+"<") {
			t.Errorf("o cartão de %s não escreve %q:\n%s", id, want, html.String())
		}
	}
}
