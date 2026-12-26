package catalog_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"unicode"

	"t20engine/domain/catalog"
	"t20engine/domain/search"
)

// damageTypeSpellings são os tipos de dano como o livro os escreve (p230), mais o "lefeu" do material.
var damageTypeSpellings = []string{
	"ácido", "corte", "eletricidade", "essência", "fogo", "frio", "impacto", "lefeu", "luz", "perfuração", "psíquico", "trevas",
}

// damageTypeFields são os campos do catálogo que guardam um tipo de dano, pelo objeto que os contém.
var damageTypeFields = map[string]string{
	"target": "damageType", "naturalWeapon": "damageType", "instead": "damageType", "weapon": "type",
	"rolls": "kind", "adds": "kind", "lingerAdds": "kind", "damage": "kind", "exposures": "kind",
	"varieties": "damage",
}

// TODO TIPO DE DANO DO CATÁLOGO tem uma grafia só: a da arma, a da magia, a do perigo e a do modificador são a mesma palavra. A
// redução casa com o dano pela grafia, e uma RD de "perfuracao" não reduz a "perfuração" que chega, sem erro em lugar nenhum.
func TestEveryDamageTypeIsSpelledLikeTheBook(t *testing.T) {
	measured := map[string]int{}
	for _, resource := range catalog.Resources() {
		raw, ok := catalog.Resource(resource)
		if !ok {
			continue
		}
		var tree any
		if err := json.Unmarshal(raw, &tree); err != nil {
			t.Fatalf("ler o recurso %s: %v", resource, err)
		}
		walkDamageTypes(tree, "", func(field, damageType string) {
			measured[field]++
			if wrong := misspelledDamageType(field, damageType); wrong != "" {
				t.Errorf("%s: %s escreve o tipo de dano %q em %q, e a grafia é uma destas: %s",
					resource, field, wrong, damageType, strings.Join(damageTypeSpellings, ", "))
			}
		})
	}
	for field := range damageTypeFields {
		if measured[field] == 0 {
			t.Errorf("nenhum tipo de dano achado em %s: a varredura não está alcançando esse campo", field)
		}
	}
}

// misspelledDamageType é a palavra fora da grafia, ou vazio. O campo que o motor COMPARA só aceita os tipos da lista. O da
// magia e o do perigo podem ser uma frase ("corte, impacto ou perfuração", "cura"), e nela se confere cada palavra que
// é um tipo de dano sem o acento.
func misspelledDamageType(field, written string) string {
	if slices.Contains([]string{"target", "weapon", "naturalWeapon", "instead"}, field) {
		// A alabarda fere de dois jeitos: "corte ou perfuração".
		for _, single := range strings.Split(written, " ou ") {
			if !slices.Contains(damageTypeSpellings, single) {
				return single
			}
		}
		return ""
	}
	for _, word := range strings.FieldsFunc(written, func(r rune) bool { return !unicode.IsLetter(r) }) {
		for _, spelling := range damageTypeSpellings {
			if word != spelling && search.Fold(word) == search.Fold(spelling) {
				return word
			}
		}
	}
	return ""
}

func walkDamageTypes(node any, field string, visit func(field, damageType string)) {
	switch value := node.(type) {
	case map[string]any:
		if damageType, ok := value[damageTypeFields[field]].(string); ok && damageType != "" {
			visit(field, damageType)
		}
		// O dano da dose é um objeto só, e escreve o tipo em `type`.
		if damageType, ok := value["type"].(string); ok && field == "damage" {
			visit(field, damageType)
		}
		for name, child := range value {
			walkDamageTypes(child, name, visit)
		}
	case []any:
		for _, child := range value {
			walkDamageTypes(child, field, visit)
		}
	}
}
