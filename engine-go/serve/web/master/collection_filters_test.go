package master

import (
	"testing"

	"t20engine/domain/book"
	"t20engine/serve/web/bookui"
)

// O guarda dos FILTROS de cada catálogo.
//
// O que se protege é a regra de COMBINAÇÃO — OU dentro de um filtro, E entre
// eles — e o fato de que cada catálogo oferece os seus. Um filtro que some da
// cena não estoura nada: a lista continua desenhando, só que inteira.

// AMOSTRAGEM sobre as abas, para o catálogo que entrar amanhã nascer medido.
func TestEachCatalogOffersItsOwnFilters(t *testing.T) {
	want := map[string][]string{
		"condicoes": {"efeito"},
		"perigos":   {"tipo"},
		"magias":    {"circulo", "escola", "classe"},
		"pericias":  {"atributo", "treino"},
		"poderes":   {"fonte"},
		"itens":     {"familia"},
		"deuses":    {"energia"},
		"racas":     {"linhagem"},
		// Classes (14), Efeitos (18) e Escolas (8) não têm filtro, e é decisão:
		// numa lista que cabe na tela, filtro é cromo que não poupa rolagem.
		"classes": nil,
		"efeitos": nil,
		"escolas": nil,
	}
	for _, catalog := range collectionCatalogs {
		aba := catalog.Stop.Slug
		keys := want[aba]
		filters := catalog.Filters()
		if len(filters) != len(keys) {
			t.Errorf("a aba %q tem %d filtros, esperado %d", aba, len(filters), len(keys))
			continue
		}
		for i, f := range filters {
			if f.Key != keys[i] {
				t.Errorf("a aba %q: filtro %d é %q, esperado %q", aba, i, f.Key, keys[i])
			}
			// Filtro sem opção é uma linha de rótulo e mais nada.
			if len(f.Options) == 0 {
				t.Errorf("o filtro %q da aba %q nasceu sem opções", f.Key, aba)
			}
		}
	}
}

// A regra de combinação: soma dentro do filtro, multiplica entre filtros.
//
// Medido na tela: 198 magias, 40 no 3º círculo, 6 no 3º círculo E da escola de
// evocação. Os números ficam presos porque são o que separa "filtrou" de
// "filtrou do jeito certo" — um E virando OU daria 40 + as evocações todas, que
// também é uma lista plausível.
//
// O 3º círculo era 39 e virou 40 na ALE-340: o Contato Extraplanar (p186) está
// no livro como `Arcana 3` e o catálogo o tinha como 2. Este guarda foi quem
// ACUSOU a correção — é o efeito de prender o número, e não o sinal de que ela
// esteja errada.
func TestTheFilterAddsWithinAndMultipliesAcross(t *testing.T) {
	all := len(book.Catalogs().Spells)
	if all != 198 {
		t.Fatalf("%d magias no catálogo — os números abaixo perderam o sentido", all)
	}

	third := quantasMagias(map[string][]string{"circulo": {"3"}})
	if third != 40 {
		t.Errorf("%d magias de 3º círculo, esperado 40", third)
	}
	// OU dentro do mesmo filtro: 3º ou 4º é mais que só 3º.
	twoCircles := quantasMagias(map[string][]string{"circulo": {"3", "4"}})
	if twoCircles <= third {
		t.Errorf("3º OU 4º deu %d, e só 3º dá %d — o OU dentro do filtro sumiu", twoCircles, third)
	}
	// E entre filtros: 3º E evocação é menos que só 3º.
	withSchool := quantasMagias(map[string][]string{"circulo": {"3"}, "escola": {"evocacao"}})
	if withSchool != 6 {
		t.Errorf("3º círculo E evocação deu %d, esperado 6", withSchool)
	}
}

func quantasMagias(filters map[string][]string) int {
	v := loadCollection(collectionCriteria{Aba: "magias", Filters: filters}, bookui.BookAddress{})
	return v.Findings
}
