package main

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"
)

// TODO CAMPO DO `create` É CLASSIFICADO: ou ele aponta para o catálogo e tem um caso em `brokenSeedRefs`, que prova a
// recusa, ou ele não aponta e está escrito aqui. O modo de falhar desta família é o campo NOVO, que ninguém lembra de
// conferir; e o que mais escapa é o que esconde a referência na CHAVE do objeto, como o `classChoices`.
func TestEveryCreateFieldOfTheSeedIsClassified(t *testing.T) {
	// NÃO apontam: números, texto livre do dono, e o valor dos atributos.
	own := map[string]bool{
		"name": true, "displacement": true,
		"strength": true, "dexterity": true, "constitution": true,
		"intelligence": true, "wisdom": true, "charisma": true,
	}
	fromCatalog := map[string]bool{}
	for _, ref := range brokenSeedRefs {
		if ref.field != "" {
			fromCatalog[ref.field] = true
		}
	}

	seen, fields := map[string]bool{}, 0
	for _, user := range realSeed(t).Users {
		for _, ch := range user.Characters {
			var create map[string]json.RawMessage
			if err := json.Unmarshal(ch.Create, &create); err != nil {
				t.Fatalf("create: %v", err)
			}
			for field := range create {
				fields++
				seen[field] = true
			}
		}
	}
	// O DENOMINADOR: "nenhum campo sem classificação" e "nenhum campo" são a mesma lista vazia.
	if fields < 100 {
		t.Fatalf("o guarda viu só %d campos de `create` em todo o seed: ele parou de achar o que veio medir", fields)
	}
	for _, field := range slices.Sorted(maps.Keys(seen)) {
		if !fromCatalog[field] && !own[field] {
			t.Errorf("o `create` do seed tem o campo %q, e nada diz se ele aponta para o catálogo.\n"+
				"    Se aponta, confira-o no `validateCatalogRefs` e escreva o caso dele em `brokenSeedRefs`.\n"+
				"    Se não aponta, o nome vai em `own`.", field)
		}
	}
}
