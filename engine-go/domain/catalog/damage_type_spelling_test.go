package catalog_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"t20engine/domain/catalog"
)

// TODO TIPO DE DANO de um modificador se escreve como o dano que chega o escreve. A energia leva acento, como na magia e na
// dose, e a perfuração vai sem ele, como na carta da arma; o "lefeu" é o do material. A redução casa com o dano pela
// grafia, e uma RD de "acido" não reduz o "ácido" que chega, além de abrir uma segunda linha ao lado de outra RD igual.
func TestEveryModifierSpellsItsDamageTypeLikeTheBook(t *testing.T) {
	spelled := []string{
		"ácido", "corte", "eletricidade", "essência", "fogo", "frio", "impacto", "lefeu", "luz", "perfuracao", "psíquico", "trevas",
	}
	measured := 0
	for _, resource := range catalog.Resources() {
		raw, ok := catalog.Resource(resource)
		if !ok {
			continue
		}
		var tree any
		if err := json.Unmarshal(raw, &tree); err != nil {
			t.Fatalf("ler o recurso %s: %v", resource, err)
		}
		walkDamageTargets(tree, func(kind, damageType string) {
			measured++
			if !slices.Contains(spelled, damageType) {
				t.Errorf("%s: o alvo %s escreve o tipo de dano %q, e quem chega escreve de um destes jeitos: %s",
					resource, kind, damageType, strings.Join(spelled, ", "))
			}
		})
	}
	if measured < 10 {
		t.Fatalf("só %d tipos de dano varridos: a varredura não está alcançando os modificadores", measured)
	}
}

func walkDamageTargets(node any, visit func(kind, damageType string)) {
	switch value := node.(type) {
	case map[string]any:
		if target, ok := value["target"].(map[string]any); ok {
			kind, _ := target["k"].(string)
			if damageType, ok := target["damageType"].(string); ok && damageType != "" {
				visit(kind, damageType)
			}
		}
		for _, child := range value {
			walkDamageTargets(child, visit)
		}
	case []any:
		for _, child := range value {
			walkDamageTargets(child, visit)
		}
	}
}
