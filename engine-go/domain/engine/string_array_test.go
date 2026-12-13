package engine

import (
	"slices"
	"testing"
)

// A lista de ids de uma coluna JSON (melhorias, proficiências, poderes escolhidos) guarda só o que é texto, na
// ordem: o `null` e o número que um blob antigo carregue não viram um id vazio nem quebram a ficha.
func TestTheStringArrayKeepsOnlyTheTextElements(t *testing.T) {
	cases := map[string]struct {
		column string
		want   []string
	}{
		"só texto":           {`["pungente", "certeira"]`, []string{"pungente", "certeira"}},
		"null e número fora": {`["pungente", null, 7, "certeira", {"k": 1}]`, []string{"pungente", "certeira"}},
		"lista vazia":        {`[]`, []string{}},
		"coluna null":        {`null`, []string{}},
	}
	for name, c := range cases {
		if got := parseStringArray(c.column); !slices.Equal(got, c.want) || got == nil {
			t.Errorf("%s: %s virou %q; want %q", name, c.column, got, c.want)
		}
	}
	if got := parseStringArray(`não é JSON`); got != nil {
		t.Errorf("a coluna ilegível virou %q; want nil", got)
	}
}
