package book

import "testing"

// O preço das melhorias é pelo NÚMERO delas no item, e não por melhoria (Tabela 3-7, p164).
func TestTheImprovementPriceGrowsWithTheCount(t *testing.T) {
	for count, want := range map[int]int{0: 0, 1: 300, 2: 3000, 3: 9000, 4: 18000, 5: 18000} {
		if got := ImprovementsPrice(count); got != want {
			t.Errorf("%d melhoria(s) custam T$ %d; a Tabela 3-7 dá T$ %d", count, got, want)
		}
	}
}
