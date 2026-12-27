package engine

import (
	"path/filepath"
	"reflect"
	"testing"
)

// As bandeiras dos itens equipados, em cada ficha do oráculo, contra a foto congelada delas (`equippedFlags`).
// A foto é o próprio motor: ela não prova a regra, e acusa a mudança que ninguém pediu. O diff dela se confere
// contra o livro.
//
//	cd engine-go && go run ./cmd/genoracle
func TestEquippedFlagsParity(t *testing.T) {
	dir := filepath.Clean(filepath.Join(mustWd(t), "..", "..", "parity"))
	catalogs := primeBook(t)

	slugs := parityOracleSlugs(t, dir)

	for _, slug := range slugs {
		slug := slug
		t.Run(slug, func(t *testing.T) {
			var oracle struct {
				Char          Character `json:"char"`
				EquippedFlags any       `json:"equippedFlags"`
			}
			readJSON(t, filepath.Join(dir, slug), &oracle)

			got := roundTrip(t, BookRuleset(catalogs).ComputeEquippedFlags(oracle.Char.Items))
			if !reflect.DeepEqual(got, oracle.EquippedFlags) {
				diffReport(t, "equippedFlags", got, oracle.EquippedFlags)
			}
		})
	}
}
