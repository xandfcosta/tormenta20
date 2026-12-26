package book

import (
	"fmt"
	"slices"
	"strings"

	"t20engine/domain/engine"
)

// MaxItemImprovements é o teto de melhorias de um item: itens superiores
// "possuem de uma a quatro melhorias" (p164).
const MaxItemImprovements = 4

// improvementPrices é a coluna de preço da Tabela 3-7 (p164), pelo número de melhorias do item.
var improvementPrices = [MaxItemImprovements + 1]int{0, 300, 3000, 9000, 18000}

// ImprovementsPrice é o que as melhorias somam ao preço do item (Tabela 3-7, p164). O preço é do CONJUNTO, e não de cada
// uma, e o material conta como uma delas. Acima do teto vale o preço do teto: a ficha antiga pode ter passado dele.
//
//	book.ImprovementsPrice(2) // 3000
func ImprovementsPrice(count int) int {
	return improvementPrices[min(count, MaxItemImprovements)]
}

// FitsImprovementCount recusa o item que passaria de quatro melhorias.
//
// O MATERIAL conta como uma: a p165 o lista entre as melhorias, e "fabricar um
// item de material especial é uma melhoria". Por isso o teto não é "quatro
// melhorias e um material", que é a leitura que o campo separado do diálogo
// sugere. As melhorias da MESA entram na conta como as do livro: quem chama
// passa a lista inteira do pedido.
//
// @example book.FitsImprovementCount(3, true) // nil: três e o material são quatro
func FitsImprovementCount(improvements int, withMaterial bool) error {
	total := improvements
	if withMaterial {
		total++
	}
	if total <= MaxItemImprovements {
		return nil
	}
	if withMaterial {
		return fmt.Errorf("o item ficaria com %d melhorias contando o material, e o máximo é %d (p164); o material conta como uma (p165)",
			total, MaxItemImprovements)
	}
	return fmt.Errorf("o item ficaria com %d melhorias, e o máximo é %d (p164)", total, MaxItemImprovements)
}

// improvementPrerequisites são as melhorias que pedem outra no mesmo item (p164-166).
var improvementPrerequisites = map[string]string{
	"melhoria-atroz":      "melhoria-cruel",
	"melhoria-pungente":   "melhoria-certeira",
	"melhoria-sob-medida": "melhoria-ajustada",
}

// improvementsThatNeedAnother pedem "outra melhoria qualquer" (p165), e o material é uma delas.
var improvementsThatNeedAnother = map[string]bool{"melhoria-harmonizada-arma": true}

// improvementsThatExclude são os pares que o livro proíbe no mesmo item (p164-166).
var improvementsThatExclude = [][2]string{
	{"melhoria-macica", "melhoria-precisa"},
	{"melhoria-delicada", "melhoria-reforcada"},
}

// RepeatedImprovement é a melhoria que o pedido traz duas vezes, ou "". A do livro repetida não somaria; a
// da mesa somaria, então a recusa vale para as duas. A ficha e a entrega do mestre a cobram.
//
//	book.RepeatedImprovement([]string{"a", "b", "a"}) // "a"
func RepeatedImprovement(ids []string) string {
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			return id
		}
		seen[id] = true
	}
	return ""
}

// BuiltInOverlays é o que o verbete já traz aplicado: o item específico é um item base com sobreposição
// (p337, p340). Nada, para o item comum.
//
//	book.BuiltInOverlays(book.ItemByID("baluarte-anao")) // ["melhoria-reforcada"], "material-adamante"
func BuiltInOverlays(item *Item) (improvements []string, material string) {
	if item == nil || item.ComposedOf == nil {
		return nil, ""
	}
	return item.ComposedOf.Improvements, item.ComposedOf.Material
}

// ImprovementSetProblem diz o que está errado no que se pede para um item, contando o que o verbete traz.
//
// Confere o CONJUNTO e não o que o item já tinha: quem grava manda a lista inteira, e conferir contra o
// estado anterior deixaria tirar o pré-requisito e manter a melhoria que depende dele no mesmo pedido. Só
// o PEDIDO é cobrado: o verbete que o livro entrega pronto não precisa cumprir o pré-requisito, e a
// Espada-Deus tem a Atroz sem a Cruel.
//
// @example book.ImprovementSetProblem([]string{"melhoria-atroz"}, nil, false) // "Atroz pede Cruel no mesmo item"
func ImprovementSetProblem(requested, builtIn []string, withMaterial bool) error {
	all := append(slices.Clone(requested), builtIn...)
	for _, id := range requested {
		if slices.Contains(builtIn, id) {
			return fmt.Errorf("este item já vem com %s, e cada melhoria entra uma vez no item (p164)", improvementName(id))
		}
		if needed, asks := improvementPrerequisites[id]; asks && !slices.Contains(all, needed) {
			return fmt.Errorf("%s pede %s no mesmo item", improvementName(id), improvementName(needed))
		}
		if improvementsThatNeedAnother[id] && len(all) < 2 && !withMaterial {
			return fmt.Errorf("%s pede outra melhoria qualquer no mesmo item (p165)", improvementName(id))
		}
		for _, pair := range improvementsThatExclude {
			other := ""
			switch id {
			case pair[0]:
				other = pair[1]
			case pair[1]:
				other = pair[0]
			}
			if other != "" && slices.Contains(all, other) {
				return fmt.Errorf("um item não pode ser %s e %s ao mesmo tempo", improvementName(id), improvementName(other))
			}
		}
	}
	return nil
}

func improvementName(id string) string {
	if item := ItemByID(id); item != nil {
		return item.Name
	}
	return id
}

// ImprovementFitsItem é a restrição que a família não diz: o `appliesTo` fala de arma, e a Mira
// telescópica é só de arma de disparo, "exceto fundas" (p166). A madeira tollon é só da arma de madeira e do escudo leve (p167). A Delicada e a Selada são só de
// armadura pesada (p164, p166). A Aprimorado é de quem modifica uma perícia (p164).
func ImprovementFitsItem(improvementID string, item Item) bool {
	switch improvementID {
	case "melhoria-mira-telescopica":
		return item.Weapon != nil && item.Weapon.Purpose == "ranged" && item.ID != "funda"
	case "melhoria-delicada", "melhoria-selada":
		return item.Category == "armor-heavy"
	case "material-madeira-tollon":
		return takesTollonWood(item)
	case engine.ImprovedItemImprovement:
		return len(engine.ImprovedSkillsOf(item.Modifiers, item.SkillTies)) > 0
	}
	return true
}

// tollonWoodItems são as armas de madeira que o livro lista ("arcos, bordões, clavas, lanças, piques e tacapes", p167) e o
// escudo leve. A lança montada entra como lança.
var tollonWoodItems = []string{
	"arco-curto", "arco-longo", "bordao", "clava", "lanca", "lanca-montada", "pique", "tacape", "escudo-leve",
}

// takesTollonWood diz se o item pode ser de madeira tollon. O item específico responde pela base dele.
func takesTollonWood(item Item) bool {
	base := item.ID
	if item.ComposedOf != nil {
		base = item.ComposedOf.Base
	}
	return item.Esoteric || slices.Contains(tollonWoodItems, base)
}

// ImprovedSummary é a frase da Aprimorado na lista daquele item: "+1 em Cura".
func ImprovedSummary(item Item) string {
	names := []string{}
	for _, m := range engine.ImprovedSkillsOf(item.Modifiers, item.SkillTies) {
		if !slices.Contains(names, m.Target.Name) {
			names = append(names, m.Target.Name)
		}
	}
	return "+1 em " + strings.Join(names, ", ")
}
